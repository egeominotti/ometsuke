package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/egressjournal"
	"github.com/egeominotti/ometsuke/internal/adapter/egresskernel"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/adapter/workload"
	"github.com/egeominotti/ometsuke/internal/app/egresscontrol"
	"github.com/egeominotti/ometsuke/internal/app/port"
)

func egressOwner(path string) (string, error) {
	if path == "" {
		return "", errors.New("supply the Ometsuke data directory used to activate the workload control")
	}
	p, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
}

func egressSource(cfg Config) apitypes.EgressDataSource {
	if cfg.Demo {
		return apitypes.EgressDataSourceDemo
	}
	if cfg.Replay != "" {
		return apitypes.EgressDataSourceReplay
	}
	return apitypes.EgressDataSourceLive
}

func wireEgress(cfg Config, store port.UnitOfWork) (*egresscontrol.Service, error) {
	if cfg.Demo || cfg.Replay != "" || runtime.GOOS != "linux" {
		return egresscontrol.New(nil, nil, store, cfg.Operator), nil
	}
	owner, err := egressOwner(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	targets := workload.New(cfg.Docker, owner, exe)
	k := egresskernel.New(owner)
	k.Verify = targets.Verify
	k.Resolve = targets.Resolve
	return egresscontrol.New(targets, k, store, cfg.Operator), nil
}

// LocalEgress recovers an owned kernel binding without using an HTTP server.
func LocalEgress(ctx context.Context, prepare bool, data, key, generation string) (string, error) {
	if !workload.ValidKey(key) {
		return "", errors.New("supply a full Docker container ID with docker: or a unit name with systemd:")
	}
	if prepare && !strings.HasPrefix(key, "systemd:") {
		return "", errors.New("the invocation guard requires a systemd service")
	}
	if !prepare && generation == "" {
		return "", errors.New("supply the reviewed workload generation")
	}
	owner, err := egressOwner(data)
	// Offline recovery can still identify its kernel objects by the original
	// canonical path while the database volume is unmounted.
	if errors.Is(err, os.ErrNotExist) && filepath.IsAbs(data) {
		owner, err = filepath.Clean(data), nil
	}
	if err != nil {
		return "", err
	}
	if err := workload.CheckRecoveryHost(); err != nil {
		return "", err
	}
	k := egresskernel.New(owner)
	if prepare {
		return "", k.Prepare(ctx, key)
	}
	journal := egressjournal.New(owner)
	receipt, intentErr := journal.Begin(key, generation)
	status, restoreErr := k.RecoverStatus(ctx, key, generation)
	mode := "unverified"
	if restoreErr == nil {
		mode = status.Mode
	}
	resultErr := journal.Finish(receipt, mode)
	return mode, errors.Join(restoreErr, intentErr, resultErr)
}

func runEgressJournal(ctx context.Context, cfg Config, service *egresscontrol.Service) {
	if cfg.Demo || runtime.GOOS != "linux" || cfg.Replay != "" || os.Geteuid() != 0 {
		return
	}
	owner, err := egressOwner(cfg.DataDir)
	if err != nil {
		slog.Error("locating local egress recovery receipts", "err", err)
		return
	}
	egressjournal.New(owner).Run(ctx, service.ImportRecovery)
}
