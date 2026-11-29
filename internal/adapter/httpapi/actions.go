package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/egeominotti/ometsuke/internal/app/actions"
	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (s *server) handleActionExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if s.actions == nil {
		s.writeError(w, r, notBuilt())
		return
	}
	var req struct {
		CaseID      string `json:"case_id"`
		Kind        string `json:"kind"`
		PID         uint32 `json:"pid"`
		ContainerID string `json:"container_id"`
		Reason      string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.badRequest(w, r, err)
		return
	}
	outcome, err := s.actions.Execute(r.Context(), actions.Input{
		CaseID:      req.CaseID,
		Kind:        action.Kind(req.Kind),
		PID:         req.PID,
		ContainerID: ledger.ContainerID(req.ContainerID),
		Reason:      req.Reason,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"executed_at": outcome.ExecutedAt,
		"kind":        string(outcome.Kind),
		"target":      outcome.Target,
		"success":     outcome.Success,
		"detail":      outcome.Detail,
	})
}
