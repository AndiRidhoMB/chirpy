package main

import (
	"fmt"
	"encoding/json"
	"net/http"
	"sync/atomic"
    "strings"
    "time"

    "github.com/AndiRidhoMB/chirpy/internal/database"
    "github.com/google/uuid"
)


func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}


type apiConfig struct {
	fileserverHits  atomic.Int32
    db              *database.Queries
    platform        string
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
    if cfg.platform != "dev" {
        http.Error(w, "forbidden", http.StatusForbidden)
        return
    }

    _, err := cfg.db.Reset(r.Context())
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "reset failed"})
        return
    }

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


type User struct {
    ID        uuid.UUID `json:"id"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    Email     string    `json:"email"`
}


func (cfg *apiConfig) handlerUsersCreate(w http.ResponseWriter, r *http.Request) {
    type parameters struct {
        Email string `json:"email"`
    }

    decoder := json.NewDecoder(r.Body)
    param := parameters{}
    err := decoder.Decode(&param)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
        return
    }
    if param.Email == "" {
    writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
    return
    }

    dbUser, err := cfg.db.CreateUser(r.Context(), param.Email)
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "Could not create user"})
        return
    }

    resp := User{
        ID:        dbUser.ID,
        CreatedAt: dbUser.CreatedAt,
        UpdatedAt: dbUser.UpdatedAt,
        Email:     dbUser.Email,
    }
    writeJSON(w, http.StatusCreated, resp)
}