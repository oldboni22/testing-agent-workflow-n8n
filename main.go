package main

import (
	"fmt"
	"log"
	"net/http"
)

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, "hello world")
	})
	return mux
}

func main() {
	log.Println("Listening on :8080")
	if err := http.ListenAndServe(":8080", newMux()); err != nil {
		log.Fatal(err)
	}
}
