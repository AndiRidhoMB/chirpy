package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	apiCfg := apiConfig{}
	fs := http.FileServer(http.Dir(".")) // "." means current directory here
	wrapped := apiCfg.middlewareMetricsInc(http.StripPrefix("/app", fs))

	mux.Handle("/app/", wrapped)
	mux.HandleFunc("GET /api/healthz", handler)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("POST /api/validate_chirp", apiCfg.handlerValidateChirp)

	server := http.Server{
		Addr: 		":8080",
		Handler:	mux,
	}

	log.Println("listening on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Println("server stopped:", err)
	}

}


