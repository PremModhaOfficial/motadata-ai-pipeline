<!-- Generated: 2026-03-16T10:16:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# EKS Cluster Topology

## Cluster Overview

Single EKS cluster hosting 6 backend services + api-gateway. No Istio. Network isolation via
Kubernetes NetworkPolicy. TLS via cert-manager. Two deployment profiles: dev (cost-optimized)
and production (full HA).

| Property | Value |
|---|---|
| Cluster Name | `platform-{env}` |
| Kubernetes Version | 1.29 (managed upgrades) |
| Region | `us-east-1` (primary) |
| Control Plane | AWS-managed (3 AZ) |
| Ingress | NGINX Ingress Controller |
| GitOps | ArgoCD 2.10+ |
| Container Registry | Amazon ECR |
| Service Mesh | None (NetworkPolicy + cert-manager) |

---

## Deployment Profiles

### Production Profile

Three node groups separated by workload type.

#### Node Group: `app-services`

Hosts all Go backend services (identity, access-control, org-structure, notification,
account, tenant) and api-gateway.

| Property | Value |
|---|---|
| Instance Type | `m6i.large` (2 vCPU, 8 GiB) |
| Min Nodes | 2 |
| Max Nodes | 6 |
| Desired Nodes | 3 |
| Disk | 50 GiB gp3 |
| AZ Spread | us-east-1a, 1b, 1c |
| Labels | `node-role=app-services` |

#### Node Group: `nats-cluster`

Dedicated nodes for NATS JetStream StatefulSet. Separated to prevent noisy-neighbor
effects on messaging infrastructure.

| Property | Value |
|---|---|
| Instance Type | `m6i.large` (2 vCPU, 8 GiB) |
| Min Nodes | 3 |
| Max Nodes | 3 |
| Desired Nodes | 3 |
| Disk | 100 GiB gp3 |
| AZ Spread | us-east-1a, 1b, 1c (one per AZ) |
| Labels | `node-role=nats` |
| Taints | `dedicated=nats:NoSchedule` |

#### Node Group: `observability`

Hosts Prometheus, Grafana, Loki, Jaeger, and OTel Collector.

| Property | Value |
|---|---|
| Instance Type | `m6i.xlarge` (4 vCPU, 16 GiB) |
| Min Nodes | 1 |
| Max Nodes | 3 |
| Desired Nodes | 2 |
| Disk | 200 GiB gp3 |
| AZ Spread | us-east-1a, 1b |
| Labels | `node-role=observability` |
| Taints | `dedicated=observability:NoSchedule` |

### Dev/Staging Profile (Cost-Optimized)

Single node group, reduced replicas, smaller instances.

| Property | Dev | Staging |
|---|---|---|
| Node Group | `general` | `general` |
| Instance Type | `t3.large` (2 vCPU, 8 GiB) | `m6i.large` |
| Min/Max Nodes | 2 / 3 | 2 / 4 |
| NATS Nodes | 1 (no HA) | 3 |
| Observability | Single-node (Grafana + Prometheus only) | Full stack, 1 node |
| AZ Spread | Single AZ | 2 AZs |

---

## Namespace Layout

```
platform                # All 7 Go services (6 backend + api-gateway)
platform-nats           # NATS JetStream cluster
platform-observability  # Prometheus, Grafana, Loki, Jaeger, OTel Collector
platform-pgbouncer      # PgBouncer pods for tenant DB connection pooling
ingress-nginx           # NGINX Ingress Controller
argocd                  # ArgoCD deployment controller
cert-manager            # TLS certificate management
external-secrets        # AWS Secrets Manager operator
kube-system             # System components
```

Each namespace has:
- NetworkPolicy restricting cross-namespace traffic (default deny ingress)
- ResourceQuotas limiting CPU/memory per namespace
- LimitRanges setting default pod resource requests/limits

---

## Pod Resource Allocations (Production)

| Service | Replicas | CPU Req | CPU Lim | Mem Req | Mem Lim |
|---|---|---|---|---|---|
| api-gateway | 2 | 250m | 500m | 256Mi | 512Mi |
| identity-service | 2 | 250m | 500m | 256Mi | 512Mi |
| access-control-service | 2 | 250m | 500m | 256Mi | 512Mi |
| org-structure-service | 1 | 100m | 250m | 128Mi | 256Mi |
| notification-service | 1 | 100m | 250m | 128Mi | 256Mi |
| account-service | 1 | 100m | 250m | 128Mi | 256Mi |
| tenant-service | 1 | 100m | 250m | 128Mi | 256Mi |
| PgBouncer | 2 | 100m | 250m | 128Mi | 256Mi |

### Dev Profile Pod Resources

All services: 1 replica, 50m CPU request, 200m limit, 64Mi memory request, 256Mi limit.
PgBouncer: 1 replica.

---

## Horizontal Pod Autoscaling (HPA)

| Service | Min | Max | CPU Target | Custom Metric |
|---|---|---|---|---|
| api-gateway | 2 | 8 | 70% | `nats_request_reply_rps > 500` |
| identity-service | 2 | 8 | 70% | `nats_request_reply_rps > 500` |
| access-control-service | 2 | 8 | 70% | `nats_request_reply_rps > 1000` |
| org-structure-service | 1 | 4 | 70% | -- |
| notification-service | 1 | 6 | 60% | `nats_consumer_pending > 100` |
| account-service | 1 | 2 | 70% | -- |
| tenant-service | 1 | 2 | -- | -- |

**Dev profile HPA:** Disabled for all services (fixed 1 replica each).

---

## Pod Disruption Budgets (PDB) — Production Only

| Service | MinAvailable |
|---|---|
| api-gateway | 1 |
| identity-service | 1 |
| access-control-service | 1 |
| NATS JetStream | 2 |
| PgBouncer | 1 |

---

## Health Probes

All Go services expose NATS-based health checks. api-gateway additionally exposes
HTTP health endpoints for the NGINX Ingress health check path.

| Service | Readiness Probe | Liveness Probe | Startup Grace |
|---|---|---|---|
| api-gateway | `GET /healthz` (HTTP) | `GET /livez` (HTTP) | 15s |
| All backend services | NATS heartbeat subscription | NATS heartbeat subscription | 10s |
| PgBouncer | TCP port 6432 | TCP port 6432 | 5s |

Readiness verifies:
- NATS connection established
- Database connection pool reachable (for DB-connected services)
- PgBouncer reachable (for tenant-scoped services)

---

## Secrets Management

AWS Secrets Manager + External Secrets Operator (ESO) syncs into Kubernetes:

```
aws-secretsmanager://platform/{env}/
  +-- database/
  |   +-- control-plane        # tenant-service control-plane DB credentials
  |   +-- pgbouncer-admin      # PgBouncer admin credentials
  +-- nats/                    # NATS per-service credentials
  +-- cognito/                 # AWS Cognito client credentials
  +-- smtp/                    # SMTP provider credentials
```

Tenant database credentials are managed by tenant-service and stored per-tenant
in Secrets Manager at `platform/{env}/tenant/{tenant_id}/db`. PgBouncer reads
these dynamically. ESO polls every 5 minutes.

---

## Revision History

| Date | Run | Change |
|---|---|---|
| 2026-03-16 | 858978e0 | Full rewrite: no Istio, added api-gateway + tenant-service, PgBouncer namespace, deployment profiles (dev/prod), NATS health probes, tenant DB secrets |
| 2026-03-10 | 4f5f5de0 | Initial topology. 5 services, Istio mesh, 3 node groups |
