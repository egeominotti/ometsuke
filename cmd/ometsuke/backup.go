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
	"time"

	"github.com/egeominotti/ometsuke/internal/bootstrap"
)

func runBackupLedger(args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet("backup-ledger", flag.ContinueOnError)
	f.SetOutput(stderr)
	data := f.String("data", "", "source Ometsuke data directory")
	out := f.String("out", "", "new SQLite snapshot file")
	timeout := f.Duration("timeout", 5*time.Minute, "maximum backup duration")
	if err := f.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	if f.NArg() != 0 || *data == "" || *out == "" || *timeout <= 0 {
		f.Usage()
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	if err := bootstrap.BackupLedger(ctx, *data, *out); err != nil {
		fmt.Fprintln(stderr, "backup-ledger:", err)
		return 1
	}
	fmt.Fprintln(stdout, "Verified ledger snapshot written to", *out)
	return 0
}
