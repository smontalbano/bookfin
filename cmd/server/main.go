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

	log.Println("Successfully connected to PostgresSQL!")
}
