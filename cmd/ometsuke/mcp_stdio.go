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
	if err := bridgeStdio(ctx, *server, in, out); err != nil {
		fmt.Fprintln(stderr, err)
		if errors.Is(err, bridge.ErrEndpoint) {
			return 2
		}
		return 1
	}
	return 0
}

func bridgeStdio(ctx context.Context, server string, in io.ReadCloser, out io.Writer) error {
	// An inherited stdout can be in a blocking system call. Give the SDK
	// a pipe we can interrupt before it waits for in-flight replies to finish.
	reader, writer := io.Pipe()
	session, cancel := context.WithCancel(ctx)
	defer cancel()
	copied := make(chan error, 1)
	go func() {
		_, err := io.Copy(out, reader)
		reader.CloseWithError(err)
		if err != nil {
			cancel()
		}
		copied <- err
	}()
	stop := context.AfterFunc(ctx, func() { reader.CloseWithError(ctx.Err()) })
	defer stop()
	err := bridge.Run(session, server, in, writer)
	writer.Close()
	select {
	case copyErr := <-copied:
		return errors.Join(err, copyErr)
	case <-ctx.Done():
		// The CLI exits after the session closes, even if its client still
		// holds stdout open without reading the last bytes.
		return ctx.Err()
	}
}
