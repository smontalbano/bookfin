package main

import (
	"context"
	"log"
	"os"
	"time"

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

	book, err := audiobookRepo.GetByID(ctx, 1)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Successfully connected to PostgresSQL!")

	log.Printf("Audiobook: %+v\n", book)

	books, err := audiobookRepo.GetAll(ctx)

	for _, book := range books {
		log.Printf("Audiobook: %+v\n", book)
	}

}
