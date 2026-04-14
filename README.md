# Deployosaur MVP

Deployosaur is a chaos-to-reliability CLI that runs an experiment lifecycle, evaluates recovery behavior from telemetry, and produces reliability artifacts.

## Scope implemented

- CLI commands:
  - `deployosaur validate -experiment <path>`
  - `deployosaur run -experiment <path>`
- Experiment YAML parsing and validation.
- Lifecycle orchestration:
  - `DRAFT -> BASELINE_COLLECTION -> INJECTING_FAULT -> POST_FAULT_OBSERVATION -> EVALUATION -> ARTIFACT_GENERATION -> HUMAN_REVIEW`
- Recovery classification:
  - `FAILED`
  - `RECOVERED_GRACEFULLY`
  - `RECOVERED_PARTIALLY`
  - `RECOVERED_BY_ACCIDENT`
  - `HIDDEN_DEGRADATION`
- Z-score anomaly detection with sustained deviation requirement (3 consecutive scrapes).
- Runbook generation (Markdown) for non-failure outcomes.
- Alert rule generation (Prometheus YAML snippets) for `FAILED` and `HIDDEN_DEGRADATION` outcomes.
- Unit tests for classification outcomes.

## Run

```bash
go mod tidy
go run ./cmd/deployosaur validate -experiment examples/profile-db-latency.yaml
go run ./cmd/deployosaur run -experiment examples/profile-db-latency.yaml
```

## Current adapters

- Fault injection: `internal/providers/fault/MockEngine`
- Telemetry collection: `internal/providers/telemetry/MockSource`

These mock adapters are placeholders for:

- LitmusChaos/Toxiproxy integration
- Prometheus/OTel query integrations

## Next implementation targets

1. Replace `MockSource` with Prometheus API queries and 5s scrape-aware sampling.
2. Replace `MockEngine` with Kubernetes LitmusChaos CRD creation.
3. Add PostgreSQL persistence for experiment/execution/snapshot/evaluation/artifact models.
4. Wire LLM generation with strict prompt guardrails and approved snippet libraries.
5. Add GitOps PR flow for Terraform alert artifacts.
