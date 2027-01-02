package docs

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// StartPath devuelve la ruta inicial del paquete o "/" para listar sus archivos.
func StartPath(docs fs.FS) (string, error) {
	entries, err := fs.ReadDir(docs, ".")
	if err != nil {
		return "", fmt.Errorf("list documentation files: %w", err)
	}
	files := make(map[string]string)
	var html []string
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name := entry.Name()
		files[strings.ToLower(name)] = name
		if strings.EqualFold(path.Ext(name), ".html") {
			html = append(html, name)
		}
	}
	// FileServer sirve index.html desde la URL del directorio.
	if name := files["index.html"]; name == "index.html" {
		return "/", nil
	} else if name != "" {
		return "/" + name, nil
	}
	for _, prefix := range []string{"html/", "docs/"} {
		info, err := fs.Stat(docs, prefix+"index.html")
		if err == nil && info.Mode().IsRegular() {
			return "/" + prefix, nil
		}
	}
	if name := files["readme.html"]; name != "" {
		return "/" + name, nil
	}
	if len(html) == 1 {
		return "/" + html[0], nil
	}
	for _, key := range []string{"readme.md", "readme.txt", "readme"} {
		if name := files[key]; name != "" {
			return "/" + name, nil
		}
	}
	return "/", nil
}
