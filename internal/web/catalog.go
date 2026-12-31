package web

import (
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"

	"github.com/trobukan/docv/internal/docs"
)

type document struct {
	Name, URL, Format string
}

func documents(root fs.FS) ([]document, error) {
	entries, err := fs.ReadDir(root, ".")
	if err != nil {
		return nil, err
	}
	var list []document
	for _, entry := range entries {
		if !entry.IsDir() {
			if entry.Type()&fs.ModeSymlink == 0 {
				continue
			}
			info, err := fs.Stat(root, entry.Name())
			if err != nil || !info.IsDir() {
				continue
			}
		}
		name := entry.Name()
		pkg, err := fs.Sub(root, name)
		if err != nil {
			continue
		}
		start, err := docs.StartPath(pkg)
		if err != nil {
			continue
		}
		format := "txt"
		switch {
		case start == "/":
			if _, err := fs.Stat(pkg, "index.html"); err != nil {
				format = "dir"
			} else {
				format = "html"
			}
		case strings.HasSuffix(start, "/"):
			format = "html"
		case path.Ext(start) != "":
			format = strings.ToLower(path.Ext(start)[1:])
		}
		link := url.URL{Path: "/docs/" + name + start}
		list = append(list, document{name, link.String(), format})
	}
	sort.Slice(list, func(i, j int) bool {
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	return list, nil
}

// Catalog sirve el catálogo y los documentos de todos los paquetes.
func Catalog(root fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		list, err := documents(root)
		if err != nil {
			http.Error(w, "No se pudo leer el catálogo", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'")
		if err := catalogPage.Execute(w, list); err != nil {
			log.Printf("No se pudo mostrar el catálogo: %v", err)
		}
	})
	mux.Handle("GET /assets/", staticFiles("/assets"))
	mux.Handle("GET /docs/", http.StripPrefix("/docs", Reader(root, "")))
	return mux
}
