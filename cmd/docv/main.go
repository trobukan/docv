package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

const docRoot = "/usr/share/doc"

func main() {
	port := flag.String("port", "8080", "Puerto del servidor HTTP")
	noBrowser := flag.Bool("no-browser", false, "No abrir el navegador automáticamente")
	flag.Parse()

	if flag.NArg() != 1 {
		fmt.Println("Uso: docv [opciones] <nombre-del-doc>")
		fmt.Println("Ejemplo: docv -port=9090 flatpak")
		os.Exit(2)
	}

	name := flag.Arg(0)
	if !filepath.IsLocal(name) {
		log.Fatalf("Nombre no válido: %q", name)
	}

	dir := filepath.Join(docRoot, name)
	info, err := os.Stat(dir)
	if err != nil {
		log.Fatalf("No se pudo abrir la documentación: %v", err)
	}
	if !info.IsDir() {
		log.Fatalf("%s no es un directorio", dir)
	}

	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", *port))
	if err != nil {
		log.Fatalf("No se pudo usar el puerto %s: %v", *port, err)
	}

	url := "http://" + ln.Addr().String()
	fmt.Printf("docv sirviendo %s\nAccede en %s\n", dir, url)

	if !*noBrowser {
		if err := exec.Command("xdg-open", url).Start(); err != nil {
			log.Printf("No se pudo abrir el navegador: %v", err)
		}
	}

	log.Fatal(http.Serve(ln, http.FileServer(http.Dir(dir))))
}
