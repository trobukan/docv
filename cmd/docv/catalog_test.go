package main

import (
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCatalog(t *testing.T) {
	handler := catalog(fstest.MapFS{
		"pkg #1/guide.html":      {Data: []byte("manual")},
		"pkg #1/site.css":        {Data: []byte("body {}")},
		"nested/docs/index.html": {Data: []byte("índice")},
		"empty":                  {Mode: fs.ModeDir},
	})
	for _, tc := range []struct{ url, want string }{
		{"/", `href="/docs/pkg%20%231/guide.html"`},
		{"/", `href="/docs/nested/docs/"`},
		{"/", `href="/docs/empty/"`},
		{"/docs/pkg%20%231/guide.html", "manual"},
		{"/docs/pkg%20%231/site.css", "body {}"},
		{"/docs/nested/docs/", "índice"},
		{"/assets/catalog.css", "@font-face"},
		{"/assets/catalog.js", "localStorage"},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.url, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("GET %s: estado %d, esperado 200 con %q", tc.url, w.Code, tc.want)
		}
	}
}

func TestCatalogSymlinks(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "lua5.3"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"lua": "lua5.3", "outside": ".."} {
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	list, err := documents(root.FS())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Name != "lua" || list[1].Name != "lua5.3" {
		t.Errorf("catálogo inesperado: %v", list)
	}
}
