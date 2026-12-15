package library

import (
	"testing"
)

func TestExtractMetadataManual(t *testing.T) {
	testCases := []struct {
		name string
		path string
	}{
		{
			name: "Audiobook with metadata and artwork",
			path: "~/bookfin-test/audiobooks/Dinniman/input.m4b",
		},
		{
			name: "Audiobook without metadata or artwork",
			path: "~/bookfin-test/audiobooks/Dinniman/output.m4b",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			metadata, err := ExtractMetadata(tc.path)
			if err != nil {
				t.Fatal(err)
			}

			if metadata.Duration <= 0 {
				t.Error("expected audiobook duration to be greater than zero")
			}

			t.Logf("Title: %s", metadata.Title)
			t.Logf("Artist: %s", metadata.Artist)
			t.Logf("Album: %s", metadata.Album)
			t.Logf("Narrator: %s", metadata.Narrator)
			t.Logf("Duration: %s", metadata.Duration)
			t.Logf("Cover image size: %d bytes", len(metadata.CoverImage))
			t.Logf("Cover image format: %s", metadata.CoverImageFormat)
			t.Logf("Cover image width: %d", metadata.CoverImageWidth)
			t.Logf("Cover image height: %d", metadata.CoverImageHeight)
		})
	}
}
