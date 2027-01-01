package web

import (
	"bytes"
	"compress/bzip2"
	"compress/gzip"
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

	"github.com/ulikunitz/xz"

	"github.com/trobukan/docv/internal/infodoc"
	"github.com/trobukan/docv/internal/manpage"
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
	Man                     *manpage.Page
	Info                    *infoNode
}

type fileLink struct {
	Name, URL string
}

type infoNode struct {
	Name, Text string
	Links      []fileLink
}

const documentSandbox = "sandbox allow-scripts allow-popups"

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
		serveFile := func() {
			w.Header().Set("Content-Security-Policy", documentSandbox)
			files.ServeHTTP(w, r)
		}
		if query.Has("raw") {
			serveFile()
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		data := article{Package: pkg, Name: name, Catalog: pkg == ""}
		if data.Catalog {
			data.Package, data.Name, _ = strings.Cut(name, "/")
		}
		browser := strings.Contains(r.Header.Get("Accept"), "text/html")
		iframe := r.Header.Get("Sec-Fetch-Dest") == "iframe"
		if !iframe && strings.HasSuffix(r.URL.Path, "/") && (browser || query.Has("files")) {
			index := name + "index.html"
			if info, err := fs.Stat(docs, index); query.Has("files") || err != nil || !info.Mode().IsRegular() {
				renderListing(w, docs, path.Clean(name), data)
				return
			}
			name = index
			data.Name += "index.html"
		}
		ext := path.Ext(name)
		var compression string
		switch strings.ToLower(ext) {
		case ".gz":
			compression = "gzip"
		case ".bz2":
			compression = "bzip2"
		case ".xz":
			compression = "XZ"
		}
		compressed := compression != ""
		innerName := name
		if compressed {
			innerName = strings.TrimSuffix(name, ext)
		}
		format := documentFormat(innerName)
		preview := browser || (!compressed && format == "markdown")
		decompressedHTML := compressed && format == "html" && query.Has("decompressed")
		htmlPosition := format == "html" && query.Has("docv-position")
		if !decompressedHTML && !htmlPosition && (iframe || format == "" || !preview) {
			serveFile()
			return
		}
		if info, err := fs.Stat(docs, name); err != nil || !info.Mode().IsRegular() {
			serveFile()
			return
		}
		if format != "html" || decompressedHTML || htmlPosition {
			renderDocument(w, docs, name, data, format, compression, query)
			return
		}
		query.Set("docv-position", "0")
		if compressed {
			query.Set("decompressed", "1")
		}
		data.Frame = "?" + query.Encode()
		renderArticle(w, data)
	})
	return mux
}

func documentFormat(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".md", ".markdown":
		return "markdown"
	case ".html", ".htm":
		return "html"
	case ".txt":
		return "text"
	case ".info":
		return "info"
	}
	switch strings.ToLower(path.Base(name)) {
	case "readme", "license", "licence", "copying", "authors", "changelog", "install", "news", "notice":
		return "text"
	}
	if manpage.IsName(name) {
		return "man"
	}
	return ""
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

func renderDocument(w http.ResponseWriter, docs fs.FS, name string, data article, format, compression string, query url.Values) {
	file, err := docs.Open(name)
	if err != nil {
		http.Error(w, "No se pudo abrir el documento", http.StatusForbidden)
		return
	}
	defer file.Close()

	htmlPosition := query.Has("docv-position")
	if format == "html" && compression == "" {
		writeHTML(w, file, "text/html; charset=utf-8", htmlPosition)
		return
	}

	var reader io.Reader = file
	switch compression {
	case "gzip":
		decoded, err := gzip.NewReader(file)
		if err != nil {
			http.Error(w, "No se pudo descomprimir el archivo gzip", http.StatusUnprocessableEntity)
			return
		}
		defer decoded.Close()
		reader = decoded
	case "bzip2":
		reader = bzip2.NewReader(file)
	case "XZ":
		config := xz.ReaderConfig{DictCap: 64 << 20}
		reader, err = config.NewReader(file)
		if err != nil {
			http.Error(w, "No se pudo descomprimir el archivo XZ", http.StatusUnprocessableEntity)
			return
		}
	}

	const limit = 8 << 20
	source, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		if compression != "" {
			http.Error(w, "No se pudo descomprimir el archivo "+compression, http.StatusUnprocessableEntity)
		} else {
			http.Error(w, "No se pudo leer el documento", http.StatusInternalServerError)
		}
		return
	}
	if len(source) > limit {
		http.Error(w, "El documento supera los 8 MiB", http.StatusRequestEntityTooLarge)
		return
	}
	switch format {
	case "html":
		writeHTML(w, bytes.NewReader(source), "text/html", htmlPosition)
		return
	case "markdown":
		data.Content, err = markdown.Render(source)
		if err != nil {
			http.Error(w, "No se pudo convertir el documento", http.StatusInternalServerError)
			return
		}
	case "man":
		page, err := manpage.Parse(string(source))
		if err != nil {
			http.Error(w, "No se pudo interpretar la página man", http.StatusUnprocessableEntity)
			return
		}
		data.Man = &page
	case "info":
		renderInfo(w, string(source), data, query.Get("node"))
		return
	case "text":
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

func renderInfo(w http.ResponseWriter, source string, data article, name string) {
	document, err := infodoc.Parse(source)
	if err == infodoc.ErrSplit {
		http.Error(w, "Los manuales Info divididos en varios archivos aún no son compatibles", http.StatusUnprocessableEntity)
		return
	}
	if err != nil {
		http.Error(w, "No se pudo interpretar el manual Info", http.StatusUnprocessableEntity)
		return
	}
	if name == "" {
		name = document.Start
	}
	node, ok := document.Nodes[name]
	if !ok {
		http.Error(w, "Nodo Info no disponible", http.StatusNotFound)
		return
	}
	data.Info = &infoNode{Name: name, Text: node.Text}
	for _, link := range []struct{ label, target string }{
		{"Anterior", node.Prev},
		{"Superior", node.Up},
		{"Siguiente", node.Next},
	} {
		if _, exists := document.Nodes[link.target]; exists {
			data.Info.Links = append(data.Info.Links, fileLink{
				Name: link.label + ": " + link.target,
				URL:  "?" + url.Values{"node": {link.target}}.Encode(),
			})
		}
	}
	renderArticle(w, data)
}

func writeHTML(w http.ResponseWriter, source io.Reader, contentType string, position bool) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Security-Policy", documentSandbox)
	if position {
		source = io.MultiReader(source, strings.NewReader("\n<script>\n"), bytes.NewReader(framePositionScript), strings.NewReader("</script>"))
	}
	if _, err := io.Copy(w, source); err != nil {
		log.Printf("No se pudo enviar el documento: %v", err)
	}
}
