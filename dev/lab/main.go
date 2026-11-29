// Command lab runs Ometsuke and its isolated development dependencies.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/egeominotti/ometsuke/internal/bootstrap"
)

const (
	state     = "/lab-data/state"
	linkPath  = state + "/operator.url"
	socketDir = "/lab-data/sockets/"
	localAPI  = "http://127.0.0.1:7070"
	mockAddr  = "127.0.0.1:18880"
	mockURL   = "http://" + mockAddr
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	if err := run(ctx, os.Args[1:]); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: /lab simulator | ingress | console | fleet-sim | init | link | emit | inbox | smoke | simulate-all | ready | ingress-ready | connected")
	}
	switch args[0] {
	case "simulator":
		return simulate(ctx)
	case "ingress":
		return serveIngress(ctx)
	case "console":
		cfg, err := bootstrap.ParseConfig([]string{
			"-data", state, "-operator-link", "file", "-operator", "Dev operator", "-mcp", "-metrics-expose",
			"-tetragon", "unix://" + socketDir + "tetragon.sock", "-tetragon-metrics", mockURL + "/metrics",
			"-docker", "unix://" + socketDir + "docker.sock",
		}, os.Getenv, bootstrap.ReadLocalFile, func() string { return "Dev operator" })
		if err != nil {
			return err
		}
		cfg.Demo, cfg.DevelopmentTelegramLoopback, cfg.BuildVersion = true, mockURL, "compose-dev"
		return bootstrap.Run(ctx, cfg, slog.Default(), nil)
	case "fleet-sim":
		return runFleetSimulator(ctx)
	case "simulate-all":
		return simulateAll(ctx)
	case "link":
		token, err := operatorToken()
		if err != nil {
			return err
		}
		port, err := strconv.ParseUint(os.Getenv("OMETSUKE_DEV_PORT"), 10, 16)
		if err != nil || port == 0 {
			return errors.New("invalid OMETSUKE_DEV_PORT")
		}
		fmt.Printf("http://127.0.0.1:%d/__dev/open#k=%s\n", port, token)
		return nil
	case "ready":
		return exchange(ctx, "GET", mockURL+"/ready", nil, nil, "")
	case "ingress-ready":
		return exchange(ctx, "HEAD", "http://127.0.0.1"+ingressAddr+"/__dev/open", nil, nil, "")
	case "connected":
		return connected(ctx)
	case "init":
		return initialize(ctx)
	case "inbox":
		var entries []inboxEntry
		if err := exchange(ctx, "GET", mockURL+"/inbox", nil, &entries, ""); err != nil {
			return err
		}
		return writeJSON(os.Stdout, entries)
	case "emit":
		var emitted emission
		if err := exchange(ctx, "POST", mockURL+"/emit", nil, &emitted, ""); err != nil {
			return err
		}
		return writeJSON(os.Stdout, emitted)
	case "smoke":
		return smoke(ctx)
	default:
		return errors.New("unknown lab command")
	}
}
