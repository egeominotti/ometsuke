package sqlite

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/audits"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

type pausedExport struct {
	bytes.Buffer
	ready   chan struct{}
	resume  <-chan struct{}
	started sync.Once
}

func (p *pausedExport) Write(b []byte) (int, error) {
	p.started.Do(func() { close(p.ready); <-p.resume })
	return p.Buffer.Write(b)
}

func TestPausedAuditExportsLeaveReadersAvailable(t *testing.T) {
	s := openInternal(t)
	service := audits.New(s)
	ctx := t.Context()
	at := time.Unix(-60, 0).UTC()
	appendRecords := func(n int, at time.Time) {
		t.Helper()
		err := s.Do(ctx, func(r port.Repos) error {
			for range n {
				if _, err := r.Audit().Append(ctx, audit.ByOmetsuke(at, audit.ActConnect, "socket", "", "test")); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	const records = 521
	appendRecords(records, at)

	resume := make(chan struct{})
	outputs := make([]*pausedExport, readConns)
	errs := make(chan error, len(outputs))
	var group sync.WaitGroup
	release := sync.OnceFunc(func() { close(resume); group.Wait() })
	defer release()
	for i := range outputs {
		out := &pausedExport{ready: make(chan struct{}), resume: resume}
		outputs[i] = out
		group.Go(func() { errs <- service.Export(ctx, out) })
	}
	for _, out := range outputs {
		select {
		case <-out.ready:
		case <-time.After(5 * time.Second):
			t.Fatal("an export never reached its destination")
		}
	}
	appendRecords(1, at.Add(-time.Hour))
	appendRecords(1, at.Add(time.Hour))
	read, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	rows, err := service.Rows(read, 1)
	if err != nil || len(rows) != 1 || rows[0].ID != records+2 {
		t.Fatalf("reading the live audit log while the exports are paused: rows=%v, err=%v", rows, err)
	}
	release()
	for _, out := range outputs {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
		dec := json.NewDecoder(&out.Buffer)
		var row struct{ ID int }
		for want := 1; want <= records; want++ {
			if err := dec.Decode(&row); err != nil || row.ID != want {
				t.Fatalf("export row %d: got %d, err=%v", want, row.ID, err)
			}
		}
		if err := dec.Decode(&row); err != io.EOF {
			t.Fatalf("export changed after it started: next row %d, err=%v", row.ID, err)
		}
	}
}
