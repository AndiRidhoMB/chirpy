package main

import (
	"fmt"
	"encoding/json"
	"net/http"
	"sync/atomic"
    "strings"

    "github.com/AndiRidhoMB/chirpy/internal/database"
)


func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}


type apiConfig struct {
	fileserverHits atomic.Int32
    db *database.Queries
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

    cleaned := cleanProfanity(req.Body)
    writeJSON(w, http.StatusOK, map[string]any{"cleaned_body": cleaned})
}


func writeJSON(w http.ResponseWriter, status int, v any) {
    dat, _ := json.Marshal(v)
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    w.Write(dat)
}


func cleanProfanity(s string) string {
    bad := map[string]struct{}{"kerfuffle": {}, "sharbert": {}, "fornax": {}}
    parts := strings.Split(s, " ")
    for i, p := range parts {
        if _, ok := bad[strings.ToLower(p)]; ok {
            parts[i] = "****"
        }
    }
    return strings.Join(parts, " ")
}