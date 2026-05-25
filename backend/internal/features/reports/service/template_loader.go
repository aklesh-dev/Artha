package service

import (
	"fmt"
	"html/template"
	"path/filepath"
	"sync"
)

// TemplateCache avoids re-reading files on every request (production optimization)
type TemplateCache struct {
	templates map[string]*template.Template
	mu        sync.RWMutex
	basePath  string
}

func NewTemplateCache(basePath string) *TemplateCache {
	return &TemplateCache{
		templates: make(map[string]*template.Template),
		basePath:  basePath,
	}
}

// Load loads and caches a template by name+version
func (c *TemplateCache) Load(name, version string) (*template.Template, error) {
	key := fmt.Sprintf("%s:%s", name, version)

	// Check cache first (with read lock)
	c.mu.RLock()
	if tpl, exists := c.templates[key]; exists {
		c.mu.RUnlock()
		return tpl, nil
	}
	c.mu.RUnlock()

	// Cache miss: load from disk (with write lock)
	c.mu.Lock()
	defer c.mu.Unlock()

	// Double-check after acquiring write lock (prevent race)
	if tpl, exists := c.templates[key]; exists {
		return tpl, nil
	}

	// Load base layout + content template
	basePath := filepath.Join(c.basePath, "base.html")
	contentPath := filepath.Join(c.basePath, fmt.Sprintf("%s.html", name))

	tpl, err := template.ParseFiles(basePath, contentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	// Cache for next request
	c.templates[key] = tpl
	return tpl, nil
}

// Reload clears cache (useful in development when editing templates)
func (c *TemplateCache) Reload() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.templates = make(map[string]*template.Template)
}
