package main

import (
	"log"
	"net/http"
)

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func checkAvailabilityhandler(w http.ResponseWriter, r *http.Request) {

}

func main() {
	http.HandleFunc("/api/check-availability", checkAvailabilityhandler)
	log.Fatal(http.ListenAndServe(":8080", cors(http.DefaultServeMux)))
}
