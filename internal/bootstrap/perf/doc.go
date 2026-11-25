// Package perf holds the end-to-end benchmarks of the ledger core: ingest of
// a recording into SQLite, and the API's read operations on a large ledger.
// It has no code of its own; run it with
//
//	go test -run '^$' -bench . ./internal/bootstrap/perf/
//
// OMETSUKE_BENCH_RECORDING adds a recording of your own, such as a full real
// export, to the ingest benchmark.
package perf
