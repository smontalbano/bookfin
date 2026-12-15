package library

import (
	"context"
	"errors"
	"os"
)

type Service struct {
	repo RepositoryInterface
}

func NewService(repo RepositoryInterface) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(ctx context.Context, library *Library) error {
	if library.Name == "" {
		return errors.New("library name is required")
	}

	if library.Path == "" {
		return errors.New("library path is required")
	}

	info, err := os.Stat(library.Path)
	if err != nil {
		return errors.New("Library path does not exist")
	}

	if !info.IsDir() {
		return errors.New("Library path must be a directory")
	}

	return s.repo.Create(ctx, library)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Library, error) {
	if id <= 0 {
		return nil, errors.New("invalid library ID")
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) GetAll(ctx context.Context) ([]Library, error) {
	return s.repo.GetAll(ctx)
}

func (s *Service) Update(ctx context.Context, library *Library) error {
	if library.ID <= 0 {
		return errors.New("invalid library ID")
	}

	if library.Name == "" {
		return errors.New("library name is required")
	}

	if library.Path == "" {
		return errors.New("library path is required")
	}

	info, err := os.Stat(library.Path)
	if err != nil {
		return errors.New("Library path does not exist")
	}

	if !info.IsDir() {
		return errors.New("Library path must be a directory")
	}

	return s.repo.Update(ctx, library)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("invalid library ID")
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) Scan(ctx context.Context, id int64) ([]AudioFile, error) {
	if id <= 0 {
		return nil, errors.New("Invalid library ID")
	}

	library, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return ScanDirectory(library.Path)
}
