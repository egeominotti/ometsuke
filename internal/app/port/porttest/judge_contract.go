package porttest

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// JudgeCase is the condition a subtest of the judges' contract needs its
// judge in.
type JudgeCase int

const (
	// JudgeAnswers holds a key its service accepts, and the service answers
	// as the model asked.
	JudgeAnswers JudgeCase = iota
	// JudgeTooLong is JudgeAnswers, asked about a document longer than any
	// judge's window.
	JudgeTooLong
	// JudgeWrongKey holds a key its service refuses.
	JudgeWrongKey
	// JudgeOtherModel's service answers as a model other than the one asked.
	JudgeOtherModel
)

// JudgeProposition is the proposition the contract asks.
const JudgeProposition = "The program ran from a directory any user can write to."

// JudgeFixture is what RunJudgeContract needs of a judge.
type JudgeFixture struct {
	Name    string // the judge's name: "jev" or "liquid"
	KeyName string // the variable its key comes from
	Model   string // an exact model its service offers
	// New returns the judge in condition c, or false when c cannot be
	// arranged, as a real service cannot be made to answer as another
	// model; the subtest is then skipped.
	New func(t *testing.T, c JudgeCase) (port.Judge, bool)
}

// JudgeDocument is the three-line document the contract asks about, built
// by disclosure.NewDocument from entries made up for it: no real event
// data reaches a judge from a test.
func JudgeDocument(t testing.TB) string {
	t.Helper()
	at := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	c := ledger.Container{ID: "c0ffee", Name: "web", Image: "nginx:1.29"}
	es := []ledger.Entry{
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "e1", PID: 4100, Binary: "/usr/sbin/nginx", Args: "-g daemon off;", Container: c.ID, At: at}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "e2", Parent: "e1", PID: 4242, Binary: "/tmp/.cache/upd", Container: c.ID, At: at.Add(time.Second)}),
		MakeEntry(t, Spec{Kind: ledger.KindExit, Exec: "e2", Parent: "e1", PID: 4242, Binary: "/tmp/.cache/upd", Container: c.ID, At: at.Add(2 * time.Second)}),
	}
	return disclosure.NewDocument("test-node", c, es, disclosure.Default, nil).Text()
}

// RunJudgeContract checks that the judges of f satisfy the port.Judge
// contract.
func RunJudgeContract(t *testing.T, f JudgeFixture) {
	t.Helper()
	judge := func(t *testing.T, c JudgeCase) port.Judge {
		t.Helper()
		j, ok := f.New(t, c)
		if !ok {
			t.Skip("this judge cannot be put in this condition")
		}
		return j
	}
	doc := JudgeDocument(t)

	t.Run("Name", func(t *testing.T) {
		if got := judge(t, JudgeAnswers).Name(); got != f.Name {
			t.Errorf("Name() = %q; want %q", got, f.Name)
		}
	})
	t.Run("JudgedAndPinned", func(t *testing.T) {
		got, usage, err := judge(t, JudgeAnswers).Judge(t.Context(), f.Model, JudgeProposition, doc)
		if err != nil {
			t.Fatalf("Judge: %v", err)
		}
		want := decision.JudgePin{Name: f.Name, Version: f.Model}
		if !got.Judged || got.Pin != want || got.Why != "" || got.Probability < 0 || got.Probability > 1 {
			t.Errorf("Judge = %+v; want judged, pinned to %+v, a probability from 0 to 1", got, want)
		}
		if usage.InputTokens <= 0 {
			t.Errorf("usage = %+v; want input tokens billed", usage)
		}
	})
	t.Run("OffersItsModel", func(t *testing.T) {
		if ok, err := judge(t, JudgeAnswers).Offers(t.Context(), f.Model); err != nil || !ok {
			t.Errorf("Offers(%q) = %v, %v; want true, nil", f.Model, ok, err)
		}
	})
	t.Run("BlankPropositionIsInvalid", func(t *testing.T) {
		if _, _, err := judge(t, JudgeAnswers).Judge(t.Context(), f.Model, " ", doc); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Judge of a blank proposition: %v; want errs.ErrInvalid", err)
		}
	})
	t.Run("TooLongIsInvalid", func(t *testing.T) {
		long := strings.Repeat("entry ", JudgeWindowChars/6+1000)
		got, _, err := judge(t, JudgeTooLong).Judge(t.Context(), f.Model, JudgeProposition, long)
		if !errors.Is(err, errs.ErrInvalid) || got.Judged {
			t.Errorf("Judge of %d characters = %+v, %v; want errs.ErrInvalid and no judgment", len(long), got, err)
		}
	})
	t.Run("WrongKeyNamesTheVariable", func(t *testing.T) {
		got, _, err := judge(t, JudgeWrongKey).Judge(t.Context(), f.Model, JudgeProposition, doc)
		_, detail, _ := errs.Words(err)
		if !errors.Is(err, errs.ErrUnavailable) || !strings.Contains(detail, f.KeyName) || got.Judged {
			t.Errorf("Judge with a wrong key = %+v, %v; want errs.ErrUnavailable naming %s", got, err, f.KeyName)
		}
	})
	t.Run("AnotherModelIsNoJudgment", func(t *testing.T) {
		got, _, err := judge(t, JudgeOtherModel).Judge(t.Context(), f.Model, JudgeProposition, doc)
		if err == nil || got.Judged || !strings.Contains(err.Error(), "asked "+f.Model) {
			t.Errorf("Judge answered as another model = %+v, %v; want an error saying it asked %s", got, err, f.Model)
		}
	})
	t.Run("CancelledContextReturnsAtOnce", func(t *testing.T) {
		j := judge(t, JudgeAnswers)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		start := time.Now()
		got, _, err := j.Judge(ctx, f.Model, JudgeProposition, doc)
		if err == nil || got.Judged {
			t.Errorf("Judge on a cancelled context = %+v, nil; want an error", got)
		}
		if d := time.Since(start); d > 100*time.Millisecond {
			t.Errorf("Judge on a cancelled context took %v; want under 100ms", d)
		}
	})
}
