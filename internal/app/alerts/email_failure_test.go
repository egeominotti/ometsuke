package alerts

import (
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestOperatorClosesUnacceptedEmailWithoutResending(t *testing.T) {
	for _, setting := range []string{"active", "disabled", "rotated"} {
		t.Run(setting, func(t *testing.T) {
			ctx := t.Context()
			s, id, revision := emailFixture(t)
			s.SetChannelSender(&porttest.ChannelSender{Errors: map[alert.Channel]error{alert.Email: errors.New("lost reply")}})
			if did, err := s.deliverChannel(ctx, alert.Email); !did || err != nil {
				t.Fatalf("expected an attempted handoff: %v", err)
			}
			checkEmail(t, s, alert.Uncertain, 1)
			if setting != "active" {
				change := ChannelUpdate{ExpectedRevision: &revision}
				if setting == "rotated" {
					change.Enabled, change.To = true, new("replacement@example.test")
				}
				cfg, err := s.ConfigureChannel(ctx, alert.Email, change)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.ResolveEmail(ctx, id, 1, revision, "failed"); !errors.Is(err, errs.ErrConflict) {
					t.Fatalf("accepted obsolete settings revision: %v", err)
				}
				revision = cfg.Revision
			}
			if err := s.ResolveEmail(ctx, id, 2, revision, "failed"); !errors.Is(err, errs.ErrConflict) {
				t.Fatalf("accepted a different attempt count: %v", err)
			}
			if err := s.ResolveEmail(ctx, id, 1, revision, "failed"); err != nil {
				t.Fatal(err)
			}
			d := checkEmail(t, s, alert.Failed, 1)
			if !d.NextAttempt.IsZero() || d.AttemptRevision != "" {
				t.Fatalf("failed receipt retained a schedule or a handoff: %+v", d)
			}
			if err := s.ResolveEmail(ctx, id, 1, revision, "retry"); !errors.Is(err, errs.ErrConflict) {
				t.Fatalf("reopened terminal failure: %v", err)
			}
			if did, err := s.deliverChannel(ctx, alert.Email); did || err != nil {
				t.Fatalf("terminal receipt returned to the worker: attempted=%v, err=%v", did, err)
			}
		})
	}
}
