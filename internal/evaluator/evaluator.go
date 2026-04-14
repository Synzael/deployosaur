package evaluator

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"deployosaur/internal/domain"
)

const (
	defaultZScoreThreshold = 3.0
	sustainedSamplesNeeded = 3
)

type Config struct {
	ErrorSLO        float64
	P99LatencySLOMs float64
	ZScoreThreshold float64
}

type Evaluator struct {
	cfg Config
}

func New(cfg Config) Evaluator {
	if cfg.ZScoreThreshold <= 0 {
		cfg.ZScoreThreshold = defaultZScoreThreshold
	}
	return Evaluator{cfg: cfg}
}

func (e Evaluator) Evaluate(baseline, during, after domain.TelemetrySnapshot) domain.EvaluationResult {
	preErr := meanMetric(baseline, "error_rate")
	preLatency := meanMetric(baseline, "p99_latency_ms")
	preRPS := meanMetric(baseline, "requests_per_sec")
	postErr := meanMetric(after, "error_rate")
	postLatency := meanMetric(after, "p99_latency_ms")
	duringRPS := meanMetric(during, "requests_per_sec")
	interventions := meanMetric(during, "intervention_events") + meanMetric(after, "intervention_events")

	firstAnomaly, dependencyAnomalies := earliestAnomalies(baseline, during, e.cfg.ZScoreThreshold)
	reasoning := make([]string, 0, 6)

	if interventions > 0 {
		reasoning = append(reasoning, "external intervention detected in audit telemetry")
		return domain.EvaluationResult{
			Classification:        domain.StateAccidental,
			Reasoning:             strings.Join(reasoning, "; "),
			EarliestMetricAnomaly: firstAnomaly,
		}
	}

	if preRPS > 0 && duringRPS < preRPS*0.5 {
		reasoning = append(reasoning, fmt.Sprintf("throughput dropped by %.1f%% during fault", (1-(duringRPS/preRPS))*100))
		return domain.EvaluationResult{
			Classification:        domain.StateAccidental,
			Reasoning:             strings.Join(reasoning, "; "),
			EarliestMetricAnomaly: firstAnomaly,
		}
	}

	if postErr > e.cfg.ErrorSLO || postLatency > e.cfg.P99LatencySLOMs {
		reasoning = append(reasoning, fmt.Sprintf("post-fault SLO breach: error_rate=%.4f latency_ms=%.1f", postErr, postLatency))
		return domain.EvaluationResult{
			Classification:        domain.StateFailed,
			Reasoning:             strings.Join(reasoning, "; "),
			EarliestMetricAnomaly: firstAnomaly,
		}
	}

	hidden := hiddenDegradationDetected(baseline, during, after, e.cfg.ZScoreThreshold)
	if len(hidden) > 0 {
		reasoning = append(reasoning, "user-facing RED recovered but dependency saturation degraded")
		reasoning = append(reasoning, "affected dependencies: "+strings.Join(hidden, ", "))
		return domain.EvaluationResult{
			Classification:        domain.StateHiddenDegradation,
			Reasoning:             strings.Join(reasoning, "; "),
			EarliestMetricAnomaly: firstAnomaly,
			AffectedDependencies:  hidden,
		}
	}

	duringErr := meanMetric(during, "error_rate")
	duringLatency := meanMetric(during, "p99_latency_ms")
	resilienceSignal := meanMetric(during, "resilience_signal")
	stableThroughput := preRPS == 0 || duringRPS >= preRPS*0.8
	if duringErr > preErr && postErr <= preErr && stableThroughput && resilienceSignal > 0 {
		reasoning = append(reasoning,
			"primary error rate increased during fault then returned to baseline",
			"throughput remained stable",
			"resilience mechanism signal observed",
		)
		return domain.EvaluationResult{
			Classification:        domain.StateGraceful,
			Reasoning:             strings.Join(reasoning, "; "),
			EarliestMetricAnomaly: firstAnomaly,
		}
	}

	if postErr <= preErr && (duringRPS < preRPS*0.8 || postLatency > math.Max(preLatency*1.5, preLatency+25)) {
		reasoning = append(reasoning, fmt.Sprintf("recovered with trade-offs: during_rps=%.2f baseline_rps=%.2f post_latency=%.1f", duringRPS, preRPS, postLatency))
		return domain.EvaluationResult{
			Classification:        domain.StatePartial,
			Reasoning:             strings.Join(reasoning, "; "),
			EarliestMetricAnomaly: firstAnomaly,
		}
	}

	if firstAnomaly != "" || len(dependencyAnomalies) > 0 || duringLatency > preLatency {
		reasoning = append(reasoning, "deviation observed but classification criteria not met")
	} else {
		reasoning = append(reasoning, "no meaningful deviation detected")
	}

	return domain.EvaluationResult{
		Classification:        domain.StateUnknown,
		Reasoning:             strings.Join(reasoning, "; "),
		EarliestMetricAnomaly: firstAnomaly,
	}
}

type anomaly struct {
	metric string
	index  int
}

func earliestAnomalies(baseline, during domain.TelemetrySnapshot, zThreshold float64) (string, []string) {
	found := make([]anomaly, 0)
	dependencies := make([]string, 0)
	for metric, series := range during.Metrics {
		base := baseline.Metrics[metric]
		idx, ok := sustainedDeviationIndex(base.Values, series.Values, zThreshold)
		if !ok {
			continue
		}
		found = append(found, anomaly{metric: metric, index: idx})
		if strings.HasPrefix(metric, "dep_") {
			dependencies = append(dependencies, metric)
		}
	}

	if len(found) == 0 {
		return "", dependencies
	}
	sort.Slice(found, func(i, j int) bool { return found[i].index < found[j].index })
	return found[0].metric, dependencies
}

func hiddenDegradationDetected(baseline, during, after domain.TelemetrySnapshot, zThreshold float64) []string {
	metrics := []string{"dep_cpu_saturation", "dep_mem_saturation", "dep_queue_depth"}
	impacted := make([]string, 0, len(metrics))
	for _, metric := range metrics {
		baseMean := meanValues(baseline.Metrics[metric].Values)
		if baseMean == 0 {
			continue
		}
		duringMean := meanValues(during.Metrics[metric].Values)
		postMean := meanValues(after.Metrics[metric].Values)
		_, duringAnomaly := sustainedDeviationIndex(baseline.Metrics[metric].Values, during.Metrics[metric].Values, zThreshold)
		if duringAnomaly || duringMean > baseMean*2 || postMean > baseMean*2 {
			impacted = append(impacted, metric)
		}
	}
	return impacted
}

func sustainedDeviationIndex(baseline, candidate []float64, zThreshold float64) (int, bool) {
	if len(baseline) == 0 || len(candidate) == 0 {
		return -1, false
	}
	mu := meanValues(baseline)
	sigma := stdDev(baseline, mu)
	if sigma == 0 {
		sigma = math.Max(math.Abs(mu)*0.1, 1e-9)
	}

	streak := 0
	start := 0
	for idx, v := range candidate {
		z := math.Abs(v-mu) / sigma
		if z > zThreshold {
			if streak == 0 {
				start = idx
			}
			streak++
			if streak >= sustainedSamplesNeeded {
				return start, true
			}
			continue
		}
		streak = 0
	}
	return -1, false
}

func meanMetric(snapshot domain.TelemetrySnapshot, key string) float64 {
	return meanValues(snapshot.Metrics[key].Values)
}

func meanValues(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func stdDev(values []float64, mean float64) float64 {
	if len(values) < 2 {
		return 0
	}
	var sum float64
	for _, v := range values {
		delta := v - mean
		sum += delta * delta
	}
	return math.Sqrt(sum / float64(len(values)-1))
}
