package notes

import (
	"context"
	"errors"
	"testing"

	"github.com/sandilya/notes-mcp/internal/constants"
	"github.com/sandilya/notes-mcp/internal/errs"
)

type fakeStore struct {
	notes []Note
	err   error
}

func (f *fakeStore) Create(_ context.Context, title, body string) (Note, error) {
	if f.err != nil {
		return Note{}, f.err
	}
	note := Note{ID: "11111111-1111-1111-1111-111111111111", Title: title, Body: body}
	f.notes = append(f.notes, note)
	return note, nil
}

func (f *fakeStore) Update(_ context.Context, id string, title, body *string) (Note, error) {
	if f.err != nil {
		return Note{}, f.err
	}
	for i, note := range f.notes {
		if note.ID != id {
			continue
		}
		if title != nil {
			note.Title = *title
		}
		if body != nil {
			note.Body = *body
		}
		f.notes[i] = note
		return note, nil
	}
	return Note{}, errs.NotFound(id)
}

func (f *fakeStore) List(_ context.Context, limit, offset int) ([]Note, error) {
	if f.err != nil {
		return nil, f.err
	}
	if offset >= len(f.notes) {
		return []Note{}, nil
	}
	end := offset + limit
	if end > len(f.notes) {
		end = len(f.notes)
	}
	out := make([]Note, end-offset)
	copy(out, f.notes[offset:end])
	return out, nil
}

func (f *fakeStore) Close() {}

func TestCreateRejectsBlankTitle(t *testing.T) {
	svc := NewService(&fakeStore{})
	_, err := svc.Create(context.Background(), CreateInput{Title: "  "})
	if !errors.Is(err, errs.ErrInvalidTitle) {
		t.Fatalf("got %v, want %v", err, errs.ErrInvalidTitle)
	}
}

func TestCreateTrimsTitle(t *testing.T) {
	svc := NewService(&fakeStore{})
	note, err := svc.Create(context.Background(), CreateInput{Title: "  hello  ", Body: "world"})
	if err != nil {
		t.Fatal(err)
	}
	if note.Title != "hello" {
		t.Fatalf("title = %q", note.Title)
	}
}

func TestUpdateRequiresField(t *testing.T) {
	svc := NewService(&fakeStore{})
	_, err := svc.Update(context.Background(), UpdateInput{ID: "11111111-1111-1111-1111-111111111111"})
	if !errors.Is(err, errs.ErrEmptyUpdate) {
		t.Fatalf("got %v, want %v", err, errs.ErrEmptyUpdate)
	}
}

func TestUpdateRejectsInvalidID(t *testing.T) {
	svc := NewService(&fakeStore{})
	title := "next"
	_, err := svc.Update(context.Background(), UpdateInput{ID: "not-a-uuid", Title: &title})
	if !errors.Is(err, errs.ErrInvalidID) {
		t.Fatalf("got %v, want %v", err, errs.ErrInvalidID)
	}
}

func TestListUsesDefaultLimit(t *testing.T) {
	store := &fakeStore{notes: []Note{{ID: "11111111-1111-1111-1111-111111111111", Title: "one"}}}
	svc := NewService(store)
	result, err := svc.List(context.Background(), ListInput{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Limit != constants.DefaultListLimit {
		t.Fatalf("limit = %d", result.Limit)
	}
	if len(result.Notes) != 1 {
		t.Fatalf("notes = %d", len(result.Notes))
	}
}

func TestListRejectsBadLimit(t *testing.T) {
	svc := NewService(&fakeStore{})
	_, err := svc.List(context.Background(), ListInput{Limit: constants.MaxListLimit + 1})
	if !errors.Is(err, errs.ErrInvalidLimit) {
		t.Fatalf("got %v, want %v", err, errs.ErrInvalidLimit)
	}
}
