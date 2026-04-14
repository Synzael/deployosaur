package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Experiment represents the user-authored Deployosaur experiment manifest.
type Experiment struct {
	APIVersion string             `yaml:"apiVersion"`
	Kind       string             `yaml:"kind"`
	Metadata   ExperimentMetadata `yaml:"metadata"`
	Spec       ExperimentSpec     `yaml:"spec"`
}

type ExperimentMetadata struct {
	Name string `yaml:"name"`
}

type ExperimentSpec struct {
	Target   ExperimentTarget `yaml:"target"`
	Fault    ExperimentFault  `yaml:"fault"`
	Duration string           `yaml:"duration"`
}

type ExperimentTarget struct {
	Service   string `yaml:"service"`
	Namespace string `yaml:"namespace"`
}

type ExperimentFault struct {
	Provider string                 `yaml:"provider"`
	Type     string                 `yaml:"type"`
	Config   map[string]interface{} `yaml:"config"`
}

func LoadExperiment(path string) (Experiment, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Experiment{}, fmt.Errorf("read experiment file: %w", err)
	}
	var e Experiment
	if err := yaml.Unmarshal(b, &e); err != nil {
		return Experiment{}, fmt.Errorf("parse experiment yaml: %w", err)
	}
	if err := e.Validate(); err != nil {
		return Experiment{}, err
	}
	return e, nil
}

func (e Experiment) Validate() error {
	if e.APIVersion == "" {
		return fmt.Errorf("apiVersion is required")
	}
	if e.Kind != "Experiment" {
		return fmt.Errorf("kind must be Experiment")
	}
	if e.Metadata.Name == "" {
		return fmt.Errorf("metadata.name is required")
	}
	if e.Spec.Target.Service == "" {
		return fmt.Errorf("spec.target.service is required")
	}
	if e.Spec.Target.Namespace == "" {
		return fmt.Errorf("spec.target.namespace is required")
	}
	if e.Spec.Fault.Provider == "" {
		return fmt.Errorf("spec.fault.provider is required")
	}
	if e.Spec.Fault.Type == "" {
		return fmt.Errorf("spec.fault.type is required")
	}
	if e.Spec.Duration == "" {
		return fmt.Errorf("spec.duration is required")
	}
	return nil
}
