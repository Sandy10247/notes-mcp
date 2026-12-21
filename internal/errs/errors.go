package errs

import (
	"errors"
	"fmt"
)

var (
	ErrNoteNotFound   = errors.New("note not found")
	ErrInvalidTitle   = errors.New("title must not be blank")
	ErrInvalidID      = errors.New("invalid note id")
	ErrEmptyUpdate    = errors.New("update requires title or body")
	ErrInvalidLimit   = errors.New("invalid list limit")
	ErrInvalidOffset  = errors.New("invalid list offset")
	ErrDatabase       = errors.New("database error")
	ErrConfig         = errors.New("invalid configuration")
	ErrAlreadyRunning = errors.New("mcp server is already running")
	ErrNotRunning     = errors.New("mcp server is not running")
	ErrUnknownCommand = errors.New("unknown command")
	ErrUsage          = errors.New("invalid usage")
	ErrMigrate        = errors.New("migration failed")
	ErrLifecycle      = errors.New("lifecycle error")
)

func NotFound(id string) error {
	return fmt.Errorf("%w: %s", ErrNoteNotFound, id)
}

func InvalidID(id string) error {
	return fmt.Errorf("%w: %s", ErrInvalidID, id)
}

func InvalidLimit(limit int) error {
	return fmt.Errorf("%w: %d", ErrInvalidLimit, limit)
}

func InvalidOffset(offset int) error {
	return fmt.Errorf("%w: %d", ErrInvalidOffset, offset)
}

func Database(err error) error {
	if err == nil {
		return ErrDatabase
	}
	return fmt.Errorf("%w: %w", ErrDatabase, err)
}

func Config(err error) error {
	if err == nil {
		return ErrConfig
	}
	return fmt.Errorf("%w: %w", ErrConfig, err)
}

func ConfigMessage(msg string) error {
	return fmt.Errorf("%w: %s", ErrConfig, msg)
}

func Migrate(err error) error {
	if err == nil {
		return ErrMigrate
	}
	return fmt.Errorf("%w: %w", ErrMigrate, err)
}

func Lifecycle(err error) error {
	if err == nil {
		return ErrLifecycle
	}
	return fmt.Errorf("%w: %w", ErrLifecycle, err)
}

func AlreadyRunning(pid int) error {
	return fmt.Errorf("%w: pid %d", ErrAlreadyRunning, pid)
}

func UnknownCommand(name string) error {
	return fmt.Errorf("%w: %s", ErrUnknownCommand, name)
}

func Usage(msg string) error {
	return fmt.Errorf("%w: %s", ErrUsage, msg)
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrNoteNotFound)
}
