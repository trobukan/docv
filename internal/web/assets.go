package web

import (
	"embed"
	"html/template"
	"io/fs"
	"net/http"
)

//go:embed templates/*.html static/*
var resources embed.FS

//go:embed frame-position.js
var framePositionScript []byte

var catalogPage = template.Must(template.ParseFS(resources, "templates/catalog.html"))
var readerPage = template.Must(template.ParseFS(resources, "templates/reader.html"))

// Servir solo los recursos públicos, sin exponer las plantillas.
func staticFiles(prefix string) http.Handler {
	assets, err := fs.Sub(resources, "static")
	if err != nil {
		panic(err)
	}
	return http.StripPrefix(prefix, http.FileServerFS(assets))
}
