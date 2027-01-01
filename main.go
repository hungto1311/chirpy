package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/hungto1311/chirpy/internal/api"
	"github.com/hungto1311/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const (
	filepathRoot = "."
	serverAddr   = ":8080"
)

func main() {
	godotenv.Load()

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is not set")
	}

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error opening database: %s", err)
	}
	defer db.Close()

	dbQueries := database.New(db)
	platform := os.Getenv("PLATFORM")


	apiCfg := api.NewConfig(dbQueries, platform, filepathRoot, jwtSecret)
	server := &http.Server{
		Addr:    serverAddr,
		Handler: apiCfg.Routes(),
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
