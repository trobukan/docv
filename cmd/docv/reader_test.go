package main

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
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
		{catalog(docs), "/docs/pkg%20%231/", true},
		{reader(pkg, "pkg #1"), "/", false},
	} {
		for _, check := range []struct{ path, want string }{
			{"", `<iframe sandbox="allow-scripts allow-popups"`},
			{"?files", `href="./index.html"`},
			{"sub/guide.md", `href="` + tc.root + `?files"`},
			{"sub/guide.md", `pkg #1</a> / sub/guide.md`},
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

func TestMarkdownReader(t *testing.T) {
	docs := fstest.MapFS{
		"pkg/README.MD": {Data: []byte("# Guide\n\n[Next](next.md)\n\n![Logo](logo.png)\n\n|a|b|\n|---|---|\n|1|2|\n\n```go\nx := 1\n```\n\n<script>alert(1)</script>\n\n[unsafe](javascript:alert(1))")},
	}
	for _, tc := range []struct {
		handler        http.Handler
		prefix, assets string
	}{
		{catalog(docs), "/docs", "/assets"},
		{reader(docs, "local"), "", "/-docv"},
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
