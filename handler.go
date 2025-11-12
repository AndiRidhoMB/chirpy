package main

import (
	"fmt"
	"encoding/json"
	"net/http"
	"sync/atomic"
    "strings"
    "time"
    "sort"

    "github.com/AndiRidhoMB/chirpy/internal/database"
    "github.com/AndiRidhoMB/chirpy/internal/auth"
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
    jwtSecret       string
    polkaKey        string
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


type UserResponse struct {
    ID              uuid.UUID   `json:"id"`
    CreatedAt       time.Time   `json:"created_at"`
    UpdatedAt       time.Time   `json:"updated_at"`
    Email           string      `json:"email"`
    Token           string      `json:"token"`
    RefreshToken    string      `json:"refresh_token"`
    IsChirpyRed     bool        `json:"is_chirpy_red"`
}


func (cfg *apiConfig) handlerUsersCreate(w http.ResponseWriter, r *http.Request) {
    type parameters struct {
        Password    string      `json:"password"`   
        Email       string      `json:"email"`
    }
    
    decoder := json.NewDecoder(r.Body)
    defer r.Body.Close()

    param := parameters{}
    err := decoder.Decode(&param)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
        return
    }

    if param.Email == "" || param.Password == "" {
    writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
    return
    }

    hashedPassword, err := auth.HashPassword(param.Password)
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not hash password"})
        return
    }

    dbUser, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
        Email:              param.Email,
        HashedPassword:     hashedPassword,
    })
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "Could not create user"})
        return
    }

    resp := UserResponse{
        ID:             dbUser.ID,
        CreatedAt:      dbUser.CreatedAt,
        UpdatedAt:      dbUser.UpdatedAt,
        Email:          dbUser.Email,
        IsChirpyRed:    dbUser.IsChirpyRed,
    }
    writeJSON(w, http.StatusCreated, resp)
}


type ChirpResponse struct {
    ID          uuid.UUID   `json:"id"`
    CreatedAt   time.Time   `json:"created_at"`
    UpdatedAt   time.Time   `json:"updated_at"`
    Body        string      `json:"body"`
    UserID      uuid.UUID   `json:"user_id"`
}


func (cfg *apiConfig) handlerChirps(w http.ResponseWriter, r *http.Request) {
    type parameters struct {
        Body    string      `json:"body"`
    }

    decoder := json.NewDecoder(r.Body)
    defer r.Body.Close()

    var param parameters
    err := decoder.Decode(&param)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
        return
    }

    if len(param.Body) > 140 {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Chirp is too long"})
        return
    }

    // checking if the user have a valid JWT for authentication
    token, err := auth.GetBearerToken(r.Header)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "token required"})
        return
    }
    userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "a valid JWT required"})
        return
    }

    // creating chirp
    cleaned := cleanProfanity(param.Body)
    
    dbChirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
        Body:   cleaned,
        UserID: userID,
    })
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "Could not create chirp"})
        return
    }

    resp := ChirpResponse{
        ID: dbChirp.ID,
        CreatedAt: dbChirp.CreatedAt,
        UpdatedAt: dbChirp.UpdatedAt,
        Body: dbChirp.Body,
        UserID: dbChirp.UserID,
    }
    writeJSON(w, http.StatusCreated, resp)
}


func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
    // check for the optional parameter sort
    sortBy := r.URL.Query().Get("sort")
    
    // check for the optional parameter author_id
    authorID := r.URL.Query().Get("author_id")

    // if the authorID is not empty, return only the chirps posted by this author
    if authorID != "" {
        parsed, err := uuid.Parse(authorID)
        if err != nil {
            writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request"})
            return
        }

        rows, err := cfg.db.GetChirpsByAuthorID(r.Context(), parsed)
        if err != nil {
            writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to get chirps"})
            return
        }

        resp := make([]ChirpResponse, 0, len(rows))
        for _, c := range rows {
            resp = append(resp, ChirpResponse{
                ID:        c.ID,
                CreatedAt: c.CreatedAt,
                UpdatedAt: c.UpdatedAt,
                Body:      c.Body,
                UserID:    c.UserID,
            })
        }

        if sortBy == "desc" {
            sort.Slice(resp, func(i, j int) bool { return resp[i].CreatedAt.After(resp[j].CreatedAt) })
        }

        writeJSON(w, http.StatusOK, resp)
        return 
    }

    // if authorID not provided, return all chirps 
    rows, err := cfg.db.GetChirps(r.Context())
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to get chirps"})
        return
    }

    resp := make([]ChirpResponse, 0, len(rows))
    for _, c := range rows {
        resp = append(resp, ChirpResponse{
            ID:        c.ID,
            CreatedAt: c.CreatedAt,
            UpdatedAt: c.UpdatedAt,
            Body:      c.Body,
            UserID:    c.UserID,
        })
    }

    if sortBy == "desc" {
        sort.Slice(resp, func(i, j int) bool { return resp[i].CreatedAt.After(resp[j].CreatedAt) })
    }

    writeJSON(w, http.StatusOK, resp)
}


func (cfg *apiConfig) handlerGetChirpByID(w http.ResponseWriter, r *http.Request) {
    chirpIDString := r.PathValue("chirpID")
    parsed, err := uuid.Parse(chirpIDString)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request"})
        return
    }

    chirp, err := cfg.db.GetChirpByID(r.Context(), parsed)
    if err != nil {
        writeJSON(w, http.StatusNotFound, map[string]any{"error": "the chirp does not exist"})
        return
    }

    writeJSON(w, http.StatusOK, ChirpResponse{
        ID:        chirp.ID,
        CreatedAt: chirp.CreatedAt,
        UpdatedAt: chirp.UpdatedAt,
        Body:      chirp.Body,
        UserID:    chirp.UserID,
    })
}


func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
    type parameters struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }

    decoder := json.NewDecoder(r.Body)
    defer r.Body.Close()

    var param parameters
    err := decoder.Decode(&param)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
        return
    }

    dbUser, err := cfg.db.GetUserByEmail(r.Context(), param.Email)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Incorrect email or password"})
        return
    }

    passwordCheck, err := auth.CheckPasswordHash(param.Password, dbUser.HashedPassword)
    if err != nil || !passwordCheck {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Incorrect email or password"})
        return
    }

    // Create access token (JWT)
    accessToken, err := auth.MakeJWT(dbUser.ID, cfg.jwtSecret, time.Hour) // expires in 1 hour
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not create access token"})
        return
    }

    // Create refresh token
    refreshToken, err := auth.MakeRefreshToken()
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not create refresh token"})
        return
    }

    // Store the refresh token in db
    expiresAt := time.Now().Add(60 * 24 * time.Hour) // 60 days
    _, err = cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
        Token:     refreshToken,
        ExpiresAt: expiresAt,
        UserID:    dbUser.ID,
    })
    if err != nil {
        writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not save refresh token"})
        return
    }

    // Response
    resp := UserResponse{
        ID:             dbUser.ID,
        CreatedAt:      dbUser.CreatedAt,
        UpdatedAt:      dbUser.UpdatedAt,
        Email:          dbUser.Email,
        Token:          accessToken,
        RefreshToken:   refreshToken,
        IsChirpyRed:    dbUser.IsChirpyRed,
    }

    writeJSON(w, http.StatusOK, resp)
}


func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
    token, err := auth.GetBearerToken(r.Header)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "refresh token required"})
        return
    }

    userID, err := cfg.db.GetUserFromRefreshToken(r.Context(), token)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid refresh token"})
        return
    }

    newAccessToken, err := auth.MakeJWT(userID, cfg.jwtSecret, time.Hour)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "could not create new access token"})
        return
    }

    writeJSON(w, http.StatusOK, map[string]any{"token": newAccessToken})
}


func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
    token, err := auth.GetBearerToken(r.Header)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "refresh token required"})
        return
    }



    err = cfg.db.RevokeRefreshToken(r.Context(), token)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "could not revoke refresh token"})
        return
    }

    w.WriteHeader(http.StatusNoContent)
}


func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
    token, err := auth.GetBearerToken(r.Header)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "access token required"})
        return
    }

    userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "a valid JWT required"})
        return
    }

    type parameters struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }

    decoder := json.NewDecoder(r.Body)
    defer r.Body.Close()

    var param parameters
    err = decoder.Decode(&param)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
        return
    }

    if param.Email == "" || param.Password == "" {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "email or password required"})
        return
    }

    hashedPW, err := auth.HashPassword(param.Password)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "could not hash password"})
        return
    }

    updatedUser, err := cfg.db.UpdateUser(r.Context(), database.UpdateUserParams{
        Email:          param.Email,
        HashedPassword: hashedPW,
        ID:             userID,
    })
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "could not update user"})
        return  
    }

    resp := UserResponse{
        ID:             updatedUser.ID,
        CreatedAt:      updatedUser.CreatedAt,
        UpdatedAt:      updatedUser.UpdatedAt,
        Email:          updatedUser.Email,
        Token:          token,
        IsChirpyRed:    updatedUser.IsChirpyRed,
    }  
    writeJSON(w, http.StatusOK, resp)
}


func (cfg *apiConfig) handlerDeleteChirpByID(w http.ResponseWriter, r *http.Request) {
    //checking if the token is exist and valid, and getting the user id
    token, err := auth.GetBearerToken(r.Header)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "access token required"})
        return
    }

    userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid or expired token"})
        return
    }

    // getting the chirpID from request
    chirpIDString := r.PathValue("chirpID")
    parsed, err := uuid.Parse(chirpIDString)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid chirp ID"})
        return
    }

    chirp, err := cfg.db.GetChirpByID(r.Context(), parsed)
    if err != nil {
        writeJSON(w, http.StatusNotFound, map[string]any{"error": "chirp not found"})
        return
    }

    // matching the userID from request with the chirp author's user id
    if userID != chirp.UserID {
        writeJSON(w, http.StatusForbidden, map[string]any{"error": "only the author can delete the chirp"})
        return
    }

    err = cfg.db.DeleteChirpByID(r.Context(), parsed)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "failed to delete chirp"})
        return
    }

    w.WriteHeader(http.StatusNoContent)
}


func (cfg *apiConfig) handlerWebhooks(w http.ResponseWriter, r *http.Request) {
    apiKey, err := auth.GetAPIKey(r.Header)
    if err != nil {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "API key not found"})
        return
    }
    if apiKey != cfg.polkaKey {
        writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "request denied"})
        return
    }

    type parameters struct {
        Event   string              `json:"event"`
        Data struct {
            UserID string `json:"user_id"`
        } `json:"data"`
    }

    decoder := json.NewDecoder(r.Body)
    defer r.Body.Close()

    var param parameters
    err = decoder.Decode(&param)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
        return
    }
    
    userIDString := param.Data.UserID
    userID, err := uuid.Parse(userIDString)
    if err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid user ID"})
        return
    }

    if param.Event != "user.upgraded" {
        w.WriteHeader(http.StatusNoContent)
        return
    }

    err = cfg.db.UpgradeUserByID(r.Context(), userID)
    if err != nil {
        w.WriteHeader(http.StatusNotFound)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}