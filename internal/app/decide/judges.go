package decide

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
)

type judgeBinding struct {
	judge port.Judge
	why   string
}

// Each walk captures one configuration. Old calls can finish and settle their
// reservations without putting answers into the new provider's cache.
type judgeConfig struct {
	providers     map[string]port.Judge
	pins          map[decision.JudgePin]judgeBinding
	names         []string
	whenBudgetOut string
	cache         judgmentCache
}

// SetJudge checks each distinct pin once and publishes the providers and their
// budget policy together. The scheduler and its pending entries stay in place.
func (s *Service) SetJudge(judges map[string]port.Judge, whenOut string) {
	cfg := &judgeConfig{
		providers:     maps.Clone(judges),
		pins:          make(map[decision.JudgePin]judgeBinding),
		names:         slices.Sorted(maps.Keys(judges)),
		whenBudgetOut: whenOut,
	}
	for _, p := range s.loadedPrograms() {
		pin := p.Graph.Judge()
		if _, ok := cfg.pins[pin]; !p.needsJudge || ok {
			continue
		}
		cfg.pins[pin] = s.bindJudge(pin, judges[pin.Name])
	}
	s.judging.Store(cfg)
}

func (s *Service) bindJudge(pin decision.JudgePin, provider port.Judge) judgeBinding {
	if provider == nil || provider.Name() != pin.Name {
		return judgeBinding{why: "no-judge"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	offered, err := provider.Offers(ctx, pin.Version)
	if err != nil {
		s.log.Warn("judge could not confirm model availability", "judge", pin.Name, "version", pin.Version)
	} else if !offered {
		return judgeBinding{why: "pin-not-offered"}
	}
	return judgeBinding{judge: provider}
}

func (s *Service) Graphs() []GraphState { return s.graphStates(s.judging.Load()) }

func (s *Service) graphStates(cfg *judgeConfig) []GraphState {
	progs := s.loadedPrograms()
	states := make([]GraphState, len(progs))
	for i, p := range progs {
		binding := cfg.pins[p.Graph.Judge()]
		states[i] = GraphState{Graph: p.Graph, Runnable: true}
		if p.needsJudge {
			states[i].Runnable = binding.judge != nil
			states[i].Why = binding.why
		}
	}
	return states
}
