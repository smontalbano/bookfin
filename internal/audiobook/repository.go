package audiobook

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Audiobook struct {
	ID          int64
	Title       string
	Description string
	CoverImage  *string
	Authors     []string
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Audiobook, error) {
	query := `
		SELECT
			a.id,
			a.title,
			a.descr,
			a.cover_image,
			ARRAY_AGG(au.name) AS authors
		FROM audiobooks a
		JOIN audiobook_authors aa ON a.id = aa.audiobook_id
		JOIN authors au ON aa.author_id = au.id
		WHERE a.id = $1
		GROUP BY a.id;
		`
	var audiobook Audiobook

	err := r.db.QueryRow(ctx, query, id).Scan(
		&audiobook.ID,
		&audiobook.Title,
		&audiobook.Description,
		&audiobook.CoverImage,
		&audiobook.Authors,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, err
	}

	return &audiobook, nil
}
