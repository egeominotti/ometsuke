// Command faketetragon serves the fake Tetragon of tetragontest on a Unix
// socket, with the lab's GetInfo capture, and Tetragon's metrics from the
// lab's capture on a loopback port, for the console's end-to-end tests
// (web/e2e), which cannot start a Go fake themselves. It prints one JSON
// line, {"socket": "unix://…", "metrics": "http://127.0.0.1:…/metrics"},
// once both answer, and serves until it is interrupted or its standard
// input closes. Run it from inside the module: the capture is read from
// the working tree.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
	"github.com/egeominotti/ometsuke/internal/integration/policytest"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "faketetragon:", err)
		os.Exit(1)
	}
}

func run() error {
	socket := flag.String("socket", "", "the Unix socket to serve on, an absolute path")
	recording := flag.String("recording", "", "Tetragon's JSON export every stream sends first")
	capture := flag.String("metrics", "", "the metrics capture to serve")
	policies := flag.String("policies-dir", "", "directory of monitored YAML policy fixtures")
	flag.Parse()
	if *socket == "" || *capture == "" {
		return errors.New("-socket and -metrics are required")
	}
	body, err := os.ReadFile(*capture)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin) // the parent went away
		stop()
	}()
	srv, err := tetragontest.Serve(ctx, *socket, tetragontest.Options{Recording: *recording, PolicySchema: policytest.Schema(), PoliciesDir: *policies})
	if err != nil {
		return err
	}
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, syscall.SIGUSR1)
	defer signal.Stop(interrupts)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-interrupts:
				srv.Break()
			}
		}
	}()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		srv.Stop()
		return err
	}
	metrics := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = w.Write(body)
	})}
	go func() { _ = metrics.Serve(ln) }()
	line, _ := json.Marshal(map[string]string{"socket": srv.Addr(), "metrics": "http://" + ln.Addr().String() + "/metrics"})
	fmt.Println(string(line))
	<-ctx.Done()
	_ = metrics.Close()
	srv.Stop()
	return nil
}
