package evaluator

import (
	"testing"

	"deployosaur/internal/domain"
)

func TestEvaluateFailed(t *testing.T) {
	e := New(Config{ErrorSLO: 0.01, P99LatencySLOMs: 250})
	baseline, during, after := baseSnapshots()
	after.Metrics["error_rate"] = domain.MetricSeries{Values: []float64{0.04, 0.03, 0.03}}

	result := e.Evaluate(baseline, during, after)
	if result.Classification != domain.StateFailed {
		t.Fatalf("expected FAILED, got %s", result.Classification)
	}
}

func TestEvaluateAccidentalByThroughputDrop(t *testing.T) {
	e := New(Config{ErrorSLO: 0.01, P99LatencySLOMs: 250})
	baseline, during, after := baseSnapshots()
	during.Metrics["requests_per_sec"] = domain.MetricSeries{Values: []float64{30, 25, 20}}

	result := e.Evaluate(baseline, during, after)
	if result.Classification != domain.StateAccidental {
		t.Fatalf("expected ACCIDENTAL, got %s", result.Classification)
	}
}

func TestEvaluateGraceful(t *testing.T) {
	e := New(Config{ErrorSLO: 0.01, P99LatencySLOMs: 250})
	baseline, during, after := baseSnapshots()
	during.Metrics["error_rate"] = domain.MetricSeries{Values: []float64{0.03, 0.03, 0.02}}
	during.Metrics["resilience_signal"] = domain.MetricSeries{Values: []float64{1, 1, 1}}
	after.Metrics["error_rate"] = domain.MetricSeries{Values: []float64{0.001, 0.001, 0.001}}

	result := e.Evaluate(baseline, during, after)
	if result.Classification != domain.StateGraceful {
		t.Fatalf("expected GRACEFUL, got %s", result.Classification)
	}
}

func TestEvaluatePartial(t *testing.T) {
	e := New(Config{ErrorSLO: 0.01, P99LatencySLOMs: 250})
	baseline, during, after := baseSnapshots()
	during.Metrics["requests_per_sec"] = domain.MetricSeries{Values: []float64{70, 72, 69}}
	after.Metrics["p99_latency_ms"] = domain.MetricSeries{Values: []float64{120, 130, 125}}
	during.Metrics["resilience_signal"] = domain.MetricSeries{Values: []float64{0, 0, 0}}

	result := e.Evaluate(baseline, during, after)
	if result.Classification != domain.StatePartial {
		t.Fatalf("expected PARTIAL, got %s", result.Classification)
	}
}

func TestEvaluateHiddenDegradation(t *testing.T) {
	e := New(Config{ErrorSLO: 0.01, P99LatencySLOMs: 250})
	baseline, during, after := baseSnapshots()
	during.Metrics["dep_cpu_saturation"] = domain.MetricSeries{Values: []float64{95, 96, 97}}
	after.Metrics["dep_cpu_saturation"] = domain.MetricSeries{Values: []float64{92, 93, 94}}

	result := e.Evaluate(baseline, during, after)
	if result.Classification != domain.StateHiddenDegradation {
		t.Fatalf("expected HIDDEN_DEGRADATION, got %s", result.Classification)
	}
}

func baseSnapshots() (domain.TelemetrySnapshot, domain.TelemetrySnapshot, domain.TelemetrySnapshot) {
	base := map[string]domain.MetricSeries{
		"requests_per_sec":    {Values: []float64{100, 102, 98}},
		"error_rate":          {Values: []float64{0.001, 0.001, 0.001}},
		"p99_latency_ms":      {Values: []float64{50, 52, 48}},
		"resilience_signal":   {Values: []float64{0, 0, 0}},
		"dep_cpu_saturation":  {Values: []float64{40, 41, 39}},
		"dep_mem_saturation":  {Values: []float64{35, 36, 35}},
		"dep_queue_depth":     {Values: []float64{10, 10, 11}},
		"intervention_events": {Values: []float64{0, 0, 0}},
	}
	during := map[string]domain.MetricSeries{
		"requests_per_sec":    {Values: []float64{98, 99, 101}},
		"error_rate":          {Values: []float64{0.002, 0.002, 0.002}},
		"p99_latency_ms":      {Values: []float64{60, 62, 59}},
		"resilience_signal":   {Values: []float64{1, 1, 1}},
		"dep_cpu_saturation":  {Values: []float64{45, 46, 44}},
		"dep_mem_saturation":  {Values: []float64{37, 36, 37}},
		"dep_queue_depth":     {Values: []float64{12, 13, 12}},
		"intervention_events": {Values: []float64{0, 0, 0}},
	}
	after := map[string]domain.MetricSeries{
		"requests_per_sec":    {Values: []float64{100, 100, 100}},
		"error_rate":          {Values: []float64{0.001, 0.001, 0.001}},
		"p99_latency_ms":      {Values: []float64{52, 50, 49}},
		"resilience_signal":   {Values: []float64{0, 0, 0}},
		"dep_cpu_saturation":  {Values: []float64{42, 41, 40}},
		"dep_mem_saturation":  {Values: []float64{35, 35, 35}},
		"dep_queue_depth":     {Values: []float64{11, 10, 10}},
		"intervention_events": {Values: []float64{0, 0, 0}},
	}
	return domain.TelemetrySnapshot{Metrics: base}, domain.TelemetrySnapshot{Metrics: during}, domain.TelemetrySnapshot{Metrics: after}
}
