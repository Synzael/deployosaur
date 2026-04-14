package domain

import "time"

type Phase string

const (
	PhaseBaseline Phase = "BASELINE"
	PhaseDuring   Phase = "DURING"
	PhaseAfter    Phase = "AFTER"
)

type RecoveryState string

const (
	StateFailed            RecoveryState = "FAILED"
	StateGraceful          RecoveryState = "RECOVERED_GRACEFULLY"
	StatePartial           RecoveryState = "RECOVERED_PARTIALLY"
	StateAccidental        RecoveryState = "RECOVERED_BY_ACCIDENT"
	StateHiddenDegradation RecoveryState = "HIDDEN_DEGRADATION"
	StateUnknown           RecoveryState = "UNKNOWN"
)

type MetricSeries struct {
	Values []float64
}

func (s MetricSeries) Mean() float64 {
	if len(s.Values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range s.Values {
		sum += v
	}
	return sum / float64(len(s.Values))
}

type TelemetrySnapshot struct {
	Phase     Phase
	StartTime time.Time
	EndTime   time.Time
	Metrics   map[string]MetricSeries
}

type EvaluationResult struct {
	Classification        RecoveryState
	Reasoning             string
	EarliestMetricAnomaly string
	AffectedDependencies  []string
}

type Runbook struct {
	Title   string
	Content string
}

type ExecutionReport struct {
	ExecutionID string
	State       string
	Evaluation  EvaluationResult
	Runbook     *Runbook
	AlertRules  []string
}
