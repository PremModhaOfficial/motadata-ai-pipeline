# Architecture Constraints

## Non-Negotiable (Cannot be changed without executive approval)

### Language & Runtime
- All backend microservices MUST be written in Go 1.22+
- No Node.js, Python, or Java backend services
- Frontend is out of scope for this architecture phase

### Messaging
- NATS JetStream for ALL asynchronous messaging
- NOT Kafka, NOT RabbitMQ, NOT SQS
- NATS KV Store for lightweight key-value needs
- NATS Object Store for binary/attachment storage

### Data
- PostgreSQL 16 for ALL relational data storage
- NOT MySQL, NOT MongoDB for primary data
- Multi-tenant with hard data isolation (database-per-tenant)

### Authentication & Authorization
- AWS Cognito for authentication (OIDC, SSO, passwordless)
- OPA (Open Policy Agent) for authorization policy enforcement (RBAC/ABAC)
- JWT tokens for service-to-service auth propagation

### Infrastructure
- AWS as cloud provider (already committed)
- EKS for Kubernetes orchestration
- Container-based deployments only (no serverless for core services)

### Compliance
- SOC2 Type II compliance required
- GDPR compliance required (data residency, right to deletion)
- Audit trail for all data mutations

### Observability
- OpenTelemetry for instrumentation (traces, metrics, logs)
- Structured logging with Zap + otelzap bridge
- Tenant context propagation in all telemetry

## Preferences (Can be changed with strong rationale + ADR)

### Ingress & Network Security
- NGINX Ingress Controller for ingress routing
- Kubernetes NetworkPolicy for pod-to-pod network isolation
- cert-manager for TLS certificate management (auto-rotated internal certs)

### GitOps
- ArgoCD preferred for GitOps deployments
- Alternative: Flux (if ArgoCD overhead is too high)

### Kubernetes Manifests
- Helm preferred for manifest management
- Alternative: Kustomize (for simpler services)

### CI/CD
- GitHub Actions for CI pipelines
- Can be supplemented with other tools if justified

### Monitoring Stack
- Prometheus + Grafana for metrics
- Jaeger for distributed tracing
- Loki for log aggregation
- Alternatives acceptable if better fit is demonstrated
