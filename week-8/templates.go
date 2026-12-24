package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
)

// ─────────────────────────────────────────────────────────────────────────────
// TEMPLATES
// Loads all .html files from the templates/ directory.
// Uses os.ReadFile — satisfying the file/os package requirement.
// html/template auto-escapes user data to prevent XSS attacks.
// ─────────────────────────────────────────────────────────────────────────────

// Templates holds all parsed HTML templates ready for execution.
type Templates struct {
	tmpl *template.Template
}

// LoadTemplates reads every .html file in dir using os.ReadFile and parses
// them into a shared template set. Returns an error if any file is missing
// or contains a syntax error — we fail fast at startup, not on first request.
func LoadTemplates(dir string) (*Templates, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading template directory %q: %w", dir, err)
	}

	tmpl := template.New("").Funcs(template.FuncMap{
		// priorityClass maps a Priority to a CSS class name for styling
		"priorityClass": func(p Priority) string {
			switch p {
			case PriorityHigh:
				return "priority-high"
			case PriorityMedium:
				return "priority-medium"
			default:
				return "priority-low"
			}
		},
		// eq enables string equality comparison inside templates
		"eq": func(a, b string) bool { return a == b },
		// intStr converts int to string for use in template URLs (/task/{{intStr .ID}})
		"intStr": func(i int) string { return fmt.Sprintf("%d", i) },
		// priorityBadgeClass maps a Priority to the badge CSS class name
		"priorityBadgeClass": func(p Priority) string {
			switch p {
			case PriorityHigh:
				return "badge-high"
			case PriorityMedium:
				return "badge-medium"
			default:
				return "badge-low"
			}
		},
	})

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".html" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(path) // os package usage — file/directory requirement
		if err != nil {
			return nil, fmt.Errorf("reading template %q: %w", path, err)
		}
		if _, err = tmpl.New(entry.Name()).Parse(string(content)); err != nil {
			return nil, fmt.Errorf("parsing template %q: %w", entry.Name(), err)
		}
	}

	return &Templates{tmpl: tmpl}, nil
}

// Render executes the named template writing to w.
// Sets Content-Type and returns a descriptive error on failure.
func (t *Templates) Render(w http.ResponseWriter, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.tmpl.ExecuteTemplate(w, name, data); err != nil {
		return fmt.Errorf("executing template %q: %w", name, err)
	}
	return nil
}
