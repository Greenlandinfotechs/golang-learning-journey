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
// Loads all .html files from the templates/ directory using os.ReadFile.
// This satisfies the file/os package usage requirement.
// ─────────────────────────────────────────────────────────────────────────────

// Templates holds all parsed HTML templates in a single template set.
type Templates struct {
    tmpl *template.Template
}

// LoadTemplates reads every .html file from dir using os.ReadFile and parses
// them all into one shared template set. Returns an error if any file is
// missing or has a syntax error — caller decides what to do (we fail fast).
func LoadTemplates(dir string) (*Templates, error) {
    entries, err := os.ReadDir(dir)
    if err != nil {
        return nil, fmt.Errorf("reading template directory %q: %w", dir, err)
    }

    tmpl := template.New("").Funcs(template.FuncMap{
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
        "eq": func(a, b string) bool { return a == b },
    })

    for _, entry := range entries {
        if entry.IsDir() || filepath.Ext(entry.Name()) != ".html" {
            continue
        }

        path := filepath.Join(dir, entry.Name())
        content, err := os.ReadFile(path)
        if err != nil {
            return nil, fmt.Errorf("reading template %q: %w", path, err)
        }

        if _, err = tmpl.New(entry.Name()).Parse(string(content)); err != nil {
            return nil, fmt.Errorf("parsing template %q: %w", entry.Name(), err)
        }
    }

    return &Templates{tmpl: tmpl}, nil
}

// Render executes the named template, writing the output to w.
// Sets the Content-Type header and returns a descriptive error on failure.
func (t *Templates) Render(w http.ResponseWriter, name string, data any) error {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    if err := t.tmpl.ExecuteTemplate(w, name, data); err != nil {
        return fmt.Errorf("executing template %q: %w", name, err)
    }
    return nil
}
