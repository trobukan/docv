package web

import (
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/trobukan/docv/internal/markdown"
)

type article struct {
	Package, Name, FilesURL string
	Catalog, Listing        bool
	Breadcrumbs             []fileLink
	Entries                 []fileLink
	Frame                   string
	Content                 template.HTML
	Text                    *string
}

type fileLink struct {
	Name, URL string
}

// Reader sirve un paquete o, si pkg está vacío, lo obtiene de la ruta.
func Reader(docs fs.FS, pkg string) http.Handler {
	files := http.FileServerFS(docs)
	mux := http.NewServeMux()
	if pkg == "" {
		mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/", http.StatusFound)
		})
	} else {
		mux.Handle("GET /-docv/", staticFiles("/-docv"))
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
		data := article{Package: pkg, Name: name, Catalog: pkg == ""}
		if data.Catalog {
			data.Package, data.Name, _ = strings.Cut(name, "/")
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
		isText := browser && isPlainTextName(name, ext)
		if !isMarkdown && !isText && !(browser && (ext == ".html" || ext == ".htm")) {
			serveFile()
			return
		}
		if info, err := fs.Stat(docs, name); err != nil || !info.Mode().IsRegular() {
			serveFile()
			return
		}
		if isMarkdown || isText {
			renderDocument(w, docs, name, data, isMarkdown)
			return
		}
		query.Set("raw", "1")
		data.Frame = "?" + query.Encode()
		renderArticle(w, data)
	})
	return mux
}

func isPlainTextName(name, ext string) bool {
	if ext == ".txt" {
		return true
	}
	switch strings.ToLower(path.Base(name)) {
	case "readme", "license", "licence", "copying", "authors", "changelog", "install", "news", "notice":
		return true
	}
	return false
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
		isDir := entry.IsDir()
		if entry.Type()&fs.ModeSymlink != 0 {
			info, err := fs.Stat(docs, path.Join(dir, name))
			if err != nil {
				continue
			}
			isDir = info.IsDir()
		}
		if isDir {
			name += "/"
			link += "/?files"
		}
		data.Entries = append(data.Entries, fileLink{name, link})
	}
	renderArticle(w, data)
}

func renderArticle(w http.ResponseWriter, data article) {
	directory, filename := path.Split(data.Name)
	link := "/"
	if data.Catalog {
		link = "/docs/" + url.PathEscape(data.Package) + "/"
	}
	data.Breadcrumbs = append(data.Breadcrumbs, fileLink{data.Package, link + "?files"})
	for part := range strings.SplitSeq(directory, "/") {
		if part == "" {
			continue
		}
		link += url.PathEscape(part) + "/"
		data.Breadcrumbs = append(data.Breadcrumbs, fileLink{part, link + "?files"})
	}
	data.FilesURL = link + "?files"
	if filename != "" {
		data.Breadcrumbs = append(data.Breadcrumbs, fileLink{Name: filename})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'")
	if err := readerPage.Execute(w, data); err != nil {
		log.Printf("No se pudo mostrar el documento: %v", err)
	}
}

func renderDocument(w http.ResponseWriter, docs fs.FS, name string, data article, isMarkdown bool) {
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
	if isMarkdown {
		data.Content, err = markdown.Render(source)
		if err != nil {
			http.Error(w, "No se pudo convertir el documento", http.StatusInternalServerError)
			return
		}
	} else {
		text := string(source)
		binary := !utf8.ValidString(text) || strings.ContainsFunc(text, func(r rune) bool {
			return unicode.IsControl(r) && !strings.ContainsRune("\t\n\r\f", r)
		})
		if binary {
			http.Error(w, "El archivo no es texto plano UTF-8", http.StatusUnsupportedMediaType)
			return
		}
		data.Text = &text
	}
	renderArticle(w, data)
}
