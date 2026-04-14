package telemetry

import (
	"context"
	"fmt"
	"time"

	"deployosaur/internal/config"
	"deployosaur/internal/domain"
)

// Source abstracts telemetry collection (Prometheus/OTel in production).
type Source interface {
	Collect(ctx context.Context, experiment config.Experiment, phase domain.Phase, window time.Duration) (domain.TelemetrySnapshot, error)
}

type MockSource struct {
	service string
}

func NewMockSource(service string) *MockSource {
	return &MockSource{service: service}
}

func (m *MockSource) Collect(_ context.Context, experiment config.Experiment, phase domain.Phase, window time.Duration) (domain.TelemetrySnapshot, error) {
	if experiment.Spec.Target.Service == "" {
		return domain.TelemetrySnapshot{}, fmt.Errorf("missing target service")
	}
	end := time.Now()
	start := end.Add(-window)

	metrics := map[string]domain.MetricSeries{}
	switch phase {
	case domain.PhaseBaseline:
		metrics = map[string]domain.MetricSeries{
			"requests_per_sec":    {Values: []float64{105, 100, 102, 98, 101}},
			"error_rate":          {Values: []float64{0.001, 0.001, 0.001, 0.001, 0.001}},
			"p99_latency_ms":      {Values: []float64{50, 52, 49, 51, 50}},
			"resilience_signal":   {Values: []float64{0, 0, 0, 0, 0}},
			"dep_cpu_saturation":  {Values: []float64{40, 42, 41, 39, 40}},
			"dep_mem_saturation":  {Values: []float64{35, 35, 36, 35, 35}},
			"dep_queue_depth":     {Values: []float64{10, 10, 11, 10, 10}},
			"intervention_events": {Values: []float64{0, 0, 0, 0, 0}},
		}
	case domain.PhaseDuring:
		metrics = map[string]domain.MetricSeries{
			"requests_per_sec":    {Values: []float64{100, 99, 101, 100, 98}},
			"error_rate":          {Values: []float64{0.04, 0.03, 0.02, 0.01, 0.008}},
			"p99_latency_ms":      {Values: []float64{550, 520, 420, 280, 120}},
			"resilience_signal":   {Values: []float64{1, 1, 1, 1, 1}},
			"dep_cpu_saturation":  {Values: []float64{78, 82, 85, 70, 65}},
			"dep_mem_saturation":  {Values: []float64{52, 56, 60, 58, 55}},
			"dep_queue_depth":     {Values: []float64{18, 20, 24, 18, 14}},
			"intervention_events": {Values: []float64{0, 0, 0, 0, 0}},
		}
	case domain.PhaseAfter:
		metrics = map[string]domain.MetricSeries{
			"requests_per_sec":    {Values: []float64{101, 100, 99, 102, 100}},
			"error_rate":          {Values: []float64{0.002, 0.001, 0.001, 0.001, 0.001}},
			"p99_latency_ms":      {Values: []float64{80, 65, 60, 55, 52}},
			"resilience_signal":   {Values: []float64{1, 0, 0, 0, 0}},
			"dep_cpu_saturation":  {Values: []float64{45, 42, 40, 41, 40}},
			"dep_mem_saturation":  {Values: []float64{36, 35, 35, 35, 35}},
			"dep_queue_depth":     {Values: []float64{12, 11, 10, 10, 10}},
			"intervention_events": {Values: []float64{0, 0, 0, 0, 0}},
		}
	default:
		return domain.TelemetrySnapshot{}, fmt.Errorf("unknown phase %q", phase)
	}

	return domain.TelemetrySnapshot{Phase: phase, StartTime: start, EndTime: end, Metrics: metrics}, nil
}
