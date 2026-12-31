package main

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
)

//go:embed catalog.html catalog.css catalog.js jetbrains-mono.woff2 OFL.txt
var assets embed.FS

var page = template.Must(template.ParseFS(assets, "catalog.html"))

type document struct {
	Name, URL, Format string
}

func documents(docs fs.FS) ([]document, error) {
	entries, err := fs.ReadDir(docs, ".")
	if err != nil {
		return nil, err
	}
	var list []document
	for _, entry := range entries {
		if !entry.IsDir() {
			if entry.Type()&fs.ModeSymlink == 0 {
				continue
			}
			info, err := fs.Stat(docs, entry.Name())
			if err != nil || !info.IsDir() {
				continue
			}
		}
		name := entry.Name()
		pkg, err := fs.Sub(docs, name)
		if err != nil {
			continue
		}
		start, err := documentPath(pkg)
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

func catalog(docs fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		list, err := documents(docs)
		if err != nil {
			http.Error(w, "No se pudo leer el catálogo", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'")
		if err := page.Execute(w, list); err != nil {
			log.Printf("No se pudo mostrar el catálogo: %v", err)
		}
	})
	mux.Handle("GET /assets/", http.StripPrefix("/assets", http.FileServerFS(assets)))
	files := http.StripPrefix("/docs", http.FileServerFS(docs))
	mux.HandleFunc("GET /docs/", func(w http.ResponseWriter, r *http.Request) {
		// Aislar los documentos del almacenamiento local del catálogo.
		w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-popups")
		files.ServeHTTP(w, r)
	})
	return mux
}
