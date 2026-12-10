package audiobook

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/smontalbano/bookfin/internal/database"
)

func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("unable to connect to database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	return pool
}

func TestRepositoryGetByID(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)

	ctx := context.Background()

	// Generate unique test data
	unique := time.Now().UnixNano()
	authorName := fmt.Sprintf("Test Author %d", unique)
	title := fmt.Sprintf("Test Audiobook %d", unique)

	// Insert an author
	var authorID int64
	err := pool.QueryRow(ctx,
		`INSERT INTO authors (name) VALUES ($1) RETURNING id`,
		authorName,
	).Scan(&authorID)

	if err != nil {
		t.Fatalf("unable to insert test author: %v", err)
	}

	// Insert an audiobook
	var audiobookID int64
	err = pool.QueryRow(ctx,
		`INSERT INTO audiobooks (title, descr, published_at)
			VALUES ($1, $2, $3)
			RETURNING id`,
		title,
		"Test audiobook description",
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
	).Scan(&audiobookID)

	if err != nil {
		t.Fatalf("unable to insert test audiobook: %v", err)
	}

	// Associate author with audiobook
	_, err = pool.Exec(ctx,
		`INSERT INTO audiobook_authors (audiobook_id, author_id)
		VALUES ($1, $2)`,
		audiobookID,
		authorID,
	)

	if err != nil {
		t.Fatalf("unable to associate author with audiobook: %v", err)
	}

	// Call GetByID
	result, err := repo.GetByID(ctx, audiobookID)
	if err != nil {
		t.Fatalf("GetByID returned an error: %v", err)
	}

	// Verify audiobook

	if result.ID != audiobookID {
		t.Errorf("expected ID %d, got %d", audiobookID, result.ID)
	}

	if result.Title != title {
		t.Errorf("expected title %q, got %q", title, result.Title)
	}

	if len(result.Authors) != 1 || result.Authors[0] != authorName {
		t.Errorf("expected author %q, got %v", authorName, result.Authors)
	}

	// Remove test data
	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(),
			`DELETE FROM audiobooks WHERE id = $1`,
			audiobookID,
		)
		if err != nil {
			t.Errorf("unable to cleanup test audiobook: %v", err)
		}

		_, err = pool.Exec(context.Background(),
			`DELETE FROM authors WHERE id = $1`,
			authorID,
		)
		if err != nil {
			t.Errorf("unable to cleanup test author: %v", err)
		}
	})
}

func TestRepositoryGetByIDNotFound(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)

	ctx := context.Background()

	_, err := repo.GetByID(ctx, 9999999999)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestRepositoryGetAll(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)

	ctx := context.Background()

	unique := time.Now().UnixNano()
	title := fmt.Sprintf("Test Audiobook %d", unique)

	var audiobookID int64

	err := pool.QueryRow(ctx,
		`INSERT INTO audiobooks (title, descr, published_at)
     VALUES ($1, $2, $3)
     RETURNING id`,
		title,
		"Test description",
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
	).Scan(&audiobookID)

	if err != nil {
		t.Fatalf("unable to insert test audiobook: %v", err)
	}

	result, err := repo.GetAll(ctx)

	found := false

	for _, audiobook := range result {
		if audiobook.ID == audiobookID {
			found = true

			if audiobook.Title != title {
				t.Errorf("expected title %q, got %q", title, audiobook.Title)
			}

			if len(audiobook.Authors) != 0 {
				t.Errorf("expected no authors, got %v", audiobook.Authors)
			}

			break
		}
	}

	if !found {
		t.Errorf("audiobook with ID %d was not returned", audiobookID)
	}
	if err != nil {
		t.Fatalf("GetAll returned an error: %v", err)
	}
	if result == nil {
		t.Fatal("expected at least one audiobook")
	}

	for _, audiobook := range result {
		if audiobook.Title == "" {
			t.Error("found audiobook with empty title")
		}
	}

	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(),
			`DELETE FROM audiobooks WHERE id = $1`,
			audiobookID,
		)
		if err != nil {
			t.Errorf("unable to clean up test audiobook: %v", err)
		}
	})
}

func TestRepositoryCreate(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)

	unique := time.Now().UnixNano()
	authorName := fmt.Sprintf("Test Create Author %d", unique)

	audiobook := &Audiobook{
		Title:       "Test Create Audiobook",
		Description: "Testing repository Create",
		PublishedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		Authors:     []string{authorName},
	}

	ctx := context.Background()
	err := repo.Create(ctx, audiobook)
	if err != nil {
		t.Fatalf("Create returned an error: %v:", err)
	}

	result, err := repo.GetByID(ctx, audiobook.ID)
	if err != nil {
		t.Fatalf("unable to retrieve created audiobook: %v", err)
	}

	if len(result.Authors) != 1 {
		t.Fatalf("expected 1 author, got %d", len(result.Authors))
	}

	if result.Authors[0] != authorName {
		t.Errorf("expected author %q, got %q", authorName, result.Authors[0])
	}

	if audiobook.ID <= 0 {
		t.Error("ID cannot be less than 1")
	}

	t.Cleanup(func() {
		_, err := pool.Exec(ctx,
			`DELETE FROM audiobooks WHERE id = $1`,
			audiobook.ID)
		if err != nil {
			t.Errorf("unable to clean up audiobook: %v", err)
		}

		_, err = pool.Exec(ctx,
			`DELETE FROM authors WHERE name = $1`,
			authorName,
		)
		if err != nil {
			t.Errorf("unable to clean up author: %v", err)
		}
	})
}

func TestRepositoryCreateExistingAuthor(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)

	unique := time.Now().UnixNano()
	authorName := fmt.Sprintf("Test Author Name %d", unique)
	ctx := context.Background()

	var authorID int64

	err := pool.QueryRow(
		ctx,
		`INSERT INTO authors (name) VALUES ($1) RETURNING id`,
		authorName,
	).Scan(&authorID)

	if err != nil {
		t.Fatalf("unable to insert test author: %v", err)
	}

	audiobook := &Audiobook{
		Title:       "Test Create Audiobook",
		Description: "Testing repository Create",
		PublishedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		Authors:     []string{authorName},
	}

	err = repo.Create(ctx, audiobook)
	if err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}

	var authorCount int

	err = pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM authors WHERE name = $1`,
		authorName,
	).Scan(&authorCount)

	if err != nil {
		t.Fatalf("unable to count authors: %v", err)
	}

	if authorCount != 1 {
		t.Errorf("expected 1 author, got %d", authorCount)
	}

	result, err := repo.GetByID(ctx, audiobook.ID)
	if err != nil {
		t.Fatalf("unable to retrieve audiobook: %v", err)
	}

	if len(result.Authors) != 1 {
		t.Fatalf("expected 1 author, got %d", len(result.Authors))
	}

	if result.Authors[0] != authorName {
		t.Errorf("expected author %q, got %q", authorName, result.Authors[0])
	}

	t.Cleanup(func() {
		_, err := pool.Exec(ctx,
			`DELETE FROM authors WHERE id = $1`,
			authorID)
		if err != nil {
			t.Errorf("could not delete test author: %v", err)
		}
	})
}

func TestRepositoryUpdate(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)
	ctx := context.Background()

	unique := time.Now().UnixNano()
	authorName := fmt.Sprintf("Test Update Author %d", unique)

	audiobook := &Audiobook{
		Title:       "Test Update Audiobook",
		Description: "Original description",
		PublishedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		Authors:     []string{authorName},
	}

	err := repo.Create(ctx, audiobook)
	if err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}

	newAuthor := fmt.Sprintf("Test New Author %d", time.Now().UnixNano())

	t.Cleanup(func() {
		_, err := pool.Exec(ctx, `DELETE FROM audiobooks WHERE id = $1`, audiobook.ID)
		if err != nil {
			t.Errorf("unable to delete test audiobook: %v", err)
		}

		_, err = pool.Exec(ctx, `DELETE FROM authors WHERE name = $1`, authorName)
		if err != nil {
			t.Errorf("unable to delete test author: %v", err)
		}

		_, err = pool.Exec(ctx, `DELETE FROM authors WHERE name = $1`, newAuthor)
		if err != nil {
			t.Errorf("unable to delete new test author: %v", err)
		}
	})

	audiobook.Title = "Test Update Audiobook - Updated"
	audiobook.Description = "Updated description"

	err = repo.Update(ctx, audiobook.ID, audiobook)
	if err != nil {
		t.Fatalf("Update returned an error: %v", err)
	}

	result, err := repo.GetByID(ctx, audiobook.ID)
	if err != nil {
		t.Fatalf("unable to retrieve updated audiobook: %v", err)
	}

	if result.Title != "Test Update Audiobook - Updated" {
		t.Errorf("expected updated title, got %q", result.Title)
	}

	if result.Description != "Updated description" {
		t.Errorf("expected updated description, got %q", result.Description)
	}

	audiobook.Authors = []string{newAuthor}

	err = repo.Update(ctx, audiobook.ID, audiobook)
	if err != nil {
		t.Fatalf("Update returned an error: %v", err)
	}

	result, err = repo.GetByID(ctx, audiobook.ID)
	if err != nil {
		t.Fatalf("unable to retrieve audiobook after author update: %v", err)
	}

	if len(result.Authors) != 1 {
		t.Fatalf("expected 1 author, got %d", len(result.Authors))
	}

	if result.Authors[0] != newAuthor {
		t.Errorf("expected author %q, got %q", newAuthor, result.Authors[0])
	}
}

func TestRepositoryUpdateNotFound(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)
	ctx := context.Background()

	audiobook := &Audiobook{
		Title:       "Nonexistent Audiobook",
		Description: "This audiobook does not exist",
		PublishedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		Authors:     []string{"Test Author"},
	}
	err := repo.Update(ctx, 9999999999, audiobook)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestRepositoryUpdateRollback(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)
	ctx := context.Background()

	unique := time.Now().UnixNano()
	authorName := fmt.Sprintf("Test Update Author %d", unique)

	audiobook := &Audiobook{
		Title:       "Test Update Audiobook",
		Description: "Original description",
		PublishedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		Authors:     []string{authorName},
	}

	err := repo.Create(ctx, audiobook)
	if err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}

	newAuthor := fmt.Sprintf("Test New Author %d", time.Now().UnixNano())

	t.Cleanup(func() {
		_, err := pool.Exec(ctx, `DELETE FROM audiobooks WHERE id = $1`, audiobook.ID)
		if err != nil {
			t.Errorf("unable to delete test audiobook: %v", err)
		}

		_, err = pool.Exec(ctx, `DELETE FROM authors WHERE name = $1`, authorName)
		if err != nil {
			t.Errorf("unable to delete test author: %v", err)
		}

		_, err = pool.Exec(ctx, `DELETE FROM authors WHERE name = $1`, newAuthor)
		if err != nil {
			t.Errorf("unable to delete new test author: %v", err)
		}
	})

	audiobook.Title = "This update should fail"
	audiobook.Authors = []string{newAuthor, newAuthor}

	err = repo.Update(ctx, audiobook.ID, audiobook)

	if err == nil {
		t.Fatal("expected Update to return an error")
	}

	result, err := repo.GetByID(ctx, audiobook.ID)
	if err != nil {
		t.Fatalf("unable to retrieve audiobook: %v", err)
	}

	if result.Title != "Test Update Audiobook" {
		t.Errorf("expected original title, got %q", result.Title)
	}

	if len(result.Authors) != 1 {
		t.Fatalf("expected 1 author, got %d", len(result.Authors))
	}

	if result.Authors[0] != authorName {
		t.Errorf("expected original author %q, got %q", authorName, result.Authors[0])
	}
}

func TestRepositoryDelete(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)
	ctx := context.Background()

	unique := time.Now().UnixNano()
	authorName := fmt.Sprintf("Test Delete Author %d", unique)

	audiobook := &Audiobook{
		Title:       "Test Delete Audiobook",
		Description: "Testing repository Delete",
		PublishedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		Authors:     []string{authorName},
	}

	err := repo.Create(ctx, audiobook)
	if err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(ctx, `DELETE FROM audiobooks WHERE id = $1`, audiobook.ID)
		if err != nil {
			t.Errorf("unable to delete test audiobook: %v", err)
		}

		_, err = pool.Exec(ctx, `DELETE FROM authors WHERE name = $1`, authorName)
		if err != nil {
			t.Errorf("unable to delete test author: %v", err)
		}
	})

	err = repo.Delete(ctx, audiobook.ID)
	if err != nil {
		t.Fatalf("Delete returned an error: %v", err)
	}

	_, err = repo.GetByID(ctx, audiobook.ID)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestRepositoryDeleteNotFound(t *testing.T) {
	pool := testDB(t)
	repo := NewRepository(pool)
	ctx := context.Background()

	err := repo.Delete(ctx, 9999999999)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}
