// Command api is the HTTP API of the shop.
package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()

	// "GET /healthz": only GET requests to exactly this path come here.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	srv := &http.Server{
		Addr:              "localhost:8095", // only this PC; no Windows firewall popup
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second, // a slow client can't hold a connection forever
	}

	log.Println("listening on http://localhost:8095")
	log.Fatal(srv.ListenAndServe())
}
