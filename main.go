package main

import (
	"log"
	"net/http"
	"os"
	"database/sql"

	"github.com/AndiRidhoMB/chirpy/internal/database"
	"github.com/joho/godotenv" //we need this to load the .env file
	_ "github.com/lib/pq"
)


func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	dbQueries := database.New(db)
	platform := os.Getenv("PLATFORM")
	jwtSecret := os.Getenv("JWT_SECRET")
	polkaKey := os.Getenv("POLKA_KEY")
	apiCfg := apiConfig{
		db: dbQueries,
		platform: platform,
		jwtSecret: jwtSecret,
		polkaKey: polkaKey,
	}

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir(".")) // "." means current directory here
	wrapped := apiCfg.middlewareMetricsInc(http.StripPrefix("/app", fs))

	mux.Handle("/app/", wrapped)
	mux.HandleFunc("GET /api/healthz", handler)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("POST /api/users", apiCfg.handlerUsersCreate)
	mux.HandleFunc("POST /api/chirps", apiCfg.handlerChirps)
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerGetChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handlerGetChirpByID)
	mux.HandleFunc("POST /api/login", apiCfg.handlerLogin)
	mux.HandleFunc("POST /api/refresh", apiCfg.handlerRefresh)
	mux.HandleFunc("POST /api/revoke", apiCfg.handlerRevoke)
	mux.HandleFunc("PUT /api/users", apiCfg.handlerUpdateUser)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.handlerDeleteChirpByID)
	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.handlerWebhooks)

	server := http.Server{
		Addr: 		":8080",
		Handler:	mux,
	}

	log.Println("listening on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Println("server stopped:", err)
	}

}


