package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/egeominotti/ometsuke/internal/bootstrap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

func runAgent(args []string, getenv func(string) string, stderr io.Writer) int {
	fs := flag.NewFlagSet("ometsuke agent", flag.ContinueOnError)
	fs.SetOutput(stderr)
	hubURL := fs.String("hub", getenv("OMETSUKE_HUB_URL"), "Ometsuke hub base URL (OMETSUKE_HUB_URL)")
	nodeID := fs.String("node-id", getenv("OMETSUKE_NODE_ID"), "unique node ID (OMETSUKE_NODE_ID)")
	cluster := fs.String("cluster", getenv("OMETSUKE_CLUSTER"), "optional cluster name (OMETSUKE_CLUSTER)")
	tetragonSock := fs.String("tetragon", getenv("OMETSUKE_TETRAGON"), "live Tetragon socket unix:///... (OMETSUKE_TETRAGON)")
	replayPath := fs.String("replay", getenv("OMETSUKE_REPLAY"), "optional Tetragon JSONL recording to forward (OMETSUKE_REPLAY)")
	filter := fs.String("tetragon-filter", getenv("OMETSUKE_TETRAGON_FILTER"), "optional Tetragon CEL filter")
	interval := fs.Duration("heartbeat", 30*time.Second, "heartbeat interval")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	hostname, _ := os.Hostname()
	if *nodeID == "" {
		*nodeID = hostname
	}
	log := slog.New(slog.NewTextHandler(stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := bootstrap.RunAgent(ctx, bootstrap.AgentConfig{
		HubURL:    *hubURL,
		Token:     getenv("OMETSUKE_FLEET_TOKEN"),
		NodeID:    domainfleet.NodeID(*nodeID),
		Hostname:  hostname,
		Cluster:   *cluster,
		Tetragon:  *tetragonSock,
		Replay:    *replayPath,
		Filter:    *filter,
		Heartbeat: *interval,
	}, log)
	if err != nil {
		fmt.Fprintf(stderr, "ometsuke agent: %v\n", err)
		return 1
	}
	return 0
}
