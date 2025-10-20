package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"encoding/json"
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


func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}


type apiConfig struct {
	fileserverHits atomic.Int32
}


func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        cfg.fileserverHits.Add(1)
        next.ServeHTTP(w, r)
    })
}


func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
    hits := cfg.fileserverHits.Load()
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    html := fmt.Sprintf(`
<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, hits)
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write([]byte(html))
}


func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
}


func (cfg *apiConfig) handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
    type validateReq struct {
        Body string `json:"body"`
    }
    var req validateReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Something went wrong"})
        return
    }

    if len(req.Body) > 140 {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Chirp is too long"})
        return
    }

    writeJSON(w, http.StatusOK, map[string]any{"valid": true})
}


func writeJSON(w http.ResponseWriter, status int, v any) {
    dat, _ := json.Marshal(v)
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    w.Write(dat)
}