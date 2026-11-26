package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/bridge"
)

type writeCloser struct{ io.Writer }

func (writeCloser) Close() error { return nil }

func runMCP(args []string, in io.ReadCloser, out, stderr io.Writer) int {
	fs := flag.NewFlagSet("ometsuke mcp-stdio", flag.ContinueOnError)
	fs.SetOutput(stderr)
	server := fs.String("server", "http://127.0.0.1:7070/mcp", "loopback MCP endpoint")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "mcp-stdio accepts only the -server option")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := bridge.Run(ctx, *server, in, writeCloser{out}); err != nil {
		fmt.Fprintln(stderr, err)
		if errors.Is(err, bridge.ErrEndpoint) {
			return 2
		}
		return 1
	}
	return 0
}
