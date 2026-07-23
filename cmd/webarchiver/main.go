package main

import (
	"flag"
	"log"
	"net/http"

	"path/filepath"

	"webarchiver/pkg/ca"
	"webarchiver/pkg/proxy"
	"webarchiver/pkg/storage"
	"webarchiver/pkg/ui"
)

func main() {
	uiPort := flag.String("ui-port", "8080", "Port for the Web UI")
	proxyPort := flag.String("proxy-port", "8081", "Port for the HTTP/HTTPS Proxy")
	flag.Parse()

	uiAddr := "127.0.0.1:" + *uiPort
	proxyAddr := "127.0.0.1:" + *proxyPort

	log.Println("Starting WebArchiver...")

	// 1. Setup CA
	log.Println("Initializing Certificate Authority (CA)...")
	caCert, err := ca.SetupCA()
	if err != nil {
		log.Fatalf("Failed to setup CA: %v", err)
	}

	// 2. Setup Storage
	storageDir := "storage"
	dbPath := filepath.Join(storageDir, "webarchiver.db")
	blobDir := filepath.Join(storageDir, "blobs")

	log.Println("Initializing Storage engine...")
	store, err := storage.NewStorage(dbPath, blobDir)
	if err != nil {
		log.Fatalf("Failed to setup storage: %v", err)
	}

	// 3. Setup Proxy Engine
	log.Println("Initializing Proxy engine...")
	engine := proxy.NewEngine(caCert, store)

	go func() {
		log.Printf("Proxy Server listening on http://%s", proxyAddr)
		if err := http.ListenAndServe(proxyAddr, engine.Proxy); err != nil {
			log.Fatalf("Proxy server failed: %v", err)
		}
	}()

	// 4. Setup UI Server
	log.Println("Initializing UI Server...")
	uiServer := ui.NewServer(uiAddr, proxyAddr, engine, store)
	if err := uiServer.Start(); err != nil {
		log.Fatalf("UI server failed: %v", err)
	}
}
