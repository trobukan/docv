package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/trobukan/docv/internal/docs"
	"github.com/trobukan/docv/internal/web"
)

const docRoot = "/usr/share/doc"

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "Mostrar la versión y salir")
	port := flag.String("port", "8080", "Puerto del servidor HTTP")
	noBrowser := flag.Bool("no-browser", false, "No abrir el navegador automáticamente")
	flag.Parse()

	if *showVersion {
		fmt.Println("docv", version)
		return
	}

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
		handler = web.Catalog(root.FS())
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
		startPath, err = docs.StartPath(pkg.FS())
		if err != nil {
			log.Fatal(err)
		}
		handler = web.Reader(pkg.FS(), filepath.Clean(name))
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
