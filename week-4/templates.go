package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// TEMPLATES
// Go's html/template package automatically escapes values inserted into HTML,
// protecting against XSS attacks without any extra work from us.
//
// We load template files from disk using os.ReadFile — this is where the
// os/file package usage requirement is satisfied.
// ─────────────────────────────────────────────────────────────────────────────

// Templates holds all parsed HTML templates ready for execution.
type Templates struct {
	tmpl *template.Template // single template set containing all named templates
}

// LoadTemplates reads every .html file inside the given directory from disk
// using os.ReadFile, parses them all into a single template set, and returns
// a *Templates ready to use.
//
// Returning an error (rather than panicking) is idiomatic Go error handling —
// the caller decides what to do with a failure.
func LoadTemplates(dir string) (*Templates, error) {
	// Use os.ReadDir to list the template directory — file/directory usage
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading template directory %q: %w", dir, err)
	}

	// Start with an empty template set — we'll add each file to it
	tmpl := template.New("")

	// Add a helper function available inside all templates:
	// {{ priorityClass "High" }} → "priority-high"   (used for CSS classes)
	tmpl.Funcs(template.FuncMap{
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
		// eq allows equality comparison inside templates: {{ if eq .Filter "done" }}
		"eq": func(a, b string) bool { return a == b },
		// lower converts a value to lowercase string
		"lower": func(v interface{}) string { return strings.ToLower(fmt.Sprintf("%v", v)) },
	})

	for _, entry := range entries {
		// Skip sub-directories and non-.html files
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".html" {
			continue
		}

		path := filepath.Join(dir, entry.Name())

		// os.ReadFile reads the entire file into memory — this satisfies the
		// "use os or io package" requirement of the task.
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading template file %q: %w", path, err)
		}

		// Parse the file content into a named template using the file's basename
		// e.g.  templates/index.html  →  template named "index.html"
		_, err = tmpl.New(entry.Name()).Parse(string(content))
		if err != nil {
			return nil, fmt.Errorf("parsing template %q: %w", entry.Name(), err)
		}
	}

	return &Templates{tmpl: tmpl}, nil
}

// Render executes the named template, writing the result to the ResponseWriter.
// It sets the correct Content-Type header and returns any rendering error to
// the caller for proper HTTP error handling.
func (t *Templates) Render(w http.ResponseWriter, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.tmpl.ExecuteTemplate(w, name, data); err != nil {
		return fmt.Errorf("executing template %q: %w", name, err)
	}
	return nil
}
