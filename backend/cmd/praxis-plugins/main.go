package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"verdent.ai/praxis-plugins/internal/governance"
	"verdent.ai/praxis-plugins/internal/observability"
)

func main() {
	addr := os.Getenv("PRAXIS_PLUGINS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:31950"
	}
	store, err := governance.NewStore(os.Getenv("DATABASE_DSN"), os.Getenv("PRAXIS_PLUGINS_BLOB_DIR"))
	if err != nil {
		log.Fatalf("init praxis-plugins store: %v", err)
	}
	defer func() { _ = store.Close() }()
	log.Printf("praxis-plugins listening on http://%s", addr)
	handler, err := governance.OpenHandler(context.Background(), store)
	if err != nil {
		log.Fatal(err)
	}
	if err := http.ListenAndServe(addr, observability.WrapHTTP("praxis-plugins", handler)); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
