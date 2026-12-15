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
	"github.com/smontalbano/bookfin/internal/library"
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
	libraryRepo := library.NewRepository(pool)
	libraryService := library.NewService(libraryRepo)
	libraryHandler := library.NewHandler(libraryService)

	r := chi.NewRouter()

	r.Route("/api/audiobook", func(r chi.Router) {
		r.Get("/", audiobookHandler.GetAll)
		r.Get("/{id}", audiobookHandler.GetByID)
		r.Post("/", audiobookHandler.Create)
		r.Put("/{id}", audiobookHandler.Update)
		r.Delete("/{id}", audiobookHandler.Delete)
	})

	r.Route("/api/libraries", func(r chi.Router) {
		r.Get("/", libraryHandler.GetAll)
		r.Get("/{id}", libraryHandler.GetByID)
		r.Post("/", libraryHandler.Create)
		r.Put("/{id}", libraryHandler.Update)
		r.Delete("/{id}", libraryHandler.Delete)
		r.Get("/{id}/scan", libraryHandler.Scan)
	})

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
