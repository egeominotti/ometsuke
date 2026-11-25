package porttest

import (
	"context"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// FailingStore is a port.UnitOfWork whose EntryRepository.Add fails with
// the error FailAdds set, as a full disk would; everything else is the
// store it wraps. It is safe for concurrent use.
type FailingStore struct {
	port.UnitOfWork

	mu  sync.Mutex
	err error
}

// NewFailingStore wraps u; Add fails only once FailAdds is given an error.
func NewFailingStore(u port.UnitOfWork) *FailingStore { return &FailingStore{UnitOfWork: u} }

// FailAdds makes every Add from now on fail with err; nil lets them pass.
func (f *FailingStore) FailAdds(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

func (f *FailingStore) addErr() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.err
}

func (f *FailingStore) Do(ctx context.Context, fn func(port.Repos) error) error {
	return f.UnitOfWork.Do(ctx, func(r port.Repos) error { return fn(failingRepos{Repos: r, f: f}) })
}

func (f *FailingStore) Read(ctx context.Context, fn func(port.Repos) error) error {
	return f.UnitOfWork.Read(ctx, func(r port.Repos) error { return fn(failingRepos{Repos: r, f: f}) })
}

type failingRepos struct {
	port.Repos
	f *FailingStore
}

func (r failingRepos) Entries() port.EntryRepository {
	return failingEntries{EntryRepository: r.Repos.Entries(), f: r.f}
}

type failingEntries struct {
	port.EntryRepository
	f *FailingStore
}

func (e failingEntries) Add(ctx context.Context, en ledger.Entry) (bool, error) {
	if err := e.f.addErr(); err != nil {
		return false, err
	}
	return e.EntryRepository.Add(ctx, en)
}
