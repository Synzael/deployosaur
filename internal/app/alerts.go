package app

import (
	"fmt"
	"strings"

	"deployosaur/internal/config"
	"deployosaur/internal/domain"
)

func GenerateAlertRules(experiment config.Experiment, eval domain.EvaluationResult) []string {
	service := experiment.Spec.Target.Service
	causeExpr := causeExpression(eval.EarliestMetricAnomaly, service)
	causeSummary := causeSummary(eval.EarliestMetricAnomaly)

	high := fmt.Sprintf(`groups:
- name: deployosaur-auto-generated
  rules:
  - alert: %sHighUserErrorRate
    expr: rate(http_requests_total{service="%s",status=~"5.."}[2m]) / rate(http_requests_total{service="%s"}[2m]) > 0.02
    for: 2m
    labels:
      severity: critical
      source: deployosaur
    annotations:
      summary: "User-facing error rate exceeded 2%% on %s"
      description: "Generated from experiment %s classified as %s"
      runbook_url: "https://wiki.internal/runbooks/%s"
`, safeName(service), service, service, service, experiment.Metadata.Name, eval.Classification, experiment.Metadata.Name)

	low := fmt.Sprintf(`groups:
- name: deployosaur-auto-generated
  rules:
  - alert: %sUnderlyingCauseWarning
    expr: %s
    for: 3m
    labels:
      severity: warning
      source: deployosaur
    annotations:
      summary: "%s"
      description: "Leading indicator for %s"
      runbook_url: "https://wiki.internal/runbooks/%s"
`, safeName(service), causeExpr, causeSummary, service, experiment.Metadata.Name)

	return []string{high, low}
}

func causeExpression(metric, service string) string {
	switch metric {
	case "dep_cpu_saturation":
		return fmt.Sprintf(`avg(container_cpu_usage_seconds_total{service="%s"}) > 0.85`, service)
	case "dep_queue_depth":
		return fmt.Sprintf(`max(app_dependency_queue_depth{service="%s"}) > 100`, service)
	case "p99_latency_ms":
		return fmt.Sprintf(`histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket{service="%s"}[5m])) by (le)) > 0.25`, service)
	default:
		return fmt.Sprintf(`rate(http_requests_total{service="%s",status=~"5.."}[2m]) / rate(http_requests_total{service="%s"}[2m]) > 0.01`, service, service)
	}
}

func causeSummary(metric string) string {
	switch metric {
	case "dep_cpu_saturation":
		return "Dependency CPU saturation is elevated"
	case "dep_queue_depth":
		return "Dependency queue depth is growing"
	case "p99_latency_ms":
		return "Service p99 latency is elevated"
	default:
		return "Underlying failure indicator is elevated"
	}
}

func safeName(s string) string {
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, "_", "")
	if s == "" {
		return "Service"
	}
	return upperFirst(s)
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
