package library

import (
	"log"
	"os"
	"path/filepath"
	"strings"
)

type AudioFile struct {
	Path     string         `json:"path"`
	Name     string         `json:"name"`
	Size     int64          `json:"size"`
	Metadata *AudioMetadata `json:"metadata,omitempty"`
}

func ScanDirectory(root string) ([]AudioFile, error) {
	var files []AudioFile

	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))

		switch ext {
		case ".mp3", ".m4a", ".m4b", ".flac", ".ogg", ".opus", ".aac", ".wav":
		default:
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		metadata, err := ExtractMetadata(path)
		if err != nil {
			log.Printf("Unable to extract metadata from %s: %v", path, err)
			metadata = nil
		}

		files = append(files, AudioFile{
			Path:     path,
			Name:     entry.Name(),
			Size:     info.Size(),
			Metadata: metadata,
		})

		return nil
	})
	if err != nil {
		return nil, err
	}

	return files, nil
}
