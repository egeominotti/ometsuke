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
	"os/user"
	"syscall"

	"github.com/egeominotti/ometsuke/internal/bootstrap"
)

// version is set at release time with -ldflags "-X main.version=<tag>".
var version = "dev"

// fallbackOperator names the operator when the account has no name.
const fallbackOperator = "Operator"

func main() {
	account := func() string {
		return operatorAccount(func() (string, error) {
			u, err := user.Current()
			if err != nil {
				return "", err
			}
			return u.Username, nil
		})
	}
	os.Exit(run(os.Args[1:], os.Getenv, bootstrap.ReadLocalFile, account, os.Stdout, os.Stderr))
}

// operatorAccount is the name of the account that runs Ometsuke, or
// fallbackOperator when current fails or answers no name.
func operatorAccount(current func() (string, error)) string {
	name, err := current()
	if err != nil || name == "" {
		return fallbackOperator
	}
	return name
}

// run is main without the process globals; it returns the exit status.
func run(args []string, getenv func(string) string, read bootstrap.FileReader, account func() string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "backup-ledger" {
		return runBackupLedger(args[1:], stdout, stderr)
	}
	if len(args) > 0 && (args[0] == "egress-restore" || args[0] == "egress-prepare") {
		return runLocalEgress(args[0], args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "demo" {
		return runDemo(args[1:], stderr)
	}
	if len(args) > 0 && args[0] == "mcp-stdio" {
		return runMCP(args[1:], os.Stdin, stdout, stderr)
	}
	if len(args) > 0 && args[0] == "agent" {
		return runAgent(args[1:], getenv, stderr)
	}
	if len(args) > 0 && args[0] == "benchmark" {
		return runBenchmark(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "verify-audit" {
		return runVerifyAudit(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "prune-ledger" {
		return runPruneLedger(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "standby-sync" {
		return runStandbySync(args[1:], getenv, stdout, stderr)
	}
	cfg, err := bootstrap.ParseConfig(args, getenv, read, account)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stderr, err) // the usage
		fmt.Fprintln(stderr, "\nRun ometsuke demo to open an isolated, recorded ledger.")
		fmt.Fprintln(stderr, "Run ometsuke backup-ledger -h for ledger snapshot options.")
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "ometsuke: %v\n", err)
		return 2
	}
	if cfg.Version {
		fmt.Fprintf(stdout, "ometsuke %s\n", version)
		return 0
	}

	return serve(cfg, stderr)
}

func serve(cfg bootstrap.Config, stderr io.Writer) int {
	cfg.BuildVersion = version
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(slog.NewTextHandler(stderr, nil))
	if err := bootstrap.Run(ctx, cfg, log, stderr); err != nil {
		log.Error("ometsuke stopped", "err", err)
		return 1
	}
	return 0
}
