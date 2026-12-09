package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/THEJAS-BK/url-shortner/internal"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type app struct {
	db *pgxpool.Pool
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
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

// ! create url

func (a *app) createShortUrl(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ShortUrl string `json:"longUrl"`
		LongUrl  string `json:"customShortUrl"`
	}

	//error check
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ShortUrl == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is required"})
		return
	}

	if len(body.LongUrl) > 16 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Custom short url must be at most 16 characters"})
		return
	}

	var id uint64

	err := a.db.QueryRow(r.Context(), `SELECT nextval('urls_id_seq')`).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not generate id"})
	}

	code := body.LongUrl
	if code == "" {
		code = internal.EncodeBase62(id)
	}

	_, err = a.db.Exec(r.Context(),
		`INSERT INTO urls (id, code,long_url) VALUES ($1,$2,$3)`,
		id, code, body.LongUrl,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "short url already taken"})
			return
		}
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Could not save Url"})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"code": code})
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
		Handler:      cors(mux),
	}
	a := &app{db: pool}
	mux.HandleFunc("/api/check-availability/{url}", a.checkAvailabilityhandler)
	mux.HandleFunc("/api/create-short-url", a.createShortUrl)

	log.Println("Server started succussfully")
	log.Fatal(srv.ListenAndServe())
}
