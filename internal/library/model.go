package library

import "time"

type Library struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at"`
}

type LibraryAudiobook struct {
	ID        int64     `json:"id"`
	LibraryID int64     `json:"library_id"`
	Path      string    `json:"path"`
	Title     *string   `json:"title"`
	Artist    *string   `json:"artist"`
	Album     *string   `json:"album"`
	Narrator  *string   `json:"narrator"`
	Duration  *int64    `json:"duration"`
	FileSize  int64     `json:"file_size"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AudioMetadata struct {
	Path             string        `json:"path"`
	Title            string        `json:"title"`
	Artist           string        `json:"artist"`
	Album            string        `json:"album"`
	Narrator         string        `json:"narrator"`
	Duration         time.Duration `json:"duration"`
	CoverImage       []byte        `json:"-"`
	CoverImageFormat string        `json:"cover_image_format"`
	CoverImageWidth  int           `json:"cover_image_width"`
	CoverImageHeight int           `json:"cover_image_height"`
}
