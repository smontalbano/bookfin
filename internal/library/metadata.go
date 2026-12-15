package library

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/simonhull/audiometa"
)

func ExtractMetadata(path string) (*AudioMetadata, error) {
	file, err := audiometa.Open(path)
	if err != nil {
		return nil, fmt.Errorf("unable to extract audio metadata: %w", err)
	}
	defer file.Close()

	metadata := &AudioMetadata{
		Path:     path,
		Title:    file.Tags.Title,
		Artist:   file.Tags.Artist,
		Album:    file.Tags.Album,
		Narrator: file.Tags.Narrator,
		Duration: file.Audio.Duration,
	}

	artwork, err := file.ExtractArtwork()
	if err != nil {
		return nil, fmt.Errorf("unable to extract cover artwork: %w", err)
	}

	if len(artwork) > 0 {
		metadata.CoverImage = artwork[0].Data

		config, format, err := image.DecodeConfig(bytes.NewReader(metadata.CoverImage))
		if err != nil {
			return nil, fmt.Errorf("unable to identify cover image: %w", err)
		}

		metadata.CoverImageFormat = format
		metadata.CoverImageWidth = config.Width
		metadata.CoverImageHeight = config.Height
	}

	return metadata, nil
}
