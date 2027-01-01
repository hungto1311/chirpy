package api

import (
	"net/http"
	"sync/atomic"

	"github.com/hungto1311/chirpy/internal/database"
)

type Config struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	platform       string
	filepathRoot   string
	jwtSecret      string
}

func NewConfig(db *database.Queries, platform, filepathRoot string, jwtSecret string) *Config {
	return &Config{
		db:           db,
		platform:     platform,
		filepathRoot: filepathRoot,
		jwtSecret:    jwtSecret,
	}
}

func (cfg *Config) Routes() http.Handler {
	mux := http.NewServeMux()

	fsHandler := http.StripPrefix("/app", http.FileServer(http.Dir(cfg.filepathRoot)))
	mux.Handle("/app/", cfg.middlewareMetricsInc(fsHandler))

	mux.HandleFunc("GET /api/healthz", handlerReadiness)
	mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", cfg.handlerReset)
	mux.HandleFunc("POST /api/users", cfg.handlerCreateUser)
	mux.HandleFunc("POST /api/chirps", cfg.handlerCreateChirp)
	mux.HandleFunc("GET /api/chirps", cfg.handlerListAllChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", cfg.handlerGetChirp)
	mux.HandleFunc("POST /api/login", cfg.handlerLogin)
	return mux
}
