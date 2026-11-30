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
			errs.ErrSealRequired, kind, subj)
	}
	consumer, ok := s.fourEyesConsumer()
	if !ok {
		return notBuilt()
	}
	actor := domainauth.OperatorName(ctx, s.operator)
	now := time.Now().UTC()
	var lastErr error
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
	if lastErr != nil {
		return lastErr
	}
	return fmt.Errorf("%w: invalid Four-Eyes approval %s", errs.ErrSealRequired, id)
}
