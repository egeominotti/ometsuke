package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/egeominotti/ometsuke/internal/bootstrap"
	"github.com/egeominotti/ometsuke/testdata/recordings"
)

// runDemo keeps the bundled example, its database and any operator seals in
// one temporary directory. Normal shutdown removes only that directory.
func runDemo(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("ometsuke demo", flag.ContinueOnError)
	fs.SetOutput(stderr)
	listen := fs.String("listen", "127.0.0.1:0", "loopback address for the temporary demo")
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil || fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	if err := bootstrap.ValidateListen(*listen); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	dir, err := os.MkdirTemp("", "ometsuke-demo-")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	const example = "checkout-attack.jsonl"
	for _, name := range []string{example, example + ".containers.json"} {
		data, err := recordings.Demo.ReadFile(name)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name), data, 0o600)
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	flags := []string{"-listen", *listen, "-data", filepath.Join(dir, "ledger"), "-replay", filepath.Join(dir, example), "-docker", "off"}
	// Demo must also work on a configured live host. Never import that host's
	// source, service credentials, budget, or configuration file.
	cfg, err := bootstrap.ParseConfig(flags, func(string) string { return "" }, bootstrap.ReadLocalFile, func() string { return "Demo operator" })
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	cfg.Demo = true
	fmt.Fprintln(stderr, "Demo: 11 recorded events in a temporary ledger. Press Ctrl-C to close it.")
	return serve(cfg, stderr)
}
