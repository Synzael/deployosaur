package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"deployosaur/internal/config"
	"deployosaur/internal/domain"
	"deployosaur/internal/evaluator"
	"deployosaur/internal/providers/fault"
	"deployosaur/internal/providers/telemetry"
	"deployosaur/internal/runbook"
)

type RunbookGenerator interface {
	Generate(ctx context.Context, input runbook.Input) (domain.Runbook, error)
}

type DefaultRunbookGenerator struct{}

func (d DefaultRunbookGenerator) Generate(_ context.Context, input runbook.Input) (domain.Runbook, error) {
	return runbook.Generate(input)
}

type Runner struct {
	FaultEngine      fault.Engine
	TelemetrySource  telemetry.Source
	RunbookGenerator RunbookGenerator
	Clock            func() time.Time
}

type RunRequest struct {
	Experiment      config.Experiment
	BaselineWindow  time.Duration
	DuringWindow    time.Duration
	AfterWindow     time.Duration
	ErrorSLO        float64
	P99LatencySLOMs float64
}

type RunResult struct {
	ExecutionID string
	Experiment  string
	States      []string
	Evaluation  domain.EvaluationResult
	Runbook     *domain.Runbook
	AlertRules  []string
	CompletedAt time.Time
}

func (r Runner) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	if r.FaultEngine == nil || r.TelemetrySource == nil || r.RunbookGenerator == nil {
		return RunResult{}, errors.New("runner requires fault engine, telemetry source, and runbook generator")
	}
	if req.BaselineWindow <= 0 || req.DuringWindow <= 0 || req.AfterWindow <= 0 {
		return RunResult{}, errors.New("all windows must be positive")
	}
	clock := r.Clock
	if clock == nil {
		clock = time.Now
	}

	execID := fmt.Sprintf("exec-%d", clock().Unix())
	states := []string{"DRAFT", "BASELINE_COLLECTION"}

	baseline, err := r.TelemetrySource.Collect(ctx, req.Experiment, domain.PhaseBaseline, req.BaselineWindow)
	if err != nil {
		return RunResult{}, fmt.Errorf("collect baseline: %w", err)
	}

	states = append(states, "INJECTING_FAULT")
	if err := r.FaultEngine.Inject(ctx, req.Experiment); err != nil {
		return RunResult{}, fmt.Errorf("inject fault: %w", err)
	}

	during, err := r.TelemetrySource.Collect(ctx, req.Experiment, domain.PhaseDuring, req.DuringWindow)
	if err != nil {
		return RunResult{}, fmt.Errorf("collect during-fault telemetry: %w", err)
	}
	if err := r.FaultEngine.Stop(ctx, req.Experiment); err != nil {
		return RunResult{}, fmt.Errorf("stop fault: %w", err)
	}

	states = append(states, "POST_FAULT_OBSERVATION", "EVALUATION")
	after, err := r.TelemetrySource.Collect(ctx, req.Experiment, domain.PhaseAfter, req.AfterWindow)
	if err != nil {
		return RunResult{}, fmt.Errorf("collect post-fault telemetry: %w", err)
	}

	eval := evaluator.New(evaluator.Config{
		ErrorSLO:        req.ErrorSLO,
		P99LatencySLOMs: req.P99LatencySLOMs,
	}).Evaluate(baseline, during, after)

	states = append(states, "ARTIFACT_GENERATION", "HUMAN_REVIEW")
	result := RunResult{
		ExecutionID: execID,
		Experiment:  req.Experiment.Metadata.Name,
		States:      states,
		Evaluation:  eval,
		CompletedAt: clock(),
	}

	switch eval.Classification {
	case domain.StateGraceful, domain.StatePartial, domain.StateAccidental:
		runbookDraft, err := r.RunbookGenerator.Generate(ctx, runbook.Input{
			Experiment: req.Experiment,
			Evaluation: eval,
			Baseline:   baseline,
			During:     during,
			After:      after,
		})
		if err != nil {
			return RunResult{}, fmt.Errorf("generate runbook: %w", err)
		}
		result.Runbook = &runbookDraft
	case domain.StateFailed, domain.StateHiddenDegradation:
		result.AlertRules = GenerateAlertRules(req.Experiment, eval)
	}

	return result, nil
}

func (r RunResult) RenderText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Execution: %s\n", r.ExecutionID)
	fmt.Fprintf(&b, "Experiment: %s\n", r.Experiment)
	fmt.Fprintf(&b, "State Flow: %s\n", strings.Join(r.States, " -> "))
	fmt.Fprintf(&b, "Classification: %s\n", r.Evaluation.Classification)
	fmt.Fprintf(&b, "Reasoning: %s\n", r.Evaluation.Reasoning)
	if r.Evaluation.EarliestMetricAnomaly != "" {
		fmt.Fprintf(&b, "Earliest anomaly: %s\n", r.Evaluation.EarliestMetricAnomaly)
	}
	if len(r.Evaluation.AffectedDependencies) > 0 {
		fmt.Fprintf(&b, "Affected dependencies: %s\n", strings.Join(r.Evaluation.AffectedDependencies, ", "))
	}

	if r.Runbook != nil {
		fmt.Fprintf(&b, "\nGenerated Runbook Draft:\n%s\n", r.Runbook.Content)
	}
	if len(r.AlertRules) > 0 {
		fmt.Fprintf(&b, "\nGenerated Alert Rules:\n")
		for _, rule := range r.AlertRules {
			fmt.Fprintf(&b, "%s\n", rule)
		}
	}
	return b.String()
}
