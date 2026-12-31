package main

import (
	"bytes"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(codeRenderer{}, 500))),
)

var readerPage = template.Must(template.ParseFS(assets, "reader.html"))

type article struct {
	Name    string
	Catalog bool
	Content template.HTML
}

func reader(docs fs.FS, inCatalog bool) http.Handler {
	files := http.FileServerFS(docs)
	mux := http.NewServeMux()
	if !inCatalog {
		mux.Handle("GET /-docv/", http.StripPrefix("/-docv", http.FileServerFS(assets)))
	}
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		switch strings.ToLower(path.Ext(name)) {
		case ".md", ".markdown":
			if info, err := fs.Stat(docs, name); err == nil && info.Mode().IsRegular() {
				renderMarkdown(w, docs, name, inCatalog)
				return
			}
		}
		if inCatalog {
			w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-popups")
		}
		files.ServeHTTP(w, r)
	})
	return mux
}

func renderMarkdown(w http.ResponseWriter, docs fs.FS, name string, inCatalog bool) {
	file, err := docs.Open(name)
	if err != nil {
		http.Error(w, "No se pudo abrir el documento", http.StatusForbidden)
		return
	}
	defer file.Close()
	const limit = 8 << 20
	source, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		http.Error(w, "No se pudo leer el documento", http.StatusInternalServerError)
		return
	}
	if len(source) > limit {
		http.Error(w, "El documento supera los 8 MiB", http.StatusRequestEntityTooLarge)
		return
	}
	var html bytes.Buffer
	if err := markdown.Convert(source, &html); err != nil {
		http.Error(w, "No se pudo convertir el documento", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; base-uri 'none'; form-action 'none'")
	// Goldmark omite el HTML crudo y las URL peligrosas por defecto.
	data := article{name, inCatalog, template.HTML(html.String())}
	if err := readerPage.Execute(w, data); err != nil {
		log.Printf("No se pudo mostrar el documento: %v", err)
	}
}
