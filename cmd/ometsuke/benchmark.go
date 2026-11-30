package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/bench"
)

func runBenchmark(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ometsuke benchmark", flag.ContinueOnError)
	fs.SetOutput(stderr)
	corpusPath := fs.String("corpus", "", "optional JSON file of labeled benchmark scenarios (defaults to built-in corpus)")
	threshold := fs.Float64("threshold", 0.85, "judge probability threshold")
	format := fs.String("format", "markdown", "output format: markdown or json")
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil || fs.NArg() != 0 {
		if err == nil {
			fmt.Fprintf(stderr, "ometsuke benchmark: unexpected arguments: %v\n", fs.Args())
		}
		return 2
	}
	corpus := bench.DefaultCorpus()
	if *corpusPath != "" {
		raw, err := os.ReadFile(*corpusPath)
		if err != nil {
			fmt.Fprintf(stderr, "ometsuke benchmark: %v\n", err)
			return 1
		}
		if err := json.Unmarshal(raw, &corpus); err != nil {
			fmt.Fprintf(stderr, "ometsuke benchmark: decode corpus: %v\n", err)
			return 1
		}
	}
	rep := bench.Evaluate(corpus, *threshold, time.Now())
	switch *format {
	case "json":
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
	case "markdown":
		fmt.Fprint(stdout, rep.Markdown())
	default:
		fmt.Fprintf(stderr, "ometsuke benchmark: unknown format %q (use markdown or json)\n", *format)
		return 2
	}
	return 0
}
