package audiobook

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Audiobook struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	CoverImage  *string  `json:"cover_image"`
	Authors     []string `json:"authors"`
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

func (r *Repository) GetAll(ctx context.Context) ([]Audiobook, error) {

	query := `
		SELECT
			a.id,
			a.title,
			a.descr,
			a.cover_image,
			COALESCE(
				ARRAY_AGG(au.name) FILTER (WHERE au.id IS NOT NULL),
				'{}'
			) AS authors
		FROM audiobooks a
		LEFT JOIN audiobook_authors aa ON a.id = aa.audiobook_id
		LEFT JOIN authors au ON aa.author_id = au.id
		GROUP BY a.id
		ORDER BY a.title;`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	audiobooks := make([]Audiobook, 0)

	for rows.Next() {
		var audiobook Audiobook

		err := rows.Scan(
			&audiobook.ID,
			&audiobook.Title,
			&audiobook.Description,
			&audiobook.CoverImage,
			&audiobook.Authors,
		)
		if err != nil {
			return nil, err
		}

		audiobooks = append(audiobooks, audiobook)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return audiobooks, nil
}
