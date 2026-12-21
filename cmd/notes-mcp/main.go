package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sandilya/notes-mcp/internal/config"
	"github.com/sandilya/notes-mcp/internal/constants"
	"github.com/sandilya/notes-mcp/internal/errs"
	"github.com/sandilya/notes-mcp/internal/lifecycle"
	"github.com/sandilya/notes-mcp/internal/mcpserver"
	"github.com/sandilya/notes-mcp/internal/notes"
	"github.com/sandilya/notes-mcp/internal/store/postgres"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return serve(false)
	}

	switch args[0] {
	case constants.CommandServe:
		return runServe(args[1:])
	case constants.CommandStart:
		return runStart()
	case constants.CommandStop:
		return runStop()
	case constants.CommandMigrate:
		return runMigrate()
	default:
		return errs.UnknownCommand(args[0])
	}
}

func runServe(args []string) error {
	fs := flag.NewFlagSet(constants.CommandServe, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	httpMode := fs.Bool(constants.FlagHTTP, false, constants.FlagHTTPUsage)
	if err := fs.Parse(args); err != nil {
		return errs.Usage(err.Error())
	}
	return serve(*httpMode)
}

func runStart() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := lifecycle.Start(cfg); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "started %s at %s\n", constants.ServerName, cfg.HTTPEndpoint())
	return nil
}

func runStop() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := lifecycle.Stop(cfg); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "stopped %s\n", constants.ServerName)
	return nil
}

func runMigrate() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), constants.ShutdownTimeout)
	defer cancel()
	if err := postgres.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "migrated database\n")
	return nil
}

func serve(httpMode bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := postgres.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}

	pgStore, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pgStore.Close()

	server := mcpserver.New(notes.NewService(pgStore), logger)
	if httpMode {
		return serveHTTP(ctx, cfg, server, logger)
	}
	return serveStdio(ctx, server, logger)
}

func serveStdio(ctx context.Context, server *mcpserver.Server, logger *slog.Logger) error {
	logger.Info("serving mcp over stdio", "name", constants.ServerName, "version", constants.ServerVersion)
	if err := server.MCP().Run(ctx, &mcp.StdioTransport{}); err != nil && ctx.Err() == nil {
		return err
	}
	return nil
}

func serveHTTP(ctx context.Context, cfg config.Config, server *mcpserver.Server, logger *slog.Logger) error {
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server.MCP()
	}, nil)

	mux := http.NewServeMux()
	mux.Handle(cfg.HTTPPath, handler)

	httpServer := &http.Server{
		Addr:    cfg.HTTPAddr(),
		Handler: mux,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("serving mcp over http", "endpoint", cfg.HTTPEndpoint())
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), constants.ShutdownTimeout)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return <-errCh
	case err := <-errCh:
		return err
	}
}
