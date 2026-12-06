package httpapi

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

// FourEyesHeader optionally carries a cosigned Four-Eyes approval ID for
// OpenAPI endpoints whose request body predates the Four-Eyes schema field.
const FourEyesHeader = "X-Ometsuke-Four-Eyes-Approval"

type fourEyesHeaderKey struct{}

func withFourEyesHeader(ctx context.Context, id string) context.Context {
	id = strings.TrimSpace(id)
	if id == "" {
		return ctx
	}
	return context.WithValue(ctx, fourEyesHeaderKey{}, id)
}

func fourEyesHeaderFromCtx(ctx context.Context) *string {
	id, ok := ctx.Value(fourEyesHeaderKey{}).(string)
	if !ok || strings.TrimSpace(id) == "" {
		return nil
	}
	return &id
}

// FourEyesConsumer atomically consumes one cosigned Four-Eyes approval (single-use CAS).
type FourEyesConsumer interface {
	ConsumeFourEyesApproval(ctx context.Context, id, kind, subject, nodeID, actor string, now time.Time) (seal.Approval, error)
}

func (s *server) fourEyesConsumer() (FourEyesConsumer, bool) {
	if s.enterprise == nil {
		return nil, false
	}
	c, ok := s.enterprise.(FourEyesConsumer)
	return c, ok
}

// enforceFourEyesGate checks and atomically consumes a single-use cosigned Four-Eyes
// approval when -require-four-eyes is enabled OR when the caller explicitly attaches
// a four_eyes_approval_id to an enforcement/containment request.
func (s *server) enforceFourEyesGate(ctx context.Context, kind, nodeID string, subjects []string, approvalID *string) error {
	return s.enforceFourEyesGateKindsWithPayload(ctx, []string{kind}, nodeID, subjects, approvalID, "")
}

// enforceFourEyesGateKinds accepts any matching kind in kinds (e.g. egress-enforce or policy-enforce).
func (s *server) enforceFourEyesGateKinds(ctx context.Context, kinds []string, nodeID string, subjects []string, approvalID *string) error {
	return s.enforceFourEyesGateKindsWithPayload(ctx, kinds, nodeID, subjects, approvalID, "")
}

// enforceFourEyesGateWithPayload additionally verifies that a payload-bound approval
// matches payload's SHA-256 digest before atomically consuming the single-use seal.
func (s *server) enforceFourEyesGateWithPayload(ctx context.Context, kind, nodeID string, subjects []string, approvalID *string, payload string) error {
	return s.enforceFourEyesGateKindsWithPayload(ctx, []string{kind}, nodeID, subjects, approvalID, payload)
}

func (s *server) enforceFourEyesGateKindsWithPayload(ctx context.Context, kinds []string, nodeID string, subjects []string, approvalID *string, payload string) error {
	primaryKind := ""
	if len(kinds) > 0 {
		primaryKind = kinds[0]
	}
	id := ""
	if approvalID != nil {
		id = strings.TrimSpace(*approvalID)
	}
	if id == "" {
		if !s.requireFourEyes {
			return nil
		}
		subj := ""
		if len(subjects) > 0 {
			subj = subjects[0]
		}
		return fmt.Errorf("%w: Four-Eyes enforcement mode requires a cosigned approval ID for %s (%s); create and cosign one at POST /api/v1/seals/approvals",
			errs.ErrSealRequired, primaryKind, subj)
	}
	consumer, ok := s.fourEyesConsumer()
	if !ok {
		return notBuilt()
	}
	if st, ok := s.fourEyesStore(); ok {
		existing, err := st.GetFourEyesApproval(ctx, id)
		if err == nil && !existing.MatchesPayload(payload) {
			return errs.Invalid("Four-Eyes payload mismatch",
				fmt.Sprintf("Submitted payload does not match the SHA-256 digest sealed in approval %s.", id))
		}
	}
	actor := domainauth.OperatorName(ctx, s.operator)
	now := time.Now().UTC()
	var lastErr error
	for _, kind := range kinds {
		kind = strings.TrimSpace(kind)
		if kind == "" {
			continue
		}
		for _, subj := range subjects {
			subj = strings.TrimSpace(subj)
			if subj == "" {
				continue
			}
			consumed, err := consumer.ConsumeFourEyesApproval(ctx, id, kind, subj, nodeID, actor, now)
			if err == nil {
				s.recordGovernanceAudit(ctx, actor, audit.Approved, audit.ActFourEyesConsume, consumed.Subject,
					fmt.Sprintf("%s kind=%s node=%s req=%s cosign=%s crypto=%v", consumed.ID, consumed.Kind, consumed.NodeID, consumed.RequestedBy, consumed.CosignedBy, consumed.VerifiedCrypto),
					"Atomically consumed single-use Four-Eyes approval")
				return nil
			}
			lastErr = err
		}
	}
	if lastErr != nil {
		return lastErr
	}
	return fmt.Errorf("%w: invalid Four-Eyes approval %s", errs.ErrSealRequired, id)
}
