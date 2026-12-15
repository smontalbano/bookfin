package library

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirectoryExtractsMetadata(t *testing.T) {
	dir := t.TempDir()

	fixture := "testdata/test.m4b"
	destination := filepath.Join(dir, "test.m4b")

	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(destination, data, 0644); err != nil {
		t.Fatal(err)
	}

	files, err := ScanDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 audio file, got %d", len(files))
	}

	if files[0].Metadata == nil {
		t.Fatal("expected audiobook metadata, got nil")
	}

	if files[0].Metadata.Title != "Test Audiobook" {
		t.Errorf("expected title %q, got %q",
			"Test Audiobook",
			files[0].Metadata.Title,
		)
	}

	if files[0].Metadata.Artist != "Test Author" {
		t.Errorf("expected artist %q, got %q",
			"Test Author",
			files[0].Metadata.Artist,
		)
	}
}

func TestScanDirectoryWithoutMetadata(t *testing.T) {
	dir := t.TempDir()

	fixture := "testdata/no_metadata.m4b"
	destination := filepath.Join(dir, "no_metadata.m4b")

	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(destination, data, 0644); err != nil {
		t.Fatal(err)
	}

	files, err := ScanDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 audio file, got %d", len(files))
	}

	if files[0].Metadata == nil {
		t.Fatal("expected metadata extraction to succeed")
	}

	if files[0].Metadata.Title != "" {
		t.Errorf("expected empty title, got %q", files[0].Metadata.Title)
	}

	if files[0].Metadata.Artist != "" {
		t.Errorf("expected empty artist, got %q", files[0].Metadata.Artist)
	}

	if len(files[0].Metadata.CoverImage) != 0 {
		t.Errorf("expected no cover image, got %d bytes",
			len(files[0].Metadata.CoverImage))
	}
}

func TestScanDirectoryWithCorruptedAudio(t *testing.T) {
	dir := t.TempDir()

	data, err := os.ReadFile("testdata/test.m4b")
	if err != nil {
		t.Fatal(err)
	}

	validFile := filepath.Join(dir, "test.m4b")
	if err := os.WriteFile(validFile, data, 0644); err != nil {
		t.Fatal(err)
	}

	corruptedFile := filepath.Join(dir, "corrupted.m4b")
	if err := os.WriteFile(corruptedFile, []byte("not a valid audio file"), 0644); err != nil {
		t.Fatal(err)
	}

	files, err := ScanDirectory(dir)
	if err != nil {
		t.Fatalf("expected scan to succeed, got: %v", err)
	}

	for _, file := range files {
		switch file.Name {
		case "valid.m4b":
			if file.Metadata == nil {
				t.Error("expected metadata for valid audiobook")
			}

		case "corrupted.m4b":
			if file.Metadata != nil {
				t.Error("expected nil metadata for corrupted audiobook")
			}
		}
	}

}
