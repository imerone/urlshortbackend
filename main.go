package main

import (
	"log"
	"net/http"

	"github.com/imerone/urlshortbackend/handlers"
	"github.com/imerone/urlshortbackend/storage"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	store := storage.NewStore()
	h := handlers.NewHandler(store)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/shorten", h.Shorten)
	mux.HandleFunc("/api/urls/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			h.DeleteURL(w, r)
		} else {
			h.GetURL(w, r)
		}
	})
	mux.HandleFunc("/api/urls", h.ListURLs)
	mux.HandleFunc("/", h.Redirect)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", corsMiddleware(mux)))
}
