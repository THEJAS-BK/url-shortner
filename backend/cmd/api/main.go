package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/THEJAS-BK/url-shortner/internal"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type app struct {
	db *pgxpool.Pool
}

var counter int = 0

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (a *app) checkAvailabilityhandler(w http.ResponseWriter, r *http.Request) {
	alias := r.PathValue("url")
	writeJSON(w, http.StatusOK, map[string]string{"alias": alias})
}

func (a *app) createShortUrl(w http.ResponseWriter, r *http.Request) {
	val := internal.EncodeBase62(uint64(counter + 1))

	var body struct {
		url string `json:"url`
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"url is ": body.url})

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.url == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is required"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"val": val})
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
	a := &app{db: pool}
	mux.HandleFunc("/api/check-availability/{url}", a.checkAvailabilityhandler)
	mux.HandleFunc("/api/create-url", a.createShortUrl)

	log.Println("Server started succussfully")
	log.Fatal(srv.ListenAndServe())
}
