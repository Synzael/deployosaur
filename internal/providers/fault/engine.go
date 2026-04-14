package fault

import (
	"context"
	"fmt"
	"log"

	"deployosaur/internal/config"
)

// Engine abstracts fault injection (LitmusChaos/Toxiproxy in production).
type Engine interface {
	Inject(ctx context.Context, experiment config.Experiment) error
	Stop(ctx context.Context, experiment config.Experiment) error
	EmergencyStop(ctx context.Context) error
}

type MockEngine struct{}

func NewMockEngine() *MockEngine {
	return &MockEngine{}
}

func (m *MockEngine) Inject(_ context.Context, experiment config.Experiment) error {
	log.Printf("[mock-fault] injecting %s/%s on %s/%s", experiment.Spec.Fault.Provider, experiment.Spec.Fault.Type, experiment.Spec.Target.Namespace, experiment.Spec.Target.Service)
	return nil
}

func (m *MockEngine) Stop(_ context.Context, experiment config.Experiment) error {
	log.Printf("[mock-fault] stopping fault %s/%s", experiment.Spec.Fault.Provider, experiment.Spec.Fault.Type)
	return nil
}

func (m *MockEngine) EmergencyStop(_ context.Context) error {
	return fmt.Errorf("not implemented in mock: emergency stop")
}
