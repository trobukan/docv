package web

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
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
			{"?files", `href="./index.html"`},
			{"sub/guide.md", `href="` + tc.root + `sub/?files">archivos</a>`},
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
		{english + "page%20%231.htm", []string{`src="?raw=1"`, `href="` + english + `?files">archivos</a>`}},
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
