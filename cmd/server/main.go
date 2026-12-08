package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/smontalbano/bookfin/internal/audiobook"
	"github.com/smontalbano/bookfin/internal/database"
)

func main() {

	// Connect to Postgres
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	pool, err := database.NewPool(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	audiobookRepo := audiobook.NewRepository(pool)

	audiobookHandler := audiobook.NewHandler(audiobookRepo)

	r := chi.NewRouter()

	r.Get("/api/audiobooks", audiobookHandler.GetAll)
	r.Get("/api/audiobooks/{id}", audiobookHandler.GetByID)
	r.Post("/api/audiobooks", audiobookHandler.Create)
	r.Put("/api/audiobooks/{id}", audiobookHandler.Update)
	r.Delete("/api/audiobooks/{id}", audiobookHandler.Delete)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Println("Starting server on :8080")

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}

}
