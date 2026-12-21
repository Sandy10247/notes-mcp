package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sandilya/notes-mcp/internal/errs"
	"github.com/sandilya/notes-mcp/internal/notes"
)

type Store struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, errs.Database(err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errs.Database(err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}

func (s *Store) Create(ctx context.Context, title, body string) (notes.Note, error) {
	note, err := scanNote(s.pool.QueryRow(ctx, insertNoteSQL, title, body))
	if err != nil {
		return notes.Note{}, errs.Database(err)
	}
	return note, nil
}

func (s *Store) Update(ctx context.Context, id string, title, body *string) (notes.Note, error) {
	note, err := scanNote(s.pool.QueryRow(ctx, updateNoteSQL, id, title, body))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return notes.Note{}, errs.NotFound(id)
		}
		return notes.Note{}, errs.Database(err)
	}
	return note, nil
}

func (s *Store) List(ctx context.Context, limit, offset int) ([]notes.Note, error) {
	rows, err := s.pool.Query(ctx, listNotesSQL, limit, offset)
	if err != nil {
		return nil, errs.Database(err)
	}
	defer rows.Close()

	items := make([]notes.Note, 0)
	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, errs.Database(err)
		}
		items = append(items, note)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Database(err)
	}
	return items, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanNote(row scanner) (notes.Note, error) {
	var note notes.Note
	err := row.Scan(&note.ID, &note.Title, &note.Body, &note.CreatedAt, &note.UpdatedAt)
	return note, err
}
