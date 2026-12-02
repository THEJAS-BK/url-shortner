package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func checkAvailabilityhandler(w http.ResponseWriter, r *http.Request) {
	alias := r.PathValue("url")
	writeJSON(w, http.StatusOK, map[string]string{"alias": alias})
}

func createShortUrl(w http.ResponseWriter, r *http.Request) {

}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found")
	}

	mux := http.NewServeMux()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal("cannot reach database", err)
	}

	//cors
	srv := http.Server{
		Addr:         ":8080",
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		Handler:      http.NewCrossOriginProtection().Handler(mux),
	}

	mux.HandleFunc("/api/check-availability/{url}", checkAvailabilityhandler)
	mux.HandleFunc("/api/create-url", createShortUrl)

	log.Println("Server started succussfully")
	log.Fatal(srv.ListenAndServe())
}
