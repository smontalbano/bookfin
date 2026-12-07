package audiobook

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Audiobook struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CoverImage  *string   `json:"cover_image"`
	Authors     []string  `json:"authors"`
	PublishedAt time.Time `json:"published_at"`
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

func (r *Repository) Create(ctx context.Context, audiobook *Audiobook) error {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO audiobooks (title, descr, cover_image, published_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id;`

	err = tx.QueryRow(
		ctx,
		query,
		audiobook.Title,
		audiobook.Description,
		audiobook.CoverImage,
		audiobook.PublishedAt,
	).Scan(&audiobook.ID)

	if err != nil {
		return err
	}

	for _, authorName := range audiobook.Authors {
		var authorID int64

		err := tx.QueryRow(
			ctx,
			`INSERT INTO authors (name)
			 VALUES ($1)
			 ON CONFLICT (name) DO NOTHING
			 RETURNING id;`,
			authorName,
		).Scan(&authorID)

		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}

			err = tx.QueryRow(
				ctx,
				`SELECT id FROM authors WHERE name = $1`,
				authorName,
			).Scan(&authorID)

			if err != nil {
				return err
			}
		}

		_, err = tx.Exec(
			ctx,
			`INSERT INTO audiobook_authors (audiobook_id, author_id)
			 VALUES ($1, $2)`,
			audiobook.ID,
			authorID,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *Repository) Update(ctx context.Context, id int64, audiobook *Audiobook) error {

	tx, err := r.db.Begin(ctx)

	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		UPDATE audiobooks
		SET
			title = $1,
			descr = $2,
			cover_image = $3,
			published_at = $4
		WHERE id = $5`

	result, err := tx.Exec(
		ctx,
		query,
		audiobook.Title,
		audiobook.Description,
		audiobook.CoverImage,
		audiobook.PublishedAt,
		id,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	_, err = tx.Exec(
		ctx,
		`DELETE FROM audiobook_authors WHERE audiobook_id = $1`,
		id,
	)
	if err != nil {
		return err
	}

	for _, authorName := range audiobook.Authors {
		var authorID int64

		err := tx.QueryRow(
			ctx,
			`INSERT INTO authors (name)
			 VALUES ($1)
			 ON CONFLICT (name) DO NOTHING
			 RETURNING id;`,
			authorName,
		).Scan(&authorID)

		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}

			err = tx.QueryRow(
				ctx,
				`SELECT id FROM authors WHERE name = $1`,
				authorName,
			).Scan(&authorID)

			if err != nil {
				return err
			}
		}

		_, err = tx.Exec(
			ctx,
			`INSERT INTO audiobook_authors (audiobook_id, author_id)
			 VALUES ($1, $2)`,
			audiobook.ID,
			authorID,
		)
		if err != nil {
			return err
		}
	}

	for _, authorName := range audiobook.Authors {
		var authorID int64

		err := tx.QueryRow(
			ctx,
			`INSERT INTO authors (name)
         VALUES ($1)
         ON CONFLICT (name) DO NOTHING
         RETURNING id;`,
			authorName,
		).Scan(&authorID)

		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}

			err = tx.QueryRow(
				ctx,
				`SELECT id FROM authors WHERE name = $1`,
				authorName,
			).Scan(&authorID)

			if err != nil {
				return err
			}
		}

		_, err = tx.Exec(
			ctx,
			`INSERT INTO audiobook_authors (audiobook_id, author_id)
     		 VALUES ($1, $2)`,
			id,
			authorID,
		)
		if err != nil {
			return err
		}

	}

	return tx.Commit(ctx)
}
