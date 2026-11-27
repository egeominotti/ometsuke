package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/egeominotti/ometsuke/internal/bootstrap"
)

func runLocalEgress(name string, args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet(name, flag.ContinueOnError)
	f.SetOutput(stderr)
	data := f.String("data", "", "data directory of the Ometsuke instance that owns the rules")
	target := f.String("target", "", "full workload key shown in Protection")
	prepare := name == "egress-prepare"
	var generation string
	if !prepare {
		f.StringVar(&generation, "generation", "", "exact workload generation shown in Protection")
	}
	if err := f.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	if f.NArg() != 0 || *data == "" || *target == "" || (!prepare && generation == "") {
		f.Usage()
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	mode, err := bootstrap.LocalEgress(ctx, prepare, *data, *target, generation)
	switch mode {
	case "observe":
		fmt.Fprintln(stdout, "Verified restoration of outbound TCP observation for", *target)
	case "inactive":
		fmt.Fprintln(stdout, "Verified removal of owned outbound TCP controls for", *target)
	}
	if err != nil {
		fmt.Fprintln(stderr, name+":", err)
		return 1
	}
	return 0
}
