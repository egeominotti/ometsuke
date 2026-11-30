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
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	"github.com/egeominotti/ometsuke/internal/bootstrap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

func runAgent(args []string, getenv func(string) string, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "enroll" {
		return runAgentEnroll(args[1:], getenv, stderr)
	}
	fs := flag.NewFlagSet("ometsuke agent", flag.ContinueOnError)
	fs.SetOutput(stderr)
	hubURL := fs.String("hub", getenv("OMETSUKE_HUB_URL"), "Ometsuke hub base URL (OMETSUKE_HUB_URL)")
	credsPath := fs.String("credentials", getenv("OMETSUKE_AGENT_CREDENTIALS"), "Post-Quantum 0600 credentials.json path")
	hubCA := fs.String("hub-ca", getenv("OMETSUKE_HUB_CA"), "optional PEM CA bundle for hub TLS 1.3 verification")
	insecureHTTP := fs.Bool("insecure-allow-http", false, "allow plain http:// for non-loopback hub (closed lab VPN only)")
	nodeID := fs.String("node-id", getenv("OMETSUKE_NODE_ID"), "unique node ID (OMETSUKE_NODE_ID)")
	cluster := fs.String("cluster", getenv("OMETSUKE_CLUSTER"), "optional cluster name (OMETSUKE_CLUSTER)")
	tetragonSock := fs.String("tetragon", getenv("OMETSUKE_TETRAGON"), "live Tetragon socket unix:///... (OMETSUKE_TETRAGON)")
	dockerSock := fs.String("docker", getenv("OMETSUKE_DOCKER"), "optional Docker socket for sealed container actions")
	criSock := fs.String("cri", getenv("OMETSUKE_CRI"), "optional CRI socket fallback for sealed container pause")
	replayPath := fs.String("replay", getenv("OMETSUKE_REPLAY"), "optional Tetragon JSONL recording to forward (OMETSUKE_REPLAY)")
	filter := fs.String("tetragon-filter", getenv("OMETSUKE_TETRAGON_FILTER"), "optional Tetragon CEL filter")
	allowActions := fs.Bool("allow-remote-actions", false, "opt-in: allow hub-sealed kill-process/pause-container/isolate-container RPC actions")
	interval := fs.Duration("heartbeat", 20*time.Second, "heartbeat interval")
	deadmanTimeout := fs.Duration("deadman-timeout", 60*time.Second, "auto-rollback grace timeout for newly enforced policies if hub heartbeat fails")
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil || fs.NArg() != 0 {
		if err == nil {
			fmt.Fprintf(stderr, "ometsuke agent: unexpected arguments: %v\n", fs.Args())
		}
		return 2
	}
	hostname, _ := os.Hostname()
	if *nodeID == "" && *credsPath == "" {
		*nodeID = hostname
	}
	log := slog.New(slog.NewTextHandler(stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := bootstrap.RunAgent(ctx, bootstrap.AgentConfig{
		HubURL:             *hubURL,
		Token:              getenv("OMETSUKE_FLEET_TOKEN"),
		CredentialsPath:    *credsPath,
		HubCAPath:          *hubCA,
		InsecureAllowHTTP:  *insecureHTTP,
		NodeID:             domainfleet.NodeID(*nodeID),
		Hostname:           hostname,
		Cluster:            *cluster,
		Tetragon:           *tetragonSock,
		Docker:             *dockerSock,
		CRI:                *criSock,
		Replay:             *replayPath,
		Filter:             *filter,
		AllowRemoteActions: *allowActions,
		Heartbeat:          *interval,
		DeadManTimeout:     *deadmanTimeout,
	}, log)
	if err != nil {
		fmt.Fprintf(stderr, "ometsuke agent: %v\n", err)
		return 1
	}
	return 0
}

func runAgentEnroll(args []string, getenv func(string) string, stderr io.Writer) int {
	fs := flag.NewFlagSet("ometsuke agent enroll", flag.ContinueOnError)
	fs.SetOutput(stderr)
	hubURL := fs.String("hub", getenv("OMETSUKE_HUB_URL"), "Ometsuke hub base URL")
	token := fs.String("token", getenv("OMETSUKE_ENROLL_TOKEN"), "Enrollment token minted by hub")
	nodeID := fs.String("node-id", getenv("OMETSUKE_NODE_ID"), "Unique node ID (defaults to hostname)")
	cluster := fs.String("cluster", getenv("OMETSUKE_CLUSTER"), "Optional cluster label")
	credsPath := fs.String("credentials", "/var/lib/ometsuke-agent/credentials.json", "Destination path for 0600 PQ credentials file")
	hubCA := fs.String("hub-ca", getenv("OMETSUKE_HUB_CA"), "Optional PEM CA certificate for hub TLS 1.3")
	insecureHTTP := fs.Bool("insecure-allow-http", false, "Allow plain http:// for non-loopback lab hubs")
	allowActions := fs.Bool("allow-remote-actions", false, "Opt-in: record remote action capability on this node")
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil || fs.NArg() != 0 {
		if err == nil {
			fmt.Fprintf(stderr, "ometsuke agent enroll: unexpected arguments: %v\n", fs.Args())
		}
		return 2
	}
	hostname, _ := os.Hostname()
	if *nodeID == "" {
		*nodeID = hostname
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cf, err := bootstrap.EnrollAgent(ctx, fleetagent.EnrollConfig{
		HubURL:             *hubURL,
		EnrollmentToken:    *token,
		NodeID:             domainfleet.NodeID(*nodeID),
		Hostname:           hostname,
		Cluster:            *cluster,
		AgentVersion:       version,
		AllowRemoteActions: *allowActions,
		CredentialsPath:    *credsPath,
		HubCAPath:          *hubCA,
		InsecureAllowHTTP:  *insecureHTTP,
	})
	if err != nil {
		fmt.Fprintf(stderr, "ometsuke agent enroll: %v\n", err)
		return 1
	}
	fmt.Fprintf(stderr, "enrolled node %q (%s + %s) -> %s\n", cf.NodeID, cf.CryptoSuite, cf.HPKESuite, *credsPath)
	return 0
}
