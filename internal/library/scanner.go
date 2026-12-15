package library

import (
	"os"
	"path/filepath"
	"strings"
)

type AudioFile struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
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

		files = append(files, AudioFile{
			Path: path,
			Name: entry.Name(),
			Size: info.Size(),
		})

		return nil
	})
	if err != nil {
		return nil, err
	}

	return files, nil
}
