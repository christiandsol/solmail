package main

import (
	"fmt"
	"github.com/christiandsol/solmail/session"
	"log"
	"net/http"
)

func corsMiddleware(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	}
}

func main() {
	var s session.Session
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/fetch-messages", s.FetchMessageSlice)
	fmt.Println("Server is running on http://localhost:8080")

	c, err := session.Connect(&s)
	if err != nil {
		fmt.Println("Error occured in connection")
	}
	defer c.Close()

	err = session.FetchInbox(&s)
	if err != nil {
		log.Fatalf("failed to select inbox: %v", err)
	}
	http.ListenAndServe(":8080", corsMiddleware(mux))
}
