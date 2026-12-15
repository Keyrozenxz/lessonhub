package workspace

import (
	"context"
	"strings"
	"unicode/utf8"
)

type store interface {
	Create(ctx context.Context, name string) (Workspace, error)
	GetByID(ctx context.Context, id int64) (Workspace, error)
}

type Service struct {
	repo store
}

func NewService(r store) *Service {
	return &Service{repo: r}
}

const maxNameLength = 100

func (s *Service) Create(ctx context.Context, name string) (Workspace, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return Workspace{}, ErrInvalidName
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return Workspace{}, ErrInvalidName
	}

	return s.repo.Create(ctx, name)
}

func (s *Service) GetByID(ctx context.Context, id int64) (Workspace, error) {
	if id <= 0 {
		return Workspace{}, ErrNotFound
	}

	return s.repo.GetByID(ctx, id)
}
