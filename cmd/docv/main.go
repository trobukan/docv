package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

const docRoot = "/usr/share/doc"

func documentPath(docs fs.FS) (string, error) {
	entries, err := fs.ReadDir(docs, ".")
	if err != nil {
		return "", fmt.Errorf("listar documentación: %w", err)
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

func main() {
	port := flag.String("port", "8080", "Puerto del servidor HTTP")
	noBrowser := flag.Bool("no-browser", false, "No abrir el navegador automáticamente")
	flag.Parse()

	if flag.NArg() > 1 {
		fmt.Println("Uso: docv [opciones] [nombre-del-doc]")
		fmt.Println("Ejemplo: docv -port=9090 flatpak")
		os.Exit(2)
	}

	root, err := os.OpenRoot(docRoot)
	if err != nil {
		log.Fatalf("No se pudo abrir la documentación: %v", err)
	}
	defer root.Close()

	dir, startPath := docRoot, "/"
	var handler http.Handler
	if flag.NArg() == 0 {
		handler = catalog(root.FS())
	} else {
		name := flag.Arg(0)
		if !filepath.IsLocal(name) {
			log.Fatalf("Nombre no válido: %q", name)
		}
		pkg, err := root.OpenRoot(name)
		if err != nil {
			log.Fatalf("No se pudo abrir la documentación: %v", err)
		}
		defer pkg.Close()
		dir = filepath.Join(docRoot, name)
		startPath, err = documentPath(pkg.FS())
		if err != nil {
			log.Fatal(err)
		}
		handler = reader(pkg.FS(), filepath.Clean(name))
	}

	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", *port))
	if err != nil {
		log.Fatalf("No se pudo usar el puerto %s: %v", *port, err)
	}

	startURL := url.URL{Scheme: "http", Host: ln.Addr().String(), Path: startPath}
	fmt.Printf("docv sirviendo %s\nAccede en %s\n", dir, startURL.String())

	if !*noBrowser {
		if err := exec.Command("xdg-open", startURL.String()).Start(); err != nil {
			log.Printf("No se pudo abrir el navegador: %v", err)
		}
	}

	log.Fatal(http.Serve(ln, handler))
}
