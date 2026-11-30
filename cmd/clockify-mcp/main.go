package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/wimwenigerkind/clockify-mcp/internal/clockify"
	"github.com/wimwenigerkind/clockify-mcp/internal/config"
	"github.com/wimwenigerkind/clockify-mcp/internal/tools"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "clockify-mcp:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := config.Logger(cfg.LogLevel)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	server := mcp.NewServer(&mcp.Implementation{Name: "clockify-server", Version: version}, nil)
	tools.Register(server, clockify.New(cfg.APIKey, cfg.APIBaseURL, cfg.ReportsBaseURL))

	log.Info("clockify mcp server running on stdio")
	return server.Run(ctx, &mcp.StdioTransport{})
}
