package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/golangkorea/golang-spec/internal/specweb"
)

func main() {
	rootDir := flag.String("root", ".", "Repository root containing ko/ and en/ directories")
	outDir := flag.String("out", "dist", "Static output directory")
	baseURL := flag.String("base-url", "https://golangkorea.github.io/golang-spec/", "Canonical base URL for sitemap and meta tags")
	serveAddr := flag.String("serve", "", "Optional HTTP listen address (e.g. :8080) to preview built site")
	flag.Parse()

	if err := specweb.Build(*rootDir, *outDir, *baseURL); err != nil {
		log.Fatalf("build failed: %v", err)
	}
	fmt.Printf("Built Go Language Specification static viewer into %s\n", *outDir)

	if *serveAddr != "" {
		absOut, err := filepath.Abs(*outDir)
		if err != nil {
			log.Fatalf("resolve output path: %v", err)
		}
		mux := http.NewServeMux()
		mux.Handle("/", http.FileServer(http.Dir(absOut)))
		fmt.Printf("Serving %s on http://localhost%s\n", absOut, *serveAddr)
		if err := http.ListenAndServe(*serveAddr, mux); err != nil {
			fmt.Fprintf(os.Stderr, "server stopped: %v\n", err)
			os.Exit(1)
		}
	}
}
