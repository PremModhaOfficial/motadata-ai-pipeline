<!-- Generated: 2026-03-16T10:16:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Deployment Strategy & Disaster Recovery

## Deployment Strategy

### Argo Rollouts for Canary Deployments (Production)

Production deployments use Argo Rollouts with canary strategy for critical services
(api-gateway, identity-service, access-control-service). Non-critical services use
standard RollingUpdate.

#### Canary Deployment (Critical Services)

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Rollout
metadata:
  name: identity-service
  namespace: platform
spec:
  replicas: 2
  strategy:
    canary:
      canaryService: identity-service-canary
      stableService: identity-service-stable
      steps:
        - setWeight: 10
        - pause: { duration: 5m }
        - setWeight: 30
        - pause: { duration: 5m }
        - setWeight: 60
        - pause: { duration: 5m }
        - setWeight: 100
      analysis:
        templates:
          - templateName: success-rate
        startingStep: 1
        args:
          - name: service-name
            value: identity-service
---
apiVersion: argoproj.io/v1alpha1
kind: AnalysisTemplate
metadata:
  name: success-rate
spec:
  args:
    - name: service-name
  metrics:
    - name: success-rate
      interval: 60s
      successCondition: result[0] >= 0.95
      provider:
        prometheus:
          address: http://prometheus:9090
          query: |
            sum(rate(nats_request_reply_total{
              service="{{args.service-name}}",
              status="success"
            }[5m])) /
            sum(rate(nats_request_reply_total{
              service="{{args.service-name}}"
            }[5m]))
```

Note: Canary analysis uses NATS request-reply success rate (not HTTP metrics, since
backend services do not have HTTP endpoints).

#### Rolling Update (Non-Critical Services)

org-structure-service, notification-service, account-service, tenant-service:

```yaml
strategy:
  type: RollingUpdate
  rollingUpdate:
    maxUnavailable: 0
    maxSurge: 1
```

### Deployment Strategy by Service

| Service | Prod Strategy | Staging | Dev |
|---|---|---|---|
| api-gateway | Canary (Argo Rollouts) | RollingUpdate | Recreate |
| identity-service | Canary (Argo Rollouts) | RollingUpdate | Recreate |
| access-control-service | Canary (Argo Rollouts) | RollingUpdate | Recreate |
| org-structure-service | RollingUpdate | RollingUpdate | Recreate |
| notification-service | RollingUpdate | RollingUpdate | Recreate |
| account-service | RollingUpdate | RollingUpdate | Recreate |
| tenant-service | RollingUpdate | RollingUpdate | Recreate |
| NATS JetStream | OnDelete (manual) | OnDelete | Recreate |
| PgBouncer | RollingUpdate | RollingUpdate | Recreate |

### ArgoCD GitOps Configuration

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: platform-services
  namespace: argocd
spec:
  source:
    repoURL: https://github.com/org/platform-infra.git
    targetRevision: main
    path: k8s/overlays/{env}
  destination:
    server: https://kubernetes.default.svc
    namespace: platform
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    syncOptions:
      - CreateNamespace=true
    retry:
      limit: 3
      backoff:
        duration: 5s
        factor: 2
        maxDuration: 3m
```

---

## RTO/RPO Targets

### Definitions

- **RPO (Recovery Point Objective):** Maximum data loss tolerance
- **RTO (Recovery Time Objective):** Maximum downtime tolerance

### Component-Level Targets

| Component | RPO | RTO | Recovery Method |
|---|---|---|---|
| RDS PostgreSQL (control-plane) | 5 min | 15 min | Multi-AZ failover (automatic) |
| RDS PostgreSQL (tenant DBs) | 5 min | 30 min | PITR restore + PgBouncer reconfig |
| NATS JetStream | 0 (R=3 replication) | 5 min | Raft leader election (automatic) |
| ElastiCache Redis | N/A (cache) | 5 min | Replica promotion (automatic) |
| API Gateway | N/A (stateless) | 2 min | Pod restart (automatic) |
| Backend Services | N/A (stateless) | 2 min | Pod restart (automatic) |
| Frontend (CloudFront/S3) | N/A (static) | 0 | CDN serves from cache |
| NATS KV Store | 0 (R=3) | 5 min | Raft recovery |

### Service-Level Targets

| Service | Availability Target | Max Downtime/Month |
|---|---|---|
| api-gateway | 99.9% | 43 min |
| identity-service | 99.9% | 43 min |
| access-control-service | 99.9% | 43 min |
| org-structure-service | 99.5% | 3.6 hours |
| notification-service | 99.5% | 3.6 hours |
| account-service | 99.5% | 3.6 hours |
| tenant-service | 99.5% | 3.6 hours |

---

## Disaster Recovery Procedures

### Scenario 1: Single Pod Failure

**Detection:** Kubernetes liveness probe fails.
**Recovery:** Automatic. Kubernetes restarts the pod. PDB ensures minimum availability.
**RTO:** < 2 minutes.

### Scenario 2: Single AZ Failure

**Detection:** CloudWatch AZ health checks, pod scheduling failures.
**Recovery:**
1. EKS scheduler places pods on healthy AZ nodes (automatic)
2. RDS Multi-AZ failover promotes standby (automatic, ~60s)
3. NATS Raft elects new leader if old leader was in failed AZ (automatic)
4. No data loss (all stateful components have cross-AZ replication)
**RTO:** < 5 minutes. **RPO:** 0.

### Scenario 3: RDS Instance Failure

**Detection:** RDS event notification, PgBouncer connection errors.
**Recovery (Multi-AZ):**
1. RDS automatic failover to standby (~60 seconds)
2. PgBouncer detects new endpoint via DNS TTL (30s)
3. Services reconnect automatically
**Recovery (Single-AZ, dev/staging):**
1. Restore from latest automated backup (PITR)
2. Update PgBouncer configuration with new endpoint
3. Trigger PgBouncer RELOAD
**RTO:** 15 min (Multi-AZ), 30 min (PITR restore). **RPO:** 0 (Multi-AZ), 5 min (PITR).

### Scenario 4: NATS Cluster Failure

**Detection:** NATS health check, consumer lag spike, service health probes fail.
**Recovery (partial - 1 node lost):**
1. Raft automatically elects new leader (< 5s)
2. Streams continue with R-1 replicas
3. Replace failed node, data resyncs
**Recovery (full cluster loss):**
1. Restore NATS PVCs from EBS snapshots
2. Restart StatefulSet
3. Consumers resume from last acknowledged position
**RTO:** < 5 min (partial), 15 min (full). **RPO:** 0 (R=3 replication).

### Scenario 5: Tenant Database Corruption

**Detection:** Application errors, data integrity check failures.
**Recovery:**
1. Identify affected tenant via `tenant_id` in error logs
2. Suspend tenant (set status=suspended in control-plane DB)
3. Restore specific tenant DB from RDS PITR snapshot:
   - Create temporary RDS instance from snapshot
   - `pg_dump` the specific tenant database
   - `pg_restore` into production RDS
4. Update PgBouncer config if needed, RELOAD
5. Reactivate tenant
**RTO:** 30 min. **RPO:** 5 min.

### Scenario 6: Complete Region Failure

**For prototype scope:** Region failure is accepted risk. Recovery is manual.
1. Restore RDS from cross-region snapshot (monthly copies to us-west-2)
2. Deploy EKS cluster in DR region via Terraform
3. Restore NATS from EBS snapshots (if available) or accept message loss
4. Update DNS records to point to DR region
**RTO:** 4-6 hours. **RPO:** Up to 1 month (cross-region snapshot frequency).

**Future:** For production at scale, implement active-passive DR with continuous
cross-region RDS replication and automated failover.

---

## Pre-Deployment Checklist

Before every production deployment:
- [ ] All tests pass in staging (unit, integration, e2e)
- [ ] Database migrations tested on staging with production-like data
- [ ] Canary analysis template configured with correct metrics
- [ ] Rollback plan documented for the specific change
- [ ] On-call engineer aware of deployment window
- [ ] PgBouncer connection limits verified for tenant count

---

## Revision History

| Date | Run | Change |
|---|---|---|
| 2026-03-16 | 858978e0 | New file. Canary deployment via Argo Rollouts (fixes SRE-2 blocker from previous run), RTO/RPO targets (fixes SRE-3 blocker), DR procedures for 6 scenarios, ArgoCD GitOps config. |
