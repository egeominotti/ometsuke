package decide

import (
	"context"
	"crypto/sha256"
	"errors"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"sync"
	"time"
)

type oracle struct {
	facts   decision.Facts
	loaded  bool
	s       *Service
	p       *program
	judging *judgeConfig
	doc     disclosure.Document
	rows    []port.JudgmentRow
}

func (o *oracle) Read(ctx context.Context, step decision.Step, f decision.Facts) (bool, error) {
	return o.p.read(ctx, step, f, func() (decision.Facts, error) {
		err := o.load(ctx)
		return o.facts, err
	})
}

func (p *program) read(ctx context.Context, step decision.Step, f decision.Facts, load func() (decision.Facts, error)) (bool, error) {
	pred := p.predicates[step.Name]
	if pred.Inputs() != (port.PredicateInputs{}) {
		facts, err := load()
		if err != nil {
			return false, err
		}
		f.Container, f.Entries = facts.Container, facts.Entries
		f.ImageChangesKnown, f.ImageAddedFiles = facts.ImageChangesKnown, facts.ImageAddedFiles
	}
	return pred.Eval(ctx, f)
}
func (o *oracle) Judge(ctx context.Context, step decision.Step, f decision.Facts) (decision.Judgment, error) {
	if err := o.load(ctx); err != nil {
		return decision.Judgment{}, err
	}
	pin := o.p.Graph.Judge()
	binding := o.judging.pins[pin]
	j := decision.Judgment{Pin: pin, Why: binding.why}
	if binding.judge != nil {
		text := o.doc.Text()
		key := cacheKey{pin, step.Proposition, sha256.Sum256([]byte(text))}
		j = o.judging.cache.answer(ctx, key, o.s.clock, func() decision.Judgment { return o.ask(ctx, binding.judge, pin, step.Proposition, text) })
	}
	j.EvidenceEntries = len(o.doc.Lines)
	ans := decision.Uncertain
	if j.Judged {
		ans = step.Thresholds.Verdict(j.Probability)
	}
	o.rows = append(o.rows, port.JudgmentRow{Entry: f.Entry.ID, Graph: o.p.Graph.Name(), Revision: o.p.Graph.Revision(), Step: step.Name, Pin: pin, Judged: j.Judged, Probability: j.Probability, Answer: ans, At: o.s.clock()})
	if j.Why == "budget" && o.judging.whenBudgetOut == "record" {
		return j, errs.ErrBudgetExhausted
	}
	return j, nil
}
func (o *oracle) ask(ctx context.Context, provider port.Judge, pin decision.JudgePin, proposition, doc string) decision.Judgment {
	j := decision.Judgment{Pin: pin, Why: "no-answer"}
	price := o.s.prices.Judge(pin.Name)
	settle, err := o.s.meter.Reserve(ctx, price.Cost(budget.Estimate(len(doc))))
	if err != nil {
		if errors.Is(err, errs.ErrBudgetExhausted) {
			j.Why = "budget"
		} else if ctx.Err() == nil {
			o.s.log.Warn("could not reserve judge cost", "judge", pin.Name)
		}
		return j
	}
	call, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	label := port.UsageModel(provider, pin.Version)
	call, done := o.s.meter.StartCall(call, budget.CallKey{Protocol: pin.Name, Model: label, Operation: "judgment"}, price)
	var usage budget.Usage
	settled := false
	defer func() {
		if !settled {
			settle(price.Cost(usage))
		}
	}()
	answer, usage, err := provider.Judge(call, pin.Version, proposition, doc)
	settled = true
	settle(price.Cost(usage))
	defer func() { done(usage, err) }()
	if err != nil || !answer.Judged || answer.Pin != pin || !(answer.Probability >= 0 && answer.Probability <= 1) {
		if err == nil {
			err = port.ErrInvalidResponse
		}
		if ctx.Err() == nil {
			o.s.log.Warn("judge did not return a usable answer", "judge", pin.Name, "version", label)
		}
		return j
	}
	return answer
}

type cacheKey struct {
	pin         decision.JudgePin
	proposition string
	document    [sha256.Size]byte
}
type cached struct {
	value decision.Judgment
	at    time.Time
}
type flight struct {
	ready chan struct{}
	j     decision.Judgment
}
type judgmentCache struct {
	mu     sync.Mutex
	values map[cacheKey]cached
	active map[cacheKey]*flight
}

func (c *judgmentCache) answer(ctx context.Context, k cacheKey, clock func() time.Time, ask func() decision.Judgment) decision.Judgment {
	c.mu.Lock()
	if c.values == nil {
		c.values = make(map[cacheKey]cached)
		c.active = make(map[cacheKey]*flight)
	}
	if hit, ok := c.values[k]; ok && clock().Before(hit.at.Add(10*time.Minute)) {
		c.mu.Unlock()
		return hit.value
	}
	if f := c.active[k]; f != nil {
		c.mu.Unlock()
		select {
		case <-f.ready:
			return f.j
		case <-ctx.Done():
			return decision.Judgment{Pin: k.pin, Why: "no-answer"}
		}
	}
	f := &flight{ready: make(chan struct{}), j: decision.Judgment{Pin: k.pin, Why: "no-answer"}}
	c.active[k] = f
	c.mu.Unlock()
	done := false
	defer func() {
		if done {
			return
		}
		c.mu.Lock()
		delete(c.active, k)
		close(f.ready)
		c.mu.Unlock()
	}()
	j := ask()
	c.mu.Lock()
	defer c.mu.Unlock()
	if j.Judged {
		if len(c.values) >= 1024 {
			var oldest cacheKey
			var at time.Time
			for key, v := range c.values {
				if at.IsZero() || v.at.Before(at) {
					oldest, at = key, v.at
				}
			}
			delete(c.values, oldest)
		}
		c.values[k] = cached{j, clock()}
	}
	f.j = j
	delete(c.active, k)
	close(f.ready)
	done = true
	return j
}

// load takes a single evidence snapshot when a step or proposal first needs
// it. A route closed by a predicate over the entering process does no scan.
func (o *oracle) load(ctx context.Context) error {
	if o.loaded {
		return nil
	}
	var f decision.Facts
	err := o.s.store.Read(ctx, func(r port.Repos) (err error) { f, err = evidence(ctx, r, o.facts.Entry, o.p); return })
	if err != nil {
		return err
	}
	if ch := o.s.containerChanges(); ch != nil && f.Entry.Process.Container != "" {
		if added, known, cerr := ch.AddedFiles(ctx, f.Entry.Process.Container); cerr == nil && known {
			f.ImageChangesKnown = true
			f.ImageAddedFiles = added
		}
	}
	o.loaded = true
	o.facts = f
	o.doc = disclosure.NewDocument(f.Entry.Node, f.Container, f.Entries, disclosure.Default, o.s.sc.Screen)
	return nil
}
