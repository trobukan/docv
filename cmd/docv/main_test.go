package main

import (
	"testing"
	"testing/fstest"
)

func TestDocumentPath(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files []string
		want  string
	}{
		{"root", []string{"index.html", "html/index.html"}, "/"},
		{"html", []string{"html/index.html", "docs/index.html"}, "/html/"},
		{"docs", []string{"docs/index.html", "readme.html"}, "/docs/"},
		{"readme", []string{"ReadMe.HTML", "other.html"}, "/ReadMe.HTML"},
		{"unique", []string{"flatpak-docs.html", "docbook.css", "README.md"}, "/flatpak-docs.html"},
		{"markdown", []string{"a.html", "b.html", "README.md", "README.txt"}, "/README.md"},
		{"text", []string{"README.txt", "README"}, "/README.txt"},
		{"plain", []string{"README", "NEWS"}, "/README"},
		{"ambiguous", []string{"a.html", "b.html"}, "/"},
		{"directory", []string{"README.md/file"}, "/"},
		{"empty", nil, "/"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			docs := fstest.MapFS{}
			for _, name := range tc.files {
				docs[name] = &fstest.MapFile{}
			}
			got, err := documentPath(docs)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("documentPath() = %q, esperado %q", got, tc.want)
			}
		})
	}
}
