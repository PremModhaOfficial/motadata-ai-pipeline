---
name: grafana-observability-stack
description: >
  Grafana observability stack deployment and configuration patterns for
  multi-tenant microservices. Covers OpenTelemetry Collector pipeline config,
  Prometheus remote-write from OTel Collector, Jaeger OTLP trace ingestion,
  Loki log aggregation via Promtail/OTel Collector, Grafana datasource
  provisioning, per-tenant dashboard templates, alerting rules, docker-compose
  dev stack, and Kubernetes Helm deployment. Keywords: Grafana, Prometheus,
  Jaeger, Loki, OpenTelemetry Collector, OTel Collector, observability, dashboard,
  alerting, docker-compose, Helm, Promtail, OTLP, metrics, traces, logs.
---

# Grafana Observability Stack

Deployment and configuration patterns for the Grafana-based observability
backend that collects metrics, traces, and logs from all Go microservices.

## When to Activate
- When designing the observability pipeline infrastructure
- When configuring docker-compose dev environment with Grafana stack
- When generating Kubernetes Helm values for observability
- When creating Grafana dashboards or alerting rules
- When reviewing observability completeness
- Used by: infrastructure-architect, deployment-generator, simulated-sre, observability-test-agent

## Architecture Overview

```
Services (OTel SDK)
    ↓ OTLP/gRPC
OpenTelemetry Collector
    ├── → Prometheus (metrics via remote-write)
    ├── → Jaeger (traces via OTLP)
    └── → Loki (logs via loki exporter)
            ↑
Grafana ← queries all three datasources
```

## OTel Collector Configuration

```yaml
# otel-collector-config.yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
      http:
        endpoint: 0.0.0.0:4318

processors:
  batch:
    send_batch_size: 1024
    timeout: 5s
  memory_limiter:
    check_interval: 1s
    limit_mib: 512
    spike_limit_mib: 128
  attributes:
    actions:
      - key: environment
        value: "${ENVIRONMENT}"
        action: upsert

exporters:
  prometheusremotewrite:
    endpoint: "http://prometheus:9090/api/v1/write"
    resource_to_telemetry_conversion:
      enabled: true

  otlp/jaeger:
    endpoint: "jaeger:4317"
    tls:
      insecure: true

  loki:
    endpoint: "http://loki:3100/loki/api/v1/push"
    default_labels_enabled:
      exporter: false
      job: true
    labels:
      attributes:
        service.name: "service"
        tenant_id: "tenant_id"
        level: "level"

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [memory_limiter, batch]
      exporters: [otlp/jaeger]
    metrics:
      receivers: [otlp]
      processors: [memory_limiter, batch]
      exporters: [prometheusremotewrite]
    logs:
      receivers: [otlp]
      processors: [memory_limiter, attributes, batch]
      exporters: [loki]
```

## Docker Compose Dev Stack

```yaml
# Add to docker-compose.yml under services:
  otel-collector:
    image: otel/opentelemetry-collector-contrib:0.96.0
    command: ["--config=/etc/otel-collector-config.yaml"]
    volumes:
      - ./config/otel-collector-config.yaml:/etc/otel-collector-config.yaml
    ports:
      - "4317:4317"   # OTLP gRPC
      - "4318:4318"   # OTLP HTTP
    depends_on:
      - jaeger
      - prometheus
      - loki

  prometheus:
    image: prom/prometheus:v2.51.0
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--web.enable-remote-write-receiver'
      - '--storage.tsdb.retention.time=7d'
    volumes:
      - ./config/prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus-data:/prometheus
    ports:
      - "9090:9090"

  jaeger:
    image: jaegertracing/all-in-one:1.55
    environment:
      COLLECTOR_OTLP_ENABLED: "true"
    ports:
      - "16686:16686"  # Jaeger UI
      - "4317"         # OTLP gRPC (internal)

  loki:
    image: grafana/loki:2.9.4
    command: -config.file=/etc/loki/loki-config.yaml
    volumes:
      - ./config/loki-config.yaml:/etc/loki/loki-config.yaml
      - loki-data:/loki
    ports:
      - "3100:3100"

  grafana:
    image: grafana/grafana:10.4.0
    environment:
      GF_SECURITY_ADMIN_PASSWORD: admin
      GF_AUTH_ANONYMOUS_ENABLED: "true"
      GF_AUTH_ANONYMOUS_ORG_ROLE: Admin
    volumes:
      - ./config/grafana/provisioning:/etc/grafana/provisioning
      - ./config/grafana/dashboards:/var/lib/grafana/dashboards
      - grafana-data:/var/lib/grafana
    ports:
      - "3000:3000"
    depends_on:
      - prometheus
      - jaeger
      - loki

volumes:
  prometheus-data:
  loki-data:
  grafana-data:
```

## Grafana Datasource Provisioning

```yaml
# config/grafana/provisioning/datasources/datasources.yaml
apiVersion: 1
datasources:
  - name: Prometheus
    type: prometheus
    access: proxy
    url: http://prometheus:9090
    isDefault: true
    jsonData:
      timeInterval: "15s"

  - name: Jaeger
    type: jaeger
    access: proxy
    url: http://jaeger:16686

  - name: Loki
    type: loki
    access: proxy
    url: http://loki:3100
    jsonData:
      derivedFields:
        - datasourceUid: jaeger
          matcherRegex: '"trace_id":"(\w+)"'
          name: TraceID
          url: "$${__value.raw}"
```

The Loki → Jaeger derived field links log lines to their traces via `trace_id`.

## Dashboard Provisioning

```yaml
# config/grafana/provisioning/dashboards/dashboards.yaml
apiVersion: 1
providers:
  - name: Default
    folder: Platform
    type: file
    options:
      path: /var/lib/grafana/dashboards
      foldersFromFilesStructure: true
```

## Standard Dashboard Templates

### Service Overview Dashboard
Every service gets a dashboard with these panels:
1. **Request Rate** — `rate({service}_request_total[5m])` by status
2. **Request Latency (p50/p95/p99)** — `histogram_quantile(0.99, rate({service}_request_duration_bucket[5m]))`
3. **Error Rate** — `rate({service}_error_total[5m])` by error_type
4. **In-flight Requests** — `{service}_inflight_requests`
5. **NATS Publish Latency** — `histogram_quantile(0.99, rate({service}_nats_publish_duration_bucket[5m]))`
6. **DB Query Latency** — `histogram_quantile(0.99, rate({service}_db_query_duration_bucket[5m]))`

All panels support `tenant_id` variable for per-tenant filtering.

### Grafana Dashboard Variable
```json
{
  "name": "tenant_id",
  "type": "query",
  "query": "label_values(tenant_id)",
  "includeAll": true,
  "allValue": ".*"
}
```

## Alerting Rules

```yaml
# config/prometheus-alerts.yml (loaded by Prometheus)
groups:
  - name: service-slos
    rules:
      - alert: HighErrorRate
        expr: rate(identity_error_total[5m]) / rate(identity_request_total[5m]) > 0.01
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "Error rate > 1% for {{ $labels.service }}"

      - alert: HighLatency
        expr: histogram_quantile(0.99, rate(identity_request_duration_bucket[5m])) > 500
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "p99 latency > 500ms for {{ $labels.service }}"
```

## Kubernetes Helm Values (Production)

```yaml
# OTel Collector via opentelemetry-collector Helm chart
opentelemetry-collector:
  mode: deployment
  replicas: 2
  config:
    receivers:
      otlp:
        protocols:
          grpc:
            endpoint: 0.0.0.0:4317
    exporters:
      prometheusremotewrite:
        endpoint: "http://prometheus-server:9090/api/v1/write"
      otlp/jaeger:
        endpoint: "jaeger-collector:4317"
        tls:
          insecure: true
      loki:
        endpoint: "http://loki-gateway:3100/loki/api/v1/push"
```

## Loki Configuration

```yaml
# config/loki-config.yaml
auth_enabled: false
server:
  http_listen_port: 3100
common:
  ring:
    kvstore:
      store: inmemory
    replication_factor: 1
  path_prefix: /loki
schema_config:
  configs:
    - from: "2024-01-01"
      store: tsdb
      object_store: filesystem
      schema: v13
      index:
        prefix: index_
        period: 24h
storage_config:
  filesystem:
    directory: /loki/chunks
limits_config:
  retention_period: 168h
```

## Examples

### GOOD
```yaml
# Service env vars point to OTel Collector, not directly to backends
OTEL_EXPORTER: otlp
OTEL_EXPORTER_OTLP_ENDPOINT: otel-collector:4317
```

### BAD
```yaml
# Service sends directly to Jaeger — bypasses OTel Collector pipeline
JAEGER_ENDPOINT: jaeger:14268
# No centralized processing, no metrics routing, no log collection
```

## Common Mistakes
1. **Services sending directly to Jaeger/Prometheus** — All telemetry MUST go through OTel Collector for centralized processing, batching, and routing.
2. **Missing Loki→Jaeger trace correlation** — Derived fields in Loki datasource config MUST map `trace_id` to Jaeger for log-to-trace linking.
3. **No tenant_id label on Loki logs** — Logs MUST include `tenant_id` label for per-tenant log filtering in Grafana.
4. **Prometheus scrape instead of remote-write** — With OTel Collector, use `prometheusremotewrite` exporter, not Prometheus scrape. Services do NOT expose `/metrics` endpoints.
5. **Missing volume persistence in docker-compose** — Prometheus, Loki, and Grafana data volumes MUST be defined to survive container restarts.
