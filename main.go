package main

import (
	"fmt"
	"log"
	"net/http"

	"loadCoefficients/scraping"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/test", scraping.WebScrapingTest)

	fmt.Println("Servidor SIRCREB corriendo en http://localhost:3000")
	if err := http.ListenAndServe(":3000", addCORSHeaders(mux)); err != nil {
		log.Fatal(err)
	}
}

func addCORSHeaders(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		handler.ServeHTTP(w, r)
	})
}
