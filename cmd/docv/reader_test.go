package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMarkdownReader(t *testing.T) {
	docs := fstest.MapFS{
		"pkg/README.MD": {Data: []byte("# Guide\n\n[Next](next.md)\n\n![Logo](logo.png)\n\n|a|b|\n|---|---|\n|1|2|\n\n```go\nx := 1\n```\n\n<script>alert(1)</script>\n\n[unsafe](javascript:alert(1))")},
	}
	for _, tc := range []struct {
		handler        http.Handler
		prefix, assets string
	}{
		{catalog(docs), "/docs", "/assets"},
		{reader(docs, false), "", "/-docv"},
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
