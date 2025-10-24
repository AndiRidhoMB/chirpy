package main

import (
	"log"
	"net/http"
	"os"
	"database/sql"

	"github.com/AndiRidhoMB/chirpy/internal/database"
	"github.com/joho/godotenv"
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
	apiCfg := apiConfig{db: dbQueries}

	mux := http.NewServeMux()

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


