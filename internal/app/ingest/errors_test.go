package ingest_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestIngestMarksAStoreFailure(t *testing.T) {
	store := porttest.NewFailingStore(porttest.NewStore())
	store.FailAdds(errBoom)
	svc := ingest.New(porttest.Source(trio(t)...), &porttest.Containers{}, store, &porttest.Recorder{}, ingest.Config{}, nil)
	err := svc.Run(context.Background())
	if !errors.Is(err, errBoom) || !errors.Is(err, ingest.ErrStore) || errors.Is(err, ingest.ErrSource) {
		t.Fatalf("Run = %v, want errBoom marked as the store's", err)
	}
	if !strings.HasPrefix(err.Error(), "ingest: store batch: ") {
		t.Errorf("Run = %q, want the store batch sentence", err)
	}
}
