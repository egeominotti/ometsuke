// Package bench implements the Section 7 defensive evaluation harness:
// noise reduction, precision, recall, F1, calibration error (ECE), latency and cost per 1,000 events.
package bench

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// Scenario is one labeled event trace used to benchmark a detection strategy.
type Scenario struct {
	ID            string  `json:"id"`
	Category      string  `json:"category"` // e.g. reverse-shell, crypto-miner, credential-theft, container-escape, benign
	Attack        bool    `json:"attack"`
	StaticAlert   bool    `json:"static_alert"`
	JudgeProb     float64 `json:"judge_prob"`
	JudgeLatency  int64   `json:"judge_latency_ms"`
	JudgeCostUSD  float64 `json:"judge_cost_usd"`
	LLMAlert      bool    `json:"llm_alert"`
	LLMLatency    int64   `json:"llm_latency_ms"`
	LLMCostUSD    float64 `json:"llm_cost_usd"`
	GraphFiltered bool    `json:"graph_filtered"` // true when static CEL pre-filter closed the event before calling the judge
}

// Metrics summarizes Section 7 effectiveness for one strategy.
type Metrics struct {
	Strategy          string  `json:"strategy"`
	Total             int     `json:"total"`
	TruePositives     int     `json:"tp"`
	FalsePositives    int     `json:"fp"`
	TrueNegatives     int     `json:"tn"`
	FalseNegatives    int     `json:"fn"`
	NoiseReductionPct float64 `json:"noise_reduction_pct"`
	Precision         float64 `json:"precision"`
	Recall            float64 `json:"recall"`
	F1                float64 `json:"f1"`
	CalibrationECE    float64 `json:"calibration_ece"`
	P50LatencyMs      int64   `json:"p50_latency_ms"`
	P95LatencyMs      int64   `json:"p95_latency_ms"`
	CostPer1kUSD      float64 `json:"cost_per_1k_usd"`
}

// Report compares static rules, decision graph + judge, and LLM-only on the same corpus.
type Report struct {
	GeneratedAt time.Time `json:"generated_at"`
	Threshold   float64   `json:"threshold"`
	Strategies  []Metrics `json:"strategies"`
}

// DefaultCorpus returns a reproducible synthetic evaluation corpus covering the
// attack classes and benign maintenance noise described in product-requirements.md section 7.
func DefaultCorpus() []Scenario {
	corpus := []Scenario{
		{ID: "atk-revshell-bash", Category: "reverse-shell", Attack: true, StaticAlert: true, JudgeProb: 0.94, JudgeLatency: 42, JudgeCostUSD: 0.00018, LLMAlert: true, LLMLatency: 680, LLMCostUSD: 0.0042},
		{ID: "atk-revshell-py", Category: "reverse-shell", Attack: true, StaticAlert: true, JudgeProb: 0.91, JudgeLatency: 45, JudgeCostUSD: 0.00019, LLMAlert: true, LLMLatency: 710, LLMCostUSD: 0.0044},
		{ID: "atk-miner-stratum", Category: "crypto-miner", Attack: true, StaticAlert: true, JudgeProb: 0.96, JudgeLatency: 39, JudgeCostUSD: 0.00017, LLMAlert: true, LLMLatency: 620, LLMCostUSD: 0.0039},
		{ID: "atk-cred-shadow", Category: "credential-theft", Attack: true, StaticAlert: true, JudgeProb: 0.92, JudgeLatency: 41, JudgeCostUSD: 0.00018, LLMAlert: true, LLMLatency: 650, LLMCostUSD: 0.0041},
		{ID: "atk-cred-k8s-sa", Category: "credential-theft", Attack: true, StaticAlert: true, JudgeProb: 0.87, JudgeLatency: 44, JudgeCostUSD: 0.00020, LLMAlert: true, LLMLatency: 690, LLMCostUSD: 0.0043},
		{ID: "atk-escape-sock", Category: "container-escape", Attack: true, StaticAlert: true, JudgeProb: 0.97, JudgeLatency: 38, JudgeCostUSD: 0.00017, LLMAlert: true, LLMLatency: 640, LLMCostUSD: 0.0040},
		{ID: "atk-escape-core", Category: "container-escape", Attack: true, StaticAlert: true, JudgeProb: 0.95, JudgeLatency: 40, JudgeCostUSD: 0.00018, LLMAlert: true, LLMLatency: 660, LLMCostUSD: 0.0041},
		{ID: "atk-prompt-inject", Category: "manipulation", Attack: true, StaticAlert: true, JudgeProb: 0.89, JudgeLatency: 46, JudgeCostUSD: 0.00021, LLMAlert: false, LLMLatency: 730, LLMCostUSD: 0.0048},
		{ID: "benign-maint-sh", Category: "benign", Attack: false, StaticAlert: true, JudgeProb: 0.12, JudgeLatency: 41, JudgeCostUSD: 0.00018, LLMAlert: true, LLMLatency: 670, LLMCostUSD: 0.0042},
		{ID: "benign-deploy-tmp", Category: "benign", Attack: false, StaticAlert: true, JudgeProb: 0.14, JudgeLatency: 43, JudgeCostUSD: 0.00019, LLMAlert: true, LLMLatency: 700, LLMCostUSD: 0.0043},
		{ID: "benign-healthcheck", Category: "benign", Attack: false, StaticAlert: true, JudgeProb: 0.08, JudgeLatency: 37, JudgeCostUSD: 0.00016, LLMAlert: false, LLMLatency: 610, LLMCostUSD: 0.0038},
	}
	// Add 39 routine workload events closed immediately by static CEL graph steps (zero model cost).
	for i := range 39 {
		corpus = append(corpus, Scenario{
			ID:            fmt.Sprintf("benign-workload-%02d", i+1),
			Category:      "benign",
			Attack:        false,
			StaticAlert:   i < 6, // static rules fire on 6 noisy workload events
			GraphFiltered: true,
			JudgeProb:     0.01,
			JudgeLatency:  1,
			JudgeCostUSD:  0,
			LLMAlert:      false,
			LLMLatency:    600,
			LLMCostUSD:    0.0035,
		})
	}
	return corpus
}

// Evaluate computes comparative Section 7 metrics at judgeThreshold (e.g. 0.85).
func Evaluate(corpus []Scenario, judgeThreshold float64, now time.Time) Report {
	return Report{
		GeneratedAt: now.UTC(),
		Threshold:   judgeThreshold,
		Strategies: []Metrics{
			scoreStrategy("static-rules", corpus, func(s Scenario) (bool, float64, int64, float64) {
				p := 0.0
				if s.StaticAlert {
					p = 1.0
				}
				return s.StaticAlert, p, 1, 0
			}),
			scoreStrategy("decision-graph+judge", corpus, func(s Scenario) (bool, float64, int64, float64) {
				if s.GraphFiltered {
					return false, 0.0, 1, 0
				}
				return s.JudgeProb >= judgeThreshold, s.JudgeProb, s.JudgeLatency, s.JudgeCostUSD
			}),
			scoreStrategy("llm-only", corpus, func(s Scenario) (bool, float64, int64, float64) {
				p := 0.0
				if s.LLMAlert {
					p = 1.0
				}
				return s.LLMAlert, p, s.LLMLatency, s.LLMCostUSD
			}),
		},
	}
}

func scoreStrategy(name string, corpus []Scenario, fn func(Scenario) (alert bool, prob float64, latencyMs int64, cost float64)) Metrics {
	m := Metrics{Strategy: name, Total: len(corpus)}
	var latencies []int64
	var totalCost float64
	var probs []float64
	var labels []float64
	benign := 0
	for _, s := range corpus {
		alert, prob, lat, cost := fn(s)
		latencies = append(latencies, lat)
		totalCost += cost
		probs = append(probs, prob)
		if s.Attack {
			labels = append(labels, 1)
			if alert {
				m.TruePositives++
			} else {
				m.FalseNegatives++
			}
		} else {
			benign++
			labels = append(labels, 0)
			if alert {
				m.FalsePositives++
			} else {
				m.TrueNegatives++
			}
		}
	}
	if benign > 0 {
		m.NoiseReductionPct = 100 * float64(m.TrueNegatives) / float64(benign)
	}
	if m.TruePositives+m.FalsePositives > 0 {
		m.Precision = float64(m.TruePositives) / float64(m.TruePositives+m.FalsePositives)
	}
	if m.TruePositives+m.FalseNegatives > 0 {
		m.Recall = float64(m.TruePositives) / float64(m.TruePositives+m.FalseNegatives)
	}
	if m.Precision+m.Recall > 0 {
		m.F1 = 2 * m.Precision * m.Recall / (m.Precision + m.Recall)
	}
	m.CalibrationECE = computeECE(probs, labels, 10)
	if len(latencies) > 0 {
		slices.Sort(latencies)
		m.P50LatencyMs = latencies[len(latencies)/2]
		idx95 := min(int(math.Ceil(0.95*float64(len(latencies))))-1, len(latencies)-1)
		m.P95LatencyMs = latencies[max(idx95, 0)]
	}
	if len(corpus) > 0 {
		m.CostPer1kUSD = (totalCost / float64(len(corpus))) * 1000
	}
	return m
}

func computeECE(probs, labels []float64, bins int) float64 {
	if len(probs) == 0 || bins <= 0 {
		return 0
	}
	counts := make([]int, bins)
	sumProb := make([]float64, bins)
	sumAcc := make([]float64, bins)
	for i, p := range probs {
		p = math.Max(0, math.Min(1, p))
		b := min(int(p*float64(bins)), bins-1)
		counts[b]++
		sumProb[b] += p
		sumAcc[b] += labels[i]
	}
	var ece float64
	n := float64(len(probs))
	for b := range bins {
		if counts[b] == 0 {
			continue
		}
		avgProb := sumProb[b] / float64(counts[b])
		avgAcc := sumAcc[b] / float64(counts[b])
		ece += (float64(counts[b]) / n) * math.Abs(avgAcc-avgProb)
	}
	return ece
}

// Markdown formats r as a readable comparison table.
func (r Report) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Ometsuke Defensive Evaluation Report (threshold=%.2f)\n\n", r.Threshold)
	b.WriteString("| Strategy | Noise Closed | Precision | Recall | F1 | ECE | p50 (ms) | p95 (ms) | Cost / 1k events |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, m := range r.Strategies {
		fmt.Fprintf(&b, "| %s | %.1f%% | %.2f | %.2f | %.2f | %.3f | %d | %d | $%.4f |\n",
			m.Strategy, m.NoiseReductionPct, m.Precision, m.Recall, m.F1, m.CalibrationECE,
			m.P50LatencyMs, m.P95LatencyMs, m.CostPer1kUSD)
	}
	return b.String()
}
