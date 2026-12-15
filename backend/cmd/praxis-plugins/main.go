package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"verdent.ai/praxis-plugins/internal/governance"
)

func main() {
	addr := os.Getenv("PRAXIS_PLUGINS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:31950"
	}
	dataFile := os.Getenv("PRAXIS_PLUGINS_DATA")
	if dataFile == "" {
		dataFile = filepath.Join("data", "plugins-governance.sqlite")
	}
	store, err := governance.NewStore(dataFile)
	if err != nil {
		log.Fatalf("init praxis-plugins store: %v", err)
	}
	defer func() { _ = store.Close() }()
	log.Printf("praxis-plugins listening on http://%s (data=%s)", addr, dataFile)
	if err := http.ListenAndServe(addr, governance.NewHandler(store)); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
