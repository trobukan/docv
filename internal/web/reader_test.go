package web

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ulikunitz/xz"
)

func TestReaderNavigation(t *testing.T) {
	docs := fstest.MapFS{
		"pkg #1/index.html":   {Data: []byte("original")},
		"pkg #1/sub/guide.md": {Data: []byte("# Guía")},
		"pkg #1/site.css":     {Data: []byte("body {}")},
	}
	pkg, err := fs.Sub(docs, "pkg #1")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		handler http.Handler
		root    string
		catalog bool
	}{
		{Catalog(docs), "/docs/pkg%20%231/", true},
		{Reader(pkg, "pkg #1"), "/", false},
	} {
		for _, check := range []struct{ path, want string }{
			{"", `<iframe sandbox="allow-scripts allow-popups"`},
			{"", `data-package="pkg #1" data-document="index.html"`},
			{"?files", `href="./index.html"`},
			{"sub/guide.md", `href="` + tc.root + `sub/?files">archivos</a>`},
			{"sub/guide.md", `data-package="pkg #1" data-document="sub/guide.md"`},
			{"sub/guide.md", `href="` + tc.root + `?files">pkg #1</a> / <a href="` + tc.root + `sub/?files">sub</a> / <span aria-current="page">guide.md</span>`},
			{"?raw=1", "original"},
			{"site.css", "body {}"},
		} {
			req := httptest.NewRequest("GET", tc.root+check.path, nil)
			req.Header.Set("Accept", "text/html")
			w := httptest.NewRecorder()
			tc.handler.ServeHTTP(w, req)
			body := w.Body.String()
			if w.Code != 200 || !strings.Contains(body, check.want) {
				t.Errorf("%s: esperado %q, recibido %d %s", req.URL, check.want, w.Code, body)
			}
			if check.path == "?raw=1" || check.path == "site.css" {
				if !strings.HasPrefix(w.Header().Get("Content-Security-Policy"), "sandbox ") || body != check.want {
					t.Errorf("%s: recurso modificado o sin aislamiento", req.URL)
				}
			} else if strings.Contains(body, `href="/#volver"`) != tc.catalog {
				t.Errorf("%s: enlace al catálogo incorrecto", req.URL)
			}
		}
	}
}

func TestReaderFileBrowser(t *testing.T) {
	handler := Catalog(fstest.MapFS{
		"pkg #1/examples here/en/guide #1.md": {Data: []byte("# Guía")},
		"pkg #1/examples here/en/page #1.htm": {Data: []byte("<h1>HTML</h1>")},
		"pkg #1/examples here/empty dir":      {Mode: fs.ModeDir},
		"pkg #1/LICENSE":                      {Data: []byte("licencia")},
	})
	const root = "/docs/pkg%20%231/"
	const examples = root + "examples%20here/"
	const english = examples + "en/"
	for _, tc := range []struct {
		url  string
		want []string
	}{
		{"/", []string{`href="` + root + `"`}},
		{root, []string{`href="./examples%20here/?files"`, `href="./LICENSE"`}},
		{examples + "?files", []string{`href="./en/?files"`, `href="./empty%20dir/?files"`}},
		{english + "?files", []string{`href="./guide%20%231.md"`, `href="./page%20%231.htm"`, `href="` + examples + `?files">examples here</a>`}},
		{english + "guide%20%231.md", []string{`>Guía</h1>`, `href="` + english + `?files">archivos</a>`}},
		{english + "page%20%231.htm", []string{`src="?docv-position=0"`, `href="` + english + `?files">archivos</a>`}},
		{examples + "empty%20dir/?files", []string{"directorio vacío", `href="` + examples + `?files">examples here</a>`}},
	} {
		req := httptest.NewRequest("GET", tc.url, nil)
		req.Header.Set("Accept", "text/html")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		for _, want := range tc.want {
			if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
				t.Errorf("GET %s: estado %d, esperado 200 con %q", tc.url, w.Code, want)
			}
		}
	}
}

func TestReaderFileBrowserSymlinks(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "docs")
	pkg := filepath.Join(dir, "pkg")
	if err := os.MkdirAll(filepath.Join(pkg, "examples"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "private.md"), []byte("sentinela privada"), 0600); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{
		"examples alias": "examples",
		"outside-dir":    "../..",
		"outside.md":     "../../private.md",
	} {
		if err := os.Symlink(target, filepath.Join(pkg, name)); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	packageRoot, err := root.OpenRoot("pkg")
	if err != nil {
		t.Fatal(err)
	}
	defer packageRoot.Close()

	for _, tc := range []struct {
		handler http.Handler
		root    string
	}{
		{Catalog(root.FS()), "/docs/pkg/"},
		{Reader(packageRoot.FS(), "pkg"), "/"},
	} {
		get := func(path string) *httptest.ResponseRecorder {
			req := httptest.NewRequest("GET", tc.root+path, nil)
			req.Header.Set("Accept", "text/html")
			w := httptest.NewRecorder()
			tc.handler.ServeHTTP(w, req)
			return w
		}
		listing := get("?files")
		if body := listing.Body.String(); listing.Code != 200 ||
			!strings.Contains(body, `href="./examples%20alias/?files"`) ||
			strings.Contains(body, "outside") {
			t.Errorf("%s: listado inesperado: %d %s", tc.root, listing.Code, body)
		}
		alias := get("examples%20alias/?files")
		if alias.Code != 200 || !strings.Contains(alias.Body.String(), "directorio vacío") {
			t.Errorf("%s: no se pudo listar el directorio enlazado", tc.root)
		}
		for _, path := range []string{"outside-dir/?files", "outside-dir/private.md", "outside.md", "outside.md?raw=1"} {
			w := get(path)
			if w.Code < 400 || strings.Contains(w.Body.String(), "sentinela privada") {
				t.Errorf("GET %s%s: se esperaba que el acceso fuera rechazado, estado %d", tc.root, path, w.Code)
			}
		}
	}
}

func TestMarkdownReader(t *testing.T) {
	docs := fstest.MapFS{
		"pkg/README.MD": {Data: []byte("# Guide\n\n[Next](next.md)\n\n![Logo](logo.png)\n\n|a|b|\n|---|---|\n|1|2|\n\n```go\nx := 1\n```\n\n<script>alert(1)</script>\n\n[unsafe](javascript:alert(1))")},
	}
	for _, tc := range []struct {
		handler        http.Handler
		prefix, assets string
	}{
		{Catalog(docs), "/docs", "/assets"},
		{Reader(docs, "local"), "", "/-docv"},
	} {
		w := httptest.NewRecorder()
		tc.handler.ServeHTTP(w, httptest.NewRequest("GET", tc.prefix+"/pkg/README.MD", nil))
		body := w.Body.String()
		for _, want := range []string{`<h1 id="guide">Guide</h1>`, `href="next.md"`, `src="logo.png"`, `<table>`, `class="language-go"`, tc.assets + "/reader.js"} {
			if !strings.Contains(body, want) {
				t.Errorf("falta %q en %s", want, body)
			}
		}
		if strings.Contains(body, "alert(1)") || !strings.Contains(w.Header().Get("Content-Security-Policy"), "img-src 'self'") {
			t.Error("el lector debe bloquear scripts e imágenes externas")
		}
	}
}

func TestPlainTextReader(t *testing.T) {
	const text = "\n\tPrimera línea\n  <h1>Texto</h1> & fin\n"
	docs := fstest.MapFS{
		"pkg/guide.TXT":   {Data: []byte(text)},
		"pkg/ReadMe":      {Data: []byte("Léeme")},
		"pkg/LICENSE":     {Data: []byte("Licencia")},
		"pkg/copying":     {},
		"pkg/invalid.txt": {Data: []byte{0xff}},
		"pkg/binary.txt":  {Data: []byte("datos\x00")},
		"pkg/actual.bin":  {Data: []byte("datos\x00")},
	}
	for _, mode := range []struct {
		name    string
		handler http.Handler
		prefix  string
	}{
		{"catálogo", Catalog(docs), "/docs"},
		{"directo", Reader(docs, "local"), ""},
	} {
		t.Run(mode.name, func(t *testing.T) {
			for _, tc := range []struct {
				path, accept, want string
				status             int
				rendered           bool
			}{
				{"guide.TXT", "text/html", "<pre class=\"plain-text\">\n\n\tPrimera línea\n  &lt;h1&gt;Texto&lt;/h1&gt; &amp; fin\n</pre>", 200, true},
				{"ReadMe", "text/html", "Léeme</pre>", 200, true},
				{"LICENSE", "text/html", "Licencia</pre>", 200, true},
				{"copying", "text/html", "<pre class=\"plain-text\">\n</pre>", 200, true},
				{"invalid.txt", "text/html", "El archivo no es texto plano UTF-8\n", 415, false},
				{"binary.txt", "text/html", "El archivo no es texto plano UTF-8\n", 415, false},
				{"actual.bin", "text/html", "datos\x00", 200, false},
				{"guide.TXT?raw=1", "text/html", text, 200, false},
				{"guide.TXT", "text/plain", text, 200, false},
			} {
				t.Run(tc.path+"/"+tc.accept, func(t *testing.T) {
					req := httptest.NewRequest("GET", mode.prefix+"/pkg/"+tc.path, nil)
					req.Header.Set("Accept", tc.accept)
					w := httptest.NewRecorder()
					mode.handler.ServeHTTP(w, req)
					body := w.Body.String()
					matches := body == tc.want
					if tc.rendered {
						matches = strings.Contains(body, tc.want) &&
							w.Header().Get("Content-Type") == "text/html; charset=utf-8"
					}
					if w.Code != tc.status || !matches {
						t.Errorf("GET %s: estado %d, cuerpo %q", req.URL, w.Code, body)
					}
				})
			}
		})
	}
}

func TestPlainTextReaderSizeLimit(t *testing.T) {
	const limit = 8 << 20
	for _, tc := range []struct {
		name         string
		size, status int
	}{
		{"en el límite", limit, http.StatusOK},
		{"sobre el límite", limit + 1, http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := []byte(strings.Repeat("a", tc.size-1) + "Z")
			handler := Reader(fstest.MapFS{"README": {Data: file}}, "local")
			req := httptest.NewRequest("GET", "/README", nil)
			req.Header.Set("Accept", "text/html")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tc.status || (tc.status == http.StatusOK && !strings.Contains(w.Body.String(), "Z</pre>")) {
				t.Errorf("tamaño %d: se recibió estado %d, se esperaba %d con el contenido correspondiente", tc.size, w.Code, tc.status)
			}
		})
	}
}

func TestGzipReader(t *testing.T) {
	text := gzipData(t, "\n\tLéeme\n  <h1>Texto literal</h1>\n")
	page := "<h1>Página comprimida</h1>"
	badChecksum := bytes.Clone(text)
	badChecksum[len(badChecksum)-8] ^= 1
	docs := fstest.MapFS{
		"pkg/README.GZ":        {Data: text},
		"pkg/guide.md.gz":      {Data: gzipData(t, "# Guía\n\n[README](README.GZ)")},
		"pkg/page.htm.gz":      {Data: gzipData(t, page)},
		"pkg/invalid.txt.gz":   {Data: []byte("sin cabecera gzip")},
		"pkg/truncated.txt.gz": {Data: text[:len(text)-4]},
		"pkg/checksum.txt.gz":  {Data: badChecksum},
		"pkg/archive.tar.gz":   {Data: text},
	}
	for _, mode := range []struct {
		name    string
		handler http.Handler
		prefix  string
	}{
		{"catálogo", Catalog(docs), "/docs"},
		{"directo", Reader(docs, "local"), ""},
	} {
		for _, tc := range []struct {
			path         string
			accept, dest string
			status       int
			want         string
			raw          bool
		}{
			{"?files", "text/html", "", 200, `href="./README.GZ"`, false},
			{"README.GZ", "text/html", "document", 200, "\n\tLéeme\n  &lt;h1&gt;Texto literal&lt;/h1&gt;\n</pre>", false},
			{"guide.md.gz", "text/html", "document", 200, `>Guía</h1>`, false},
			{"page.htm.gz", "text/html", "document", 200, `src="?decompressed=1&amp;docv-position=0"`, false},
			{"page.htm.gz?decompressed=1", "text/html", "iframe", 200, page, false},
			{"invalid.txt.gz", "text/html", "document", 422, "No se pudo descomprimir", false},
			{"truncated.txt.gz", "text/html", "document", 422, "No se pudo descomprimir", false},
			{"checksum.txt.gz", "text/html", "document", 422, "No se pudo descomprimir", false},
			{"archive.tar.gz", "text/html", "document", 200, "", true},
			{"README.GZ?raw=1", "text/html", "document", 200, "", true},
			{"README.GZ", "*/*", "", 200, "", true},
		} {
			t.Run(mode.name+"/"+tc.path+"/"+tc.dest, func(t *testing.T) {
				req := httptest.NewRequest("GET", mode.prefix+"/pkg/"+tc.path, nil)
				req.Header.Set("Accept", tc.accept)
				req.Header.Set("Sec-Fetch-Dest", tc.dest)
				w := httptest.NewRecorder()
				mode.handler.ServeHTTP(w, req)
				if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
					t.Fatalf("GET %s: esperado %d con %q, recibido %d", req.URL, tc.status, tc.want, w.Code)
				}
				if tc.raw && !bytes.Equal(w.Body.Bytes(), text) {
					t.Errorf("GET %s: el archivo original cambió", req.URL)
				}
				if tc.dest == "iframe" && (!strings.HasPrefix(w.Header().Get("Content-Security-Policy"), "sandbox ") || w.Body.String() != page) {
					t.Errorf("GET %s: HTML descomprimido modificado o sin aislamiento", req.URL)
				}
			})
		}
	}
}

func TestGzipReaderSizeLimit(t *testing.T) {
	const limit = 8 << 20
	exact := gzipData(t, strings.Repeat("a", limit-1)+"Z")
	// El límite también se aplica al concatenar miembros gzip.
	over := append(bytes.Clone(exact), gzipData(t, "x")...)
	handler := Reader(fstest.MapFS{
		"exact.txt.gz": {Data: exact},
		"over.txt.gz":  {Data: over},
	}, "local")
	for _, tc := range []struct {
		name   string
		status int
		want   string
	}{
		{"exact.txt.gz", http.StatusOK, "Z</pre>"},
		{"over.txt.gz", http.StatusRequestEntityTooLarge, "supera los 8 MiB"},
	} {
		req := httptest.NewRequest("GET", "/"+tc.name, nil)
		req.Header.Set("Accept", "text/html")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("GET %s: esperado %d con %q, recibido %d", req.URL, tc.status, tc.want, w.Code)
		}
	}
}

func TestBzip2Reader(t *testing.T) {
	// bzip2 solo ofrece un lector en la biblioteca estándar.
	text := decodeBzip2Fixture(t, "QlpoOTFBWSZTWd494FQAAADflAAwQACgBQAEBAAiZpRAACAIACAAIiNAZNDTEKBpoZGTEmFzGvcoHKmBEquy9TXkXE2cYj4u5IpwoSG8e8Co")
	markdown := decodeBzip2Fixture(t, "QlpoOTFBWSZTWeRzZoQAAAHfgAAQSGEQADaCFBoiIIZAIAAxQADQMmQU0AAyaDQYNecrZClRKw4Mh5zaJ5PfF3JFOFCQ5HNmhA==")
	html := decodeBzip2Fixture(t, "QlpoOTFBWSZTWTemR+MAAAKfgEAAoAUARgQADGLQACAAMUNNMABEGjTZRibUpDMl3AfxEUpmdV8XckU4UJA3pkfj")
	man := decodeBzip2Fixture(t, "QlpoOTFBWSZTWT/j9nEAAARfgAAQQAEgACZDjAAsI9AAIAAiJoMhk0GgUaMgaNMjSTmlgcgNRVWZkqZsAx4/o653pe+LuSKcKEgf8fs4gA==")
	// El primer flujo se expande a 8 MiB (termina en Z); el segundo añade un byte.
	exact := decodeBzip2Fixture(t, "QlpoOTFBWSZTWWQaRBsAQECDgIAQIAAACAAIIAAwzTQKkyXAIAuIBAHi7kinChIMg0iDYA==")
	extra := decodeBzip2Fixture(t, "QlpoOTFBWSZTWXdLsBQAAAAAgABAIAAhGEaC7kinChIO6XYCgA==")
	handler := Catalog(fstest.MapFS{
		"pkg/README.BZ2":        {Data: text},
		"pkg/guide.md.bz2":      {Data: markdown},
		"pkg/page.html.bz2":     {Data: html},
		"pkg/demo.1.bz2":        {Data: man},
		"pkg/invalid.txt.bz2":   {Data: []byte("sin cabecera bzip2")},
		"pkg/truncated.txt.bz2": {Data: text[:len(text)-4]},
		"pkg/exact.txt.bz2":     {Data: exact},
		"pkg/over.txt.bz2":      {Data: append(bytes.Clone(exact), extra...)},
		"pkg/archive.tar.bz2":   {Data: text},
	})
	for _, tc := range []struct {
		path   string
		status int
		want   string
		raw    bool
	}{
		{"?files", http.StatusOK, `href="./README.BZ2"`, false},
		{"README.BZ2", http.StatusOK, "\n\tLéeme\n  &lt;h1&gt;Texto literal&lt;/h1&gt;\n</pre>", false},
		{"guide.md.bz2", http.StatusOK, `<a href="README.BZ2">Texto</a>`, false},
		{"page.html.bz2", http.StatusOK, `src="?decompressed=1&amp;docv-position=0"`, false},
		{"page.html.bz2?decompressed=1", http.StatusOK, "<h1>HTML comprimido</h1>", false},
		{"demo.1.bz2", http.StatusOK, "<h1>DEMO(1)</h1>", false},
		{"invalid.txt.bz2", http.StatusUnprocessableEntity, "No se pudo descomprimir el archivo bzip2", false},
		{"truncated.txt.bz2", http.StatusUnprocessableEntity, "No se pudo descomprimir el archivo bzip2", false},
		{"exact.txt.bz2", http.StatusOK, "Z</pre>", false},
		{"over.txt.bz2", http.StatusRequestEntityTooLarge, "supera los 8 MiB", false},
		{"README.BZ2?raw=1", http.StatusOK, "", true},
		{"archive.tar.bz2", http.StatusOK, "", true},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/docs/pkg/"+tc.path, nil)
			req.Header.Set("Accept", "text/html")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
				t.Fatalf("GET %s: esperado %d con %q, recibido %d", req.URL, tc.status, tc.want, w.Code)
			}
			if tc.raw && !bytes.Equal(w.Body.Bytes(), text) {
				t.Errorf("GET %s: el archivo original cambió", req.URL)
			}
		})
	}
}

func decodeBzip2Fixture(t *testing.T, encoded string) []byte {
	t.Helper()
	source, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return source
}

func TestXZReader(t *testing.T) {
	text := xzData(t, "\n\tLéeme\n  <h1>Texto literal</h1>\n")
	exact := xzData(t, strings.Repeat("a", (8<<20)-1)+"Z")
	// Generado con xz --lzma2=dict=128MiB.
	largeDict, err := base64.StdEncoding.DecodeString("/Td6WFoAAATm1rRGBMAXEyEBHgAAAAAAAAAAAKApOc0BABJkaWNjaW9uYXJpbyBncmFuZGUKAABxK6AfK1XmSwABMxPFkVNQH7bzfQEAAAAABFla")
	if err != nil {
		t.Fatal(err)
	}
	handler := Reader(fstest.MapFS{
		"README.XZ":         {Data: text},
		"guide.md.xz":       {Data: xzData(t, "# Guía\n\n[Texto](README.XZ)")},
		"page.html.xz":      {Data: xzData(t, "<h1>HTML comprimido</h1>")},
		"demo.1.xz":         {Data: xzData(t, ".TH DEMO 1\n.SH NAME\nManual comprimido\n")},
		"invalid.txt.xz":    {Data: []byte("sin cabecera XZ")},
		"truncated.txt.xz":  {Data: text[:len(text)-4]},
		"dictionary.txt.xz": {Data: largeDict},
		"exact.txt.xz":      {Data: exact},
		"over.txt.xz":       {Data: append(bytes.Clone(exact), xzData(t, "x")...)},
		"archive.tar.xz":    {Data: text},
	}, "pkg")

	for _, tc := range []struct {
		path   string
		status int
		want   string
		raw    bool
	}{
		{"?files", http.StatusOK, `href="./README.XZ"`, false},
		{"README.XZ", http.StatusOK, "\n\tLéeme\n  &lt;h1&gt;Texto literal&lt;/h1&gt;\n</pre>", false},
		{"guide.md.xz", http.StatusOK, `<a href="README.XZ">Texto</a>`, false},
		{"page.html.xz", http.StatusOK, `src="?decompressed=1&amp;docv-position=0"`, false},
		{"page.html.xz?decompressed=1", http.StatusOK, "<h1>HTML comprimido</h1>", false},
		{"demo.1.xz", http.StatusOK, "<h1>DEMO(1)</h1>", false},
		{"invalid.txt.xz", http.StatusUnprocessableEntity, "No se pudo descomprimir el archivo XZ", false},
		{"truncated.txt.xz", http.StatusUnprocessableEntity, "No se pudo descomprimir el archivo XZ", false},
		{"dictionary.txt.xz", http.StatusUnprocessableEntity, "No se pudo descomprimir el archivo XZ", false},
		{"exact.txt.xz", http.StatusOK, "Z</pre>", false},
		{"over.txt.xz", http.StatusRequestEntityTooLarge, "supera los 8 MiB", false},
		{"README.XZ?raw=1", http.StatusOK, "", true},
		{"archive.tar.xz", http.StatusOK, "", true},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/"+tc.path, nil)
			req.Header.Set("Accept", "text/html")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
				t.Fatalf("GET %s: esperado %d con %q, recibido %d", req.URL, tc.status, tc.want, w.Code)
			}
			if tc.raw && !bytes.Equal(w.Body.Bytes(), text) {
				t.Errorf("GET %s: el archivo original cambió", req.URL)
			}
		})
	}
}

func xzData(t *testing.T, source string) []byte {
	t.Helper()
	var compressed bytes.Buffer
	writer, err := (xz.WriterConfig{DictCap: 4096}).NewWriter(&compressed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(writer, source); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	return compressed.Bytes()
}

func TestHTMLReadingPosition(t *testing.T) {
	const html = "<!doctype html><html><body><h1>Página</h1></body></html>"
	handler := Reader(fstest.MapFS{
		"index.html":   {Data: []byte(html)},
		"page.html.gz": {Data: gzipData(t, html)},
	}, "pkg")
	for _, tc := range []struct {
		path     string
		position bool
	}{
		{"/?raw=1", false},
		{"/index.html?docv-position=950", true},
		{"/page.html.gz?decompressed=1", false},
		{"/page.html.gz?decompressed=1&docv-position=950", true},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		req.Header.Set("Sec-Fetch-Dest", "iframe")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		body := w.Body.String()
		if w.Code != http.StatusOK || w.Header().Get("Content-Security-Policy") != documentSandbox {
			t.Fatalf("GET %s: recibido estado %d, documento sin aislamiento", tc.path, w.Code)
		}
		if tc.position {
			if !strings.HasPrefix(body, html) || !strings.Contains(body, "docv:position") {
				t.Errorf("GET %s: falta el documento o su script de posición", tc.path)
			}
		} else if body != html {
			t.Errorf("GET %s: cambió el contenido original", tc.path)
		}
	}
}

func gzipData(t *testing.T, source string) []byte {
	t.Helper()
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := io.WriteString(writer, source); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return compressed.Bytes()
}

func TestInfoReader(t *testing.T) {
	const manual = "Preámbulo\n" +
		"\x1f\nFile: demo.info,\tNode: Opciones, avanzadas,\tPrevious: Top,\tUp: Top,\tNext: Ausente\n\n  Texto <literal>\n" +
		"\x1f\f\r\nFile: demo.info,  Node: Top,  Next: Opciones, avanzadas,  Up: (dir)\r\n\r\nInicio del manual\r\n" +
		"\x00\x08[index\x00\x08]\n" +
		"\x1f\nTag Table:\nNode: Top\x7f123\n"
	bzip := decodeBzip2Fixture(t, "QlpoOTFBWSZTWbI5rBsAAAT/gAAQAADABRAQASHMAB+n11AgAHQSqMgGEGg0PU2oJRJptIAAaNAlyznjwgEAiFKisqCz18VIoyKokmHE3LweHAwTe0yK5EjtYFxQYdZvGvQbQiRQ2ME5X5TUX8XckU4UJCyOawbA")
	handler := Catalog(fstest.MapFS{
		"pkg/demo.info":       {Data: []byte(manual)},
		"pkg/demo.info.gz":    {Data: gzipData(t, manual)},
		"pkg/demo.info.bz2":   {Data: bzip},
		"pkg/demo.INFO.XZ":    {Data: xzData(t, manual)},
		"pkg/standalone.info": {Data: []byte("\x1f\nFile: standalone.info, Node: Capítulo\n\nSin nodo Top\n")},
		"pkg/split.info":      {Data: []byte("\x1f\nIndirect:\nsplit.info-1: 100\n")},
		"pkg/invalid.info":    {Data: []byte("sin nodos")},
	})

	for _, tc := range []struct {
		path   string
		status int
		want   []string
		absent []string
	}{
		{"?files", 200, []string{`href="./demo.info"`}, nil},
		{"demo.info", 200,
			[]string{`data-node="Top"`, "<h1>Top</h1>", "Inicio del manual", `href="?node=Opciones%2C&#43;avanzadas">Siguiente: Opciones, avanzadas`},
			[]string{"Superior:", "Preámbulo", "Tag Table", "[index", "Texto &lt;literal&gt;"}},
		{"demo.info?node=Opciones%2C+avanzadas", 200,
			[]string{`data-node="Opciones, avanzadas"`, `<h1>Opciones, avanzadas</h1>`, `  Texto &lt;literal&gt;`, `href="?node=Top">Anterior: Top`, `href="?node=Top">Superior: Top`},
			[]string{"Siguiente:", "Ausente", "Inicio del manual"}},
		{"demo.info?node=Ausente", 404, []string{"Nodo Info no disponible"}, nil},
		{"demo.info.gz", 200, []string{`<h1>Top</h1>`, "Inicio del manual"}, nil},
		{"demo.info.bz2?node=Segundo", 200, []string{`<h1>Segundo</h1>`, "Otro nodo", `href="?node=Top">Anterior: Top`}, nil},
		{"demo.INFO.XZ?node=Opciones%2C+avanzadas", 200, []string{`<h1>Opciones, avanzadas</h1>`, "Texto &lt;literal&gt;"}, nil},
		{"standalone.info", 200, []string{`<h1>Capítulo</h1>`, "Sin nodo Top"}, []string{"Nodos de GNU Info"}},
		{"split.info", 422, []string{"Los manuales Info divididos"}, nil},
		{"invalid.info", 422, []string{"No se pudo interpretar el manual Info"}, nil},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/docs/pkg/"+tc.path, nil)
			req.Header.Set("Accept", "text/html")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			body := w.Body.String()
			if w.Code != tc.status {
				t.Fatalf("esperado %d, recibido %d: %s", tc.status, w.Code, body)
			}
			for _, want := range tc.want {
				if !strings.Contains(body, want) {
					t.Errorf("falta %q en %s", want, body)
				}
			}
			for _, absent := range tc.absent {
				if strings.Contains(body, absent) {
					t.Errorf("apareció %q en %s", absent, body)
				}
			}
		})
	}
}

func TestManReader(t *testing.T) {
	const traditional = `.\" cabecera
.TH DOCVDEMO 1
.SH NAME
docvdemo \- consultar ejemplos
.SH OPTIONS
.TP
.B \-\-local
Lee archivos locales.
.SS "Una opción adicional"
.IP "\(bu" 4
Texto de la lista.
.SH EXAMPLES
.EX
docvdemo --local
  salida <literal>
.EE
.so contenido-ajeno.1
.de OMIT
.SH "Encabezado de una definición"
..
`
	const bsd = `.Dd January 1, 2027
.Dt DOCVDEMO 3p
.Os
.Sh NAME
.Nm docvdemo
.Nd consultar ejemplos
.Sh OPTIONS
.Bl -tag -width Ds
.It Fl o Ar archivo
Elige una ruta.
.El
.Sh EXAMPLES
.Bd -literal
docvdemo -o notas
.Ed
`
	docs := fstest.MapFS{
		"pkg/docvdemo.1":     {Data: []byte(traditional)},
		"pkg/docvdemo.3p.gz": {Data: gzipData(t, bsd)},
		"pkg/corrupt.8":      {Data: []byte(".TH INVALID 8\n\x00")},
		"pkg/alias.1":        {Data: []byte(".so docvdemo.1\n")},
		"pkg/large.123":      {Data: []byte("otro formato")},
		"pkg/content-only.5": {Data: []byte("sin cabecera\n")},
		"pkg/header-only.5":  {Data: []byte(".TH INVALID 5\n")},
	}
	handler := Catalog(docs)
	for _, tc := range []struct {
		path   string
		status int
		want   []string
	}{
		{"?files", 200, []string{`href="./docvdemo.1"`, `href="./docvdemo.3p.gz"`}},
		{"docvdemo.1", 200, []string{
			"<h1>DOCVDEMO(1)</h1>", ">OPTIONS</h2>", ">Una opción adicional</h3>",
			`id="man-2"><span id="man-section-1-options" data-section-anchor>`,
			"<strong>--local</strong>", "Lee archivos locales.", "<strong>•</strong>",
			"<pre class=\"plain-text\"><code>docvdemo --local\n  salida &lt;literal&gt;</code></pre>",
		}},
		{"docvdemo.3p.gz", 200, []string{
			"<h1>DOCVDEMO(3p)</h1>", ">OPTIONS</h2>", "<strong>-o archivo</strong>",
			"docvdemo — consultar ejemplos", "<pre class=\"plain-text\"><code>docvdemo -o notas</code></pre>",
		}},
		{"corrupt.8", 422, []string{"No se pudo interpretar la página man"}},
		{"alias.1", 422, []string{"No se pudo interpretar la página man"}},
		{"content-only.5", 422, []string{"No se pudo interpretar la página man"}},
		{"header-only.5", 422, []string{"No se pudo interpretar la página man"}},
		{"large.123", 200, []string{"otro formato"}},
		{"docvdemo.1?raw=1", 200, []string{traditional}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/docs/pkg/"+tc.path, nil)
			req.Header.Set("Accept", "text/html")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			body := w.Body.String()
			if w.Code != tc.status {
				t.Fatalf("esperado %d, recibido %d: %s", tc.status, w.Code, body)
			}
			for _, want := range tc.want {
				if !strings.Contains(body, want) {
					t.Errorf("falta %q en %s", want, body)
				}
			}
			if tc.path == "docvdemo.1" && strings.Contains(body, "contenido-ajeno.1") {
				t.Error("se mostró una solicitud de inclusión")
			}
			if tc.path == "docvdemo.1" && strings.Contains(body, "Encabezado de una definición") {
				t.Error("se mostró el cuerpo de una definición")
			}
		})
	}
}
