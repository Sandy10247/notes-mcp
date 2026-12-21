package notes

import "context"

// Store persists notes. The notes service depends on this interface.
type Store interface {
	Create(ctx context.Context, title, body string) (Note, error)
	Update(ctx context.Context, id string, title, body *string) (Note, error)
	List(ctx context.Context, limit, offset int) ([]Note, error)
	Close()
}
