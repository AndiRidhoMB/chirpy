package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir(".")) // "." means current directory here
	mux.Handle("/app/", http.StripPrefix("/app",fs))
	mux.HandleFunc("/healthz", handler)

	server := http.Server{
		Addr: 		":8080",
		Handler:	mux,
	}

	log.Println("listening on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Println("server stopped:", err)
	}

}


func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}