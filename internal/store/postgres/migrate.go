package postgres

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sandilya/notes-mcp/internal/constants"
	"github.com/sandilya/notes-mcp/internal/errs"
	"github.com/sandilya/notes-mcp/migrations"
)

func EnsureDatabase(ctx context.Context, databaseURL string) error {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return errs.Config(err)
	}

	dbName := cfg.ConnConfig.Database
	if dbName == "" {
		return errs.ConfigMessage(constants.EnvDatabaseURL)
	}

	adminCfg := cfg.ConnConfig.Copy()
	adminCfg.Database = constants.AdminDatabaseName

	conn, err := pgx.ConnectConfig(ctx, adminCfg)
	if err != nil {
		return errs.Database(err)
	}
	defer conn.Close(ctx)

	var exists int
	err = conn.QueryRow(ctx, constants.SQLDatabaseExists, dbName).Scan(&exists)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return errs.Database(err)
	}

	_, err = conn.Exec(ctx, fmt.Sprintf("%s %s", constants.SQLCreateDatabase, pgx.Identifier{dbName}.Sanitize()))
	if err != nil {
		return errs.Database(err)
	}
	return nil
}

func Migrate(ctx context.Context, databaseURL string) error {
	if err := EnsureDatabase(ctx, databaseURL); err != nil {
		return errs.Migrate(err)
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return errs.Migrate(errs.Database(err))
	}
	defer pool.Close()

	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		return errs.Migrate(err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		sqlBytes, err := migrations.FS.ReadFile(name)
		if err != nil {
			return errs.Migrate(err)
		}
		if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
			return errs.Migrate(errs.Database(err))
		}
	}
	return nil
}
