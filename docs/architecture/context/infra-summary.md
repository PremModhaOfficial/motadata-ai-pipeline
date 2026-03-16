<!-- Generated: 2026-03-16T10:20:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Infrastructure Architecture Summary

## Overview

AWS-hosted infrastructure for 6 backend Go services + api-gateway + React SPA on EKS.
No Istio. Network isolation via Kubernetes NetworkPolicy. TLS via cert-manager.
Database-per-tenant with PgBouncer connection pooling. NATS JetStream as sole inter-service
transport. Three environments: dev ($233/mo), staging ($431/mo), prod ($1,539/mo).

## EKS Cluster

- Single EKS cluster (K8s 1.29+) in us-east-1, 3 AZs
- **Prod: 3 node groups:**
  - `app-services` (m6i.large x3, min 2 / max 6) -- all 7 Go services + PgBouncer
  - `nats-cluster` (m6i.large x3, tainted) -- NATS JetStream StatefulSet
  - `observability` (m6i.xlarge x2, tainted) -- Prometheus, Grafana, Loki, Jaeger, OTel
- **Dev: 1 node group** (t3.large x2, single AZ)
- 9 namespaces: platform, platform-nats, platform-observability, platform-pgbouncer, ingress-nginx, argocd, cert-manager, external-secrets, kube-system

## Service Scaling (Production)

| Service | Replicas | HPA Trigger | Min/Max |
|---|---|---|---|
| api-gateway | 2 | CPU 70%, NATS RPS > 500 | 2/8 |
| identity-service | 2 | CPU 70%, NATS RPS > 500 | 2/8 |
| access-control-service | 2 | CPU 70%, NATS RPS > 1000 | 2/8 |
| org-structure-service | 1 | CPU 70% | 1/4 |
| notification-service | 1 | NATS consumer lag > 100 | 1/6 |
| account-service | 1 | CPU 70% | 1/2 |
| tenant-service | 1 | -- | 1/2 |

## Networking

- VPC `10.0.0.0/16` with public, private-app, private-data tiers (3 AZs)
- 2 NAT Gateways (prod), 1 (dev/staging)
- ALB with TLS (ACM) + WAF v2 + WebSocket support
- NGINX Ingress routes ALL HTTP to api-gateway only (not individual services)
- CloudFront + S3 for frontend SPA
- 6 VPC Endpoints (prod), none (dev)
- All services communicate via NATS only. No HTTP between services.

## NATS JetStream

- 3-node cluster (prod), 1-node (dev), file-based storage (50 GiB/node prod)
- **7 streams:** STREAM_IDENTITY, STREAM_ACCESS_CONTROL, STREAM_ORG_STRUCTURE, STREAM_NOTIFICATION, STREAM_ACCOUNT, STREAM_TENANT, STREAM_DLQ
- All event streams: WorkQueue retention, R=3 (prod), 7-day max age
- **14 durable pull consumers** with explicit ack
- **4 KV buckets:** permission-cache, session-cache, branding-cache, tenant-registry
- **1 Object Store:** account-logos
- Per-service NATS user permissions restrict publish/subscribe to owned subjects
- Subject naming follows `tenant.{tid}.<domain>.<entity>.<event>` (CONFIRMED by api-designer)

## Database (RDS PostgreSQL)

- Single RDS instance hosts control-plane DB + all tenant databases
- Prod: db.r6g.large Multi-AZ, 100 GiB gp3 (auto-scale to 500 GiB)
- Dev: db.t4g.small, Single-AZ, 20 GiB
- PgBouncer (2 pods prod, 1 dev) multiplexes connections: 5 conns/tenant (prod)
- Tenant provisioning automated by tenant-service: CREATE DATABASE + migrations + seed
- Coordinated migrations: batch of 5 tenants in parallel, rollback on failure

## Caching (ElastiCache Redis)

- Prod: cache.r6g.medium (1 primary + 1 replica)
- Dev: cache.t4g.micro (single node)
- Purpose: permission cache, session validation, branding cache overflow

## Frontend (CloudFront + S3)

- S3 bucket with OAC for static assets
- CloudFront: content-hashed assets cached 1 year, index.html no-cache
- SPA routing via custom error responses (403/404 -> /index.html)
- API calls proxied to ALB, WebSocket direct to ALB

## Deployment Strategy

- Critical services (api-gateway, identity, access-control): Canary via Argo Rollouts
- Non-critical services: RollingUpdate
- ArgoCD for GitOps, auto-sync with self-heal
- RTO/RPO: RPO 5 min (PITR), RTO 15 min (Multi-AZ failover)

## Observability

- OTel SDK -> OTel Collector (DaemonSet) -> Prometheus/Jaeger/Loki -> Grafana
- 8 dashboards including tenant overview and PgBouncer pool stats
- 10 alert rules with runbook stubs
- All telemetry carries `tenant_id`
- Audit: Loki + S3 (1-year for SOC2)

## Cost Summary

| Environment | Monthly (On-Demand) |
|---|---|
| Dev | $233 |
| Staging | $431 |
| Production | $1,539 |
| **Combined** | **$2,203** |
| **Optimized (RI+Spot+Graviton)** | **~$1,600** |

## Terraform

- 11 modules: vpc, eks, rds, elasticache, alb, cloudfront, s3, secrets, dns, observability, security
- Per-environment tfvars (dev/staging/prod)
- State in S3 with DynamoDB locking
- ECR repositories for 7 services

## Key Infrastructure Constraints for Other Agents

1. **All services connect to PostgreSQL via PgBouncer** (port 6432, not 5432 directly)
2. **No HTTP between services** -- NGINX Ingress routes only to api-gateway
3. **NATS is sole inter-service transport** -- design all service interactions as NATS request-reply or pub/sub
4. **Database-per-tenant** -- no tenant_id columns, TenantDBResolver routes to correct DB
5. **PgBouncer transaction pooling** -- prepared statements must use protocol-level binding, not named statements
6. **Migration orchestration** -- all schema changes must be backwards-compatible (tenant-service applies to all tenant DBs)
7. **Secrets via External Secrets Operator** -- services read from Kubernetes secrets, not AWS SDK directly

## Downstream Dependencies

- **api-designer:** Owns NATS subject naming. Subject hierarchy is flagged as assumption.
- **database-architect:** PgBouncer pooling constraints affect query patterns (no named prepared statements in transaction mode).
- **pattern-advisor:** Circuit breaker and retry patterns must account for NATS timeouts.
- **system-decomposer:** Tenant isolation strategy (database-per-tenant) is canonical from decomposition.

## Revision History

| Date | Change |
|---|---|
| 2026-03-16 (858978e0) | Full rewrite. No Istio (NetworkPolicy + cert-manager). Database-per-tenant with PgBouncer. Added api-gateway, tenant-service, frontend hosting. 3-environment cost breakdown. Deployment profiles. Canary deployments. RTO/RPO targets. DR procedures. Runbook stubs. |
| 2026-03-10 (4f5f5de0) | Initial infrastructure. 5 services, Istio mesh, single-env cost ($1,395). |
