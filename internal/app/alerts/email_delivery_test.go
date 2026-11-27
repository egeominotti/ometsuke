package alerts

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type emailSender func(context.Context, func(context.Context) error) error

func (send emailSender) Send(ctx context.Context, _ alert.Destination, _ alert.Notification, mark func(context.Context) error) error {
	return send(ctx, mark)
}

func emailFixture(t *testing.T) (*Service, string, string) {
	t.Helper()
	ctx := t.Context()
	store := porttest.NewStore()
	s := New(store, nil, "operator", slog.Default())
	cfg, err := s.ConfigureChannel(ctx, alert.Email, ChannelUpdate{Enabled: true, SMTPHost: new("127.0.0.1"),
		SMTPPort: new(25), SMTPMode: new("loopback"), From: new("sender@example.test"), To: new("private@example.test")})
	if err != nil {
		t.Fatal(err)
	}
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "mail", Binary: "/tmp/synthetic", At: time.Now()})
	if err := store.Do(ctx, func(r port.Repos) error { return Observe(ctx, r, []ledger.Entry{e}, e.At) }); err != nil {
		t.Fatal(err)
	}
	v, err := s.Overview(ctx)
	if err != nil || len(v.Alerts) != 1 {
		t.Fatalf("missing email fixture: %v", err)
	}
	return s, v.Alerts[0].ID, cfg.Revision
}

func checkEmail(t *testing.T, s *Service, state alert.State, attempts int) alert.Receipt {
	t.Helper()
	v, err := s.Overview(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	d := v.Alerts[0].Deliveries[1]
	if d.Channel != alert.Email || d.State != state || d.Attempts != attempts {
		t.Fatalf("email %+v, want state %s and %d attempts", d, state, attempts)
	}
	return d
}

func TestEmailOutcomesDuringCancellation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mark     bool
		outcome  error
		state    alert.State
		attempts int
	}{
		{"interrupted content", false, context.Canceled, alert.Pending, 0},
		{"rejected after handoff", true, port.ErrEmailRejected, alert.Pending, 1},
		{"acknowledged before shutdown", true, nil, alert.Delivered, 1},
		{"reply interrupted", true, context.Canceled, alert.Uncertain, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, revision := emailFixture(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			s.SetChannelSender(emailSender(func(ctx context.Context, mark func(context.Context) error) error {
				if tc.mark {
					if err := mark(ctx); err != nil {
						return err
					}
				}
				cancel()
				return tc.outcome
			}))
			_, err := s.deliverChannel(ctx, alert.Email)
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			d := checkEmail(t, s, tc.state, tc.attempts)
			if tc.state == alert.Uncertain && (d.AttemptRevision != revision || !d.NextAttempt.IsZero()) {
				t.Fatal("interrupted handoff lost its destination revision or became due")
			}
			if tc.state == alert.Pending && tc.mark && !d.NextAttempt.After(time.Now()) {
				t.Fatal("lost backoff after explicit rejection")
			}
		})
	}
}

func TestEmailFailureBeforeHandoffRetriesAndUnknownReplyWaitsForOperator(t *testing.T) {
	s, id, revision := emailFixture(t)
	ctx := t.Context()
	now := time.Now().UTC()
	s.now = func() time.Time { return now }
	s.SetChannelSender(emailSender(func(context.Context, func(context.Context) error) error { return io.ErrUnexpectedEOF }))
	try := func(want bool) {
		t.Helper()
		if sent, err := s.deliverChannel(ctx, alert.Email); err != nil || sent != want {
			t.Fatalf("attempt made=%v, want %v, error %v", sent, want, err)
		}
	}
	try(true)
	if d := checkEmail(t, s, alert.Pending, 1); !d.NextAttempt.Equal(now.Add(time.Second)) {
		t.Fatal("lost retry schedule for incomplete DATA")
	}
	try(false)
	now = now.Add(time.Second)
	s.SetChannelSender(&porttest.ChannelSender{Errors: map[alert.Channel]error{alert.Email: errors.New("unknown relay outcome")}})
	try(true)
	try(false)
	checkEmail(t, s, alert.Uncertain, 2)
	if err := s.ResolveEmail(ctx, id, 2, revision, "unverified"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("invalid resolution: %v", err)
	}
	if err := s.ResolveEmail(ctx, id, 2, revision, "retry"); err != nil {
		t.Fatal(err)
	}
	try(true)
	if err := s.ResolveEmail(ctx, id, 2, revision, "delivered"); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("resolved a later uncertain attempt from a stale form: %v", err)
	}
	checkEmail(t, s, alert.Uncertain, 3)
	disabled, err := s.ConfigureChannel(ctx, alert.Email, ChannelUpdate{Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ResolveEmail(ctx, id, 3, disabled.Revision, "retry"); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("retry accepted for disabled destination: %v", err)
	}
	unattributed := New(s.store, nil, "", slog.Default())
	if err := unattributed.ResolveEmail(ctx, id, 3, disabled.Revision, "delivered"); err == nil {
		t.Fatal("resolution succeeded without its audit record")
	}
	checkEmail(t, s, alert.Uncertain, 3)
	if err := s.ResolveEmail(ctx, id, 3, disabled.Revision, "delivered"); err != nil {
		t.Fatal(err)
	}
	checkEmail(t, s, alert.Delivered, 3)
	err = s.store.Read(ctx, func(r port.Repos) error {
		rows, err := r.Audit().Newest(ctx, 20)
		if err != nil {
			return err
		}
		var resolutions []string
		for _, row := range rows {
			if row.Action == audit.ActAlertEmailResolve {
				if row.Actor != audit.Operator("operator") || row.Subject != id || strings.Contains(row.Reason+row.Detail, "@") {
					t.Fatalf("incorrect resolution attribution or disclosure: %+v", row)
				}
				resolutions = append(resolutions, row.Detail)
			}
		}
		if len(resolutions) != 2 || resolutions[0] != "delivered" || resolutions[1] != "retry" {
			t.Fatalf("accepted resolutions not audited exactly once: %+v", resolutions)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestResolutionWaitsForInFlightEmail(t *testing.T) {
	s, id, revision := emailFixture(t)
	marked, release := make(chan struct{}), make(chan struct{})
	s.SetChannelSender(emailSender(func(ctx context.Context, mark func(context.Context) error) error {
		if err := mark(ctx); err != nil {
			return err
		}
		close(marked)
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}))
	sendCtx, stop := context.WithTimeout(t.Context(), 3*time.Second)
	defer stop()
	done := make(chan error, 1)
	go func() { _, err := s.deliverChannel(sendCtx, alert.Email); done <- err }()
	select {
	case <-marked:
	case err := <-done:
		t.Fatalf("send ended before handoff: %v", err)
	}
	edit, cancel := context.WithTimeout(t.Context(), 25*time.Millisecond)
	defer cancel()
	err := s.ResolveEmail(edit, id, 1, revision, "retry")
	close(release)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("operator changed an in-flight handoff: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	checkEmail(t, s, alert.Delivered, 1)
}

func TestEmailHandoffPersistenceFailureKeepsAttemptDue(t *testing.T) {
	s, _, _ := emailFixture(t)
	s.SetChannelSender(emailSender(func(ctx context.Context, mark func(context.Context) error) error {
		expired, cancel := context.WithCancel(ctx)
		cancel()
		return mark(expired)
	}))
	if sent, err := s.deliverChannel(t.Context(), alert.Email); sent || !errors.Is(err, context.Canceled) {
		t.Fatalf("handoff write failed: sent=%v, err=%v", sent, err)
	}
	checkEmail(t, s, alert.Pending, 0)
	s.SetChannelSender(&porttest.ChannelSender{})
	if sent, err := s.deliverChannel(t.Context(), alert.Email); !sent || err != nil {
		t.Fatalf("retry after recovered store: sent=%v, err=%v", sent, err)
	}
	checkEmail(t, s, alert.Delivered, 1)
}
