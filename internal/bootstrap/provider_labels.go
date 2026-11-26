package bootstrap

import (
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

// Each client keeps its own generation of credential checks. A configuration
// change cannot expose a previous credential used as part of a model label.
type modelLabels struct{ secrets []Secret }

func (labels modelLabels) UsageModel(id string) string {
	for _, secret := range labels.secrets {
		if key := secret.Reveal(); key != "" && strings.Contains(id, key) {
			return "undisclosed"
		}
	}
	return id
}

type labeledExplainer struct {
	port.Explainer
	modelLabels
}
type judgeClient = port.Judge

type labeledJudge struct {
	judgeClient
	modelLabels
}
