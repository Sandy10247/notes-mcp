package notes

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/sandilya/notes-mcp/internal/constants"
	"github.com/sandilya/notes-mcp/internal/errs"
)

type Service struct {
	store Store
}

func NewService(s Store) *Service {
	return &Service{store: s}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (Note, error) {
	title, err := normalizeTitle(in.Title)
	if err != nil {
		return Note{}, err
	}
	return s.store.Create(ctx, title, in.Body)
}

func (s *Service) Update(ctx context.Context, in UpdateInput) (Note, error) {
	id, err := normalizeID(in.ID)
	if err != nil {
		return Note{}, err
	}
	if in.Title == nil && in.Body == nil {
		return Note{}, errs.ErrEmptyUpdate
	}

	var title *string
	if in.Title != nil {
		normalized, err := normalizeTitle(*in.Title)
		if err != nil {
			return Note{}, err
		}
		title = &normalized
	}

	return s.store.Update(ctx, id, title, in.Body)
}

func (s *Service) List(ctx context.Context, in ListInput) (ListResult, error) {
	limit, offset, err := normalizeList(in)
	if err != nil {
		return ListResult{}, err
	}

	items, err := s.store.List(ctx, limit, offset)
	if err != nil {
		return ListResult{}, err
	}
	if items == nil {
		items = []Note{}
	}

	return ListResult{
		Notes:  items,
		Limit:  limit,
		Offset: offset,
	}, nil
}

func normalizeTitle(title string) (string, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return "", errs.ErrInvalidTitle
	}
	return trimmed, nil
}

func normalizeID(id string) (string, error) {
	trimmed := strings.TrimSpace(id)
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return "", errs.InvalidID(id)
	}
	return parsed.String(), nil
}

func normalizeList(in ListInput) (int, int, error) {
	limit := in.Limit
	if limit == 0 {
		limit = constants.DefaultListLimit
	}
	if limit < 0 || limit > constants.MaxListLimit {
		return 0, 0, errs.InvalidLimit(in.Limit)
	}

	offset := in.Offset
	if offset < 0 {
		return 0, 0, errs.InvalidOffset(in.Offset)
	}

	return limit, offset, nil
}
