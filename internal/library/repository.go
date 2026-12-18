package library

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(ctx context.Context, library *Library) error {
	query := `
	INSERT INTO libraries (name,path)
	VALUES ($1, $2)
	RETURNING id, created_at;`

	err := r.db.QueryRow(
		ctx,
		query,
		library.Name,
		library.Path,
	).Scan(
		&library.ID,
		&library.CreatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Library, error) {
	query := `
		SELECT id, name, path, created_at
		FROM libraries
		WHERE id = $1;`

	library := &Library{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&library.ID,
		&library.Name,
		&library.Path,
		&library.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return library, nil
}

func (r *Repository) GetAll(ctx context.Context) ([]Library, error) {
	query := `
		SELECT id, name, path, created_at
		FROM libraries
		ORDER BY name;`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var libraries []Library

	for rows.Next() {
		var library Library

		err := rows.Scan(
			&library.ID,
			&library.Name,
			&library.Path,
			&library.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		libraries = append(libraries, library)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return libraries, nil
}

func (r *Repository) Update(ctx context.Context, library *Library) error {
	query := `
		UPDATE libraries
		SET name = $1, path = $2
		WHERE id = $3
		RETURNING created_at;`

	err := r.db.QueryRow(
		ctx,
		query,
		library.Name,
		library.Path,
		library.ID,
	).Scan(&library.CreatedAt)

	return err
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM libraries WHERE id = $1;`

	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *Repository) UpsertAudiobooks(ctx context.Context, libraryID int64, audiobooks []LibraryAudiobook) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, audiobook := range audiobooks {
		query := `
			INSERT INTO library_audiobooks (
				library_id,
				path,
				title,
				artist,
				album,
				narrator,
				duration,
				file_size
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (library_id, path)
			DO UPDATE SET
				title = EXCLUDED.title,
				artist = EXCLUDED.artist,
				album = EXCLUDED.album,
				narrator = EXCLUDED.narrator,
				duration = EXCLUDED.duration,
				file_size = EXCLUDED.file_size,
				updated_at = NOW()
		`

		_, err := tx.Exec(ctx, query,
			libraryID,
			audiobook.Path,
			audiobook.Title,
			audiobook.Artist,
			audiobook.Album,
			audiobook.Narrator,
			audiobook.Duration,
			audiobook.FileSize,
		)
		if err != nil {
			return fmt.Errorf("unable to upsert audiobook %s: %w", audiobook.Path, err)
		}
	}

	return tx.Commit(ctx)
}

type RepositoryInterface interface {
	Create(ctx context.Context, library *Library) error
	GetByID(ctx context.Context, id int64) (*Library, error)
	GetAll(ctx context.Context) ([]Library, error)
	Update(ctx context.Context, library *Library) error
	Delete(ctx context.Context, id int64) error
	UpsertAudiobooks(ctx context.Context, libraryID int64, audiobooks []LibraryAudiobook) error
}
