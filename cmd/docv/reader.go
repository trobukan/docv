package main

import (
	"bytes"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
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
	Package, Name, FilesURL string
	Catalog, Listing        bool
	Entries                 []fileLink
	Frame                   string
	Content                 template.HTML
}

type fileLink struct {
	Name, URL string
}

// Un paquete vacío indica que la primera parte de la ruta identifica el paquete.
func reader(docs fs.FS, pkg string) http.Handler {
	files := http.FileServerFS(docs)
	mux := http.NewServeMux()
	if pkg == "" {
		mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/", http.StatusFound)
		})
	} else {
		mux.Handle("GET /-docv/", http.StripPrefix("/-docv", http.FileServerFS(assets)))
	}
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Accept, Sec-Fetch-Dest")
		query := r.URL.Query()
		// El marco y sus recursos reciben el contenido original, siempre aislado.
		serveFile := func() {
			w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-popups")
			files.ServeHTTP(w, r)
		}
		if query.Has("raw") || r.Header.Get("Sec-Fetch-Dest") == "iframe" {
			serveFile()
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		data := article{Package: pkg, Name: name, Catalog: pkg == "", FilesURL: "/?files"}
		if data.Catalog {
			data.Package, data.Name, _ = strings.Cut(name, "/")
			data.FilesURL = "/docs/" + url.PathEscape(data.Package) + "/?files"
		}
		browser := strings.Contains(r.Header.Get("Accept"), "text/html")
		if strings.HasSuffix(r.URL.Path, "/") && (browser || query.Has("files")) {
			index := name + "index.html"
			if info, err := fs.Stat(docs, index); query.Has("files") || err != nil || !info.Mode().IsRegular() {
				renderListing(w, docs, path.Clean(name), data)
				return
			}
			name = index
			data.Name += "index.html"
		}
		ext := strings.ToLower(path.Ext(name))
		isMarkdown := ext == ".md" || ext == ".markdown"
		if !isMarkdown && !(browser && (ext == ".html" || ext == ".htm")) {
			serveFile()
			return
		}
		if info, err := fs.Stat(docs, name); err != nil || !info.Mode().IsRegular() {
			serveFile()
			return
		}
		if isMarkdown {
			renderMarkdown(w, docs, name, data)
			return
		}
		query.Set("raw", "1")
		data.Frame = "?" + query.Encode()
		renderArticle(w, data)
	})
	return mux
}

func renderListing(w http.ResponseWriter, docs fs.FS, dir string, data article) {
	entries, err := fs.ReadDir(docs, dir)
	if err != nil {
		http.Error(w, "Directorio no disponible", http.StatusNotFound)
		return
	}
	data.Listing = true
	for _, entry := range entries {
		name := entry.Name()
		link := "./" + url.PathEscape(name)
		if entry.IsDir() {
			name += "/"
			link += "/?files"
		}
		data.Entries = append(data.Entries, fileLink{name, link})
	}
	renderArticle(w, data)
}

func renderArticle(w http.ResponseWriter, data article) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'")
	if err := readerPage.Execute(w, data); err != nil {
		log.Printf("No se pudo mostrar el documento: %v", err)
	}
}

func renderMarkdown(w http.ResponseWriter, docs fs.FS, name string, data article) {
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
	// Goldmark omite el HTML crudo y las URL peligrosas por defecto.
	data.Content = template.HTML(html.String())
	renderArticle(w, data)
}
