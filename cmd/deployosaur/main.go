package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"deployosaur/internal/app"
	"deployosaur/internal/config"
	"deployosaur/internal/providers/fault"
	"deployosaur/internal/providers/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		printUsage()
		return errors.New("missing command")
	}

	switch os.Args[1] {
	case "run":
		return runExperiment(os.Args[2:])
	case "validate":
		return validateExperiment(os.Args[2:])
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", os.Args[1])
	}
}

func runExperiment(args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	experimentPath := fs.String("experiment", "", "Path to Deployosaur experiment YAML")
	baseline := fs.Duration("baseline", 15*time.Minute, "Baseline observation window")
	during := fs.Duration("during", 5*time.Minute, "Fault observation window")
	after := fs.Duration("after", 10*time.Minute, "Post-fault observation window")
	sloError := fs.Float64("slo-error", 0.01, "Maximum tolerated error-rate ratio (0-1)")
	sloLatencyMs := fs.Float64("slo-latency-ms", 250, "Maximum tolerated p99 latency in milliseconds")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *experimentPath == "" {
		return errors.New("-experiment is required")
	}

	exp, err := config.LoadExperiment(*experimentPath)
	if err != nil {
		return err
	}

	runner := app.Runner{
		FaultEngine:      fault.NewMockEngine(),
		TelemetrySource:  telemetry.NewMockSource(exp.Spec.Target.Service),
		RunbookGenerator: app.DefaultRunbookGenerator{},
		Clock:            time.Now,
	}

	request := app.RunRequest{
		Experiment:      exp,
		BaselineWindow:  *baseline,
		DuringWindow:    *during,
		AfterWindow:     *after,
		ErrorSLO:        *sloError,
		P99LatencySLOMs: *sloLatencyMs,
	}

	result, err := runner.Run(context.Background(), request)
	if err != nil {
		return err
	}

	fmt.Println(result.RenderText())
	return nil
}

func validateExperiment(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	experimentPath := fs.String("experiment", "", "Path to Deployosaur experiment YAML")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *experimentPath == "" {
		return errors.New("-experiment is required")
	}

	exp, err := config.LoadExperiment(*experimentPath)
	if err != nil {
		return err
	}
	if err := exp.Validate(); err != nil {
		return err
	}

	fmt.Printf("experiment %q is valid\n", exp.Metadata.Name)
	return nil
}

func printUsage() {
	fmt.Println(`deployosaur - chaos-to-reliability MVP CLI

Commands:
  run       Run one experiment lifecycle using configured providers
  validate  Validate Deployosaur experiment YAML

Examples:
  deployosaur validate -experiment examples/profile-db-latency.yaml
  deployosaur run -experiment examples/profile-db-latency.yaml`)
}
