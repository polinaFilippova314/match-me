package main

import (
	"context"
	"log"
	"match/internal/db"
	"net/http"
	"os"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	pool, err := db.Connect(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("cannot connect to database: %v", err)
	}
	log.Println("connected to database")
	defer pool.Close()
	err = db.Migrate(dbURL)
	if err != nil {
		log.Fatalf("cannot apply migrations: %v", err)
	}
	log.Println("migrations applied")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	log.Println("server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}
