package main

import (
	"context"
	"encoding/json"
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

func runVerifyAudit(args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet("verify-audit", flag.ContinueOnError)
	f.SetOutput(stderr)
	data := f.String("data", "", "Ometsuke data directory containing ometsuke.db")
	asJSON := f.Bool("json", false, "emit JSON verification report")
	if err := f.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	if f.NArg() != 0 || *data == "" {
		f.Usage()
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	rep, err := bootstrap.VerifyAudit(ctx, *data)
	if err != nil {
		fmt.Fprintln(stderr, "verify-audit:", err)
		return 1
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
	} else {
		status := "VALID"
		if !rep.Valid {
			status = "TAMPERED"
		}
		fmt.Fprintf(stdout, "audit-chain: %s (%s)\n", status, rep.Reason)
	}
	if !rep.Valid {
		return 1
	}
	return 0
}

func runPruneLedger(args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet("prune-ledger", flag.ContinueOnError)
	f.SetOutput(stderr)
	data := f.String("data", "", "Ometsuke data directory containing ometsuke.db")
	older := f.Duration("older-than", 30*24*time.Hour, "delete ledger entries older than this duration (e.g. 720h)")
	archive := f.String("archive", "", "optional 0600 .ndjson.gz archive path written before pruning")
	if err := f.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	if f.NArg() != 0 || *data == "" || *older <= 0 {
		f.Usage()
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	res, err := bootstrap.PruneLedger(ctx, *data, *older, *archive)
	if err != nil {
		fmt.Fprintln(stderr, "prune-ledger:", err)
		return 1
	}
	fmt.Fprintf(stdout, "Pruned %d ledger entries older than %s (archived %d)\n",
		res.DeletedCount, res.Cutoff.Format(time.RFC3339), res.ArchivedCount)
	return 0
}
