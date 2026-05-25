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
	os.MkdirAll(tempDir, 0755)
	return &PDFRenderer{templateCache: cache, tempDir: tempDir}
}

// Render generates PDF bytes from template name + data
func (r *PDFRenderer) Render(ctx context.Context, templateName, templateVersion string, data interface{}) ([]byte, error) {
	// 1️⃣ Load & execute template → HTML
	tpl, err := r.templateCache.Load(templateName, templateVersion)
	if err != nil {
		return nil, fmt.Errorf("template load failed: %w", err)
	}

	var htmlBuf bytes.Buffer
	if err := tpl.Execute(&htmlBuf, data); err != nil {
		return nil, fmt.Errorf("template execution failed: %w", err)
	}

	// 2️⃣ Write to temp file (chromedp requires file:// URL for reliable rendering)
	tmpFile := filepath.Join(r.tempDir, fmt.Sprintf("report_%s.html", templateName))
	if err := os.WriteFile(tmpFile, htmlBuf.Bytes(), 0644); err != nil {
		return nil, fmt.Errorf("temp file write failed: %w", err)
	}
	defer os.Remove(tmpFile) // Cleanup after use

	// 3️⃣ Launch headless Chrome & print to PDF
	var pdfBytes []byte
	allocCtx, cancel := chromedp.NewContext(ctx)
	defer cancel()

	// filepath.ToSlash() converts \ to / for URL compatibility
	fileURL := "file:///" + filepath.ToSlash(tmpFile)

	// Optional safety check: ensure file exists before navigating
	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("template file not found at %s", tmpFile)
	}

	err = chromedp.Run(allocCtx,
		// Navigate to the local HTML file
		chromedp.Navigate(fileURL),

		// Wait for DOM to be ready & fonts/images to load
		chromedp.ActionFunc(func(ctx context.Context) error {
			return chromedp.WaitReady("body", chromedp.ByQuery).Do(ctx)
		}),

		// 🔹 CDP Command: PrintToPDF
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			// page.PrintToPDF() is the official Chrome DevTools Protocol command
			pdfBytes, _, err = page.PrintToPDF().
				WithPrintBackground(true). // ✅ Renders CSS watermarks/backgrounds
				WithPaperWidth(8.27).      // A4 width in inches
				WithPaperHeight(11.69).    // A4 height in inches
				WithMarginTop(0.4).        // 0.4 inch top margin
				WithMarginBottom(0.4).     // 0.4 inch bottom margin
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
