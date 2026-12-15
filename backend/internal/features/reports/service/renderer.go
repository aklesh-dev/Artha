package service

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

type PDFRenderer struct {
	templateCache *TemplateCache
	tempDir       string
}

func NewPDFRenderer(cache *TemplateCache, tempDir string) *PDFRenderer {
	// Best-effort: if the directory cannot be created, the later file write
	// will surface a descriptive error.
	_ = os.MkdirAll(tempDir, 0o755)
	return &PDFRenderer{templateCache: cache, tempDir: tempDir}
}

// Render generates PDF bytes from template name + data
func (r *PDFRenderer) Render(ctx context.Context, templateName, templateVersion string, data interface{}) ([]byte, error) {
	// Load and execute the template into HTML.
	tpl, err := r.templateCache.Load(templateName, templateVersion)
	if err != nil {
		return nil, fmt.Errorf("template load failed: %w", err)
	}

	var htmlBuf bytes.Buffer
	if err := tpl.Execute(&htmlBuf, data); err != nil {
		return nil, fmt.Errorf("template execution failed: %w", err)
	}

	// Write to a temp file (chromedp requires a file:// URL for reliable rendering).
	tmpFile := filepath.Join(r.tempDir, fmt.Sprintf("report_%s.html", templateName))
	if err := os.WriteFile(tmpFile, htmlBuf.Bytes(), 0o644); err != nil {
		return nil, fmt.Errorf("temp file write failed: %w", err)
	}
	defer os.Remove(tmpFile) // Cleanup after use

	// Launch headless Chrome and print to PDF.
	var pdfBytes []byte
	allocCtx, cancel := chromedp.NewContext(ctx)
	defer cancel()

	// filepath.ToSlash converts \ to / for URL compatibility
	fileURL := "file:///" + filepath.ToSlash(tmpFile)

	err = chromedp.Run(allocCtx,
		// Navigate to the local HTML file
		chromedp.Navigate(fileURL),

		// Wait for the DOM body to be ready so fonts/images have loaded
		chromedp.WaitReady("body", chromedp.ByQuery),

		// CDP command: PrintToPDF
		chromedp.ActionFunc(func(ctx context.Context) error {
			// page.PrintToPDF() is the official Chrome DevTools Protocol command
			var err error
			pdfBytes, _, err = page.PrintToPDF().
				WithPrintBackground(true). // Renders CSS watermarks/backgrounds
				WithPaperWidth(8.27).      // A4 width in inches
				WithPaperHeight(11.69).    // A4 height in inches
				WithMarginTop(0.4).        // 0.4 inch margins
				WithMarginBottom(0.4).
				WithMarginLeft(0.4).
				WithMarginRight(0.4).
				Do(ctx)
			return err
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("chromedp PDF generation failed: %w", err)
	}

	return pdfBytes, nil
}
