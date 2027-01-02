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

const usage = "Usage: docv [options] [package]\nExample: docv -port=9090 flatpak"

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "Print the version and exit")
	port := flag.String("port", "8080", "HTTP server port (use 0 for a free port)")
	noBrowser := flag.Bool("no-browser", false, "Print the URL without opening a browser")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), usage)
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("docv", version)
		return
	}

	if flag.NArg() > 1 {
		fmt.Println(usage)
		os.Exit(2)
	}

	root, err := os.OpenRoot(docRoot)
	if err != nil {
		log.Fatalf("Could not open the documentation directory: %v", err)
	}
	defer root.Close()

	dir, startPath := docRoot, "/"
	var handler http.Handler
	if flag.NArg() == 0 {
		handler = web.Catalog(root.FS())
	} else {
		name := flag.Arg(0)
		if !filepath.IsLocal(name) {
			log.Fatalf("Invalid package name: %q", name)
		}
		pkg, err := root.OpenRoot(name)
		if err != nil {
			log.Fatalf("Could not open documentation for %q: %v", name, err)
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
		log.Fatalf("Could not listen on port %s: %v", *port, err)
	}

	startURL := url.URL{Scheme: "http", Host: ln.Addr().String(), Path: startPath}
	fmt.Printf("Serving documentation from %s\nOpen %s\n", dir, startURL.String())

	if !*noBrowser {
		if err := exec.Command("xdg-open", startURL.String()).Start(); err != nil {
			log.Printf("Could not open the browser: %v", err)
		}
	}

	log.Fatal(http.Serve(ln, handler))
}
