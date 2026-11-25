// Command ometsuke serves the Ometsuke ledger and its HTTP API.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/egeominotti/ometsuke/internal/bootstrap"
)

// version is set at release time with -ldflags "-X main.version=<tag>".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

// run is main without the process globals; it returns the exit status.
func run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	for _, a := range args {
		if a == "-version" || a == "--version" {
			fmt.Fprintf(stdout, "ometsuke %s\n", version)
			return 0
		}
	}
	cfg, err := bootstrap.ParseConfig(args, getenv)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(stderr, err)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "ometsuke: %v\n", err)
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(slog.NewTextHandler(stderr, nil))
	if err := bootstrap.Run(ctx, cfg, log); err != nil {
		log.Error("ometsuke stopped", "err", err)
		return 1
	}
	return 0
}
