<!-- Generated: 2026-03-16T10:16:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Monthly AWS Cost Estimate

## Assumptions

- **Region:** us-east-1
- **Scale:** Small (up to 10 tenants, < 1000 concurrent users)
- **Pricing:** On-Demand (reserved instances noted separately)
- **Three environments:** dev, staging, prod

---

## Production Environment

### 1. EKS Control Plane

| Item | Cost |
|---|---|
| EKS cluster (1) | $73 |

### 2. EC2 Instances (Node Groups)

| Node Group | Instance | Count | Unit/mo | Monthly |
|---|---|---|---|---|
| app-services | m6i.large (2 vCPU, 8 GiB) | 3 | $70 | $210 |
| nats-cluster | m6i.large (2 vCPU, 8 GiB) | 3 | $70 | $210 |
| observability | m6i.xlarge (4 vCPU, 16 GiB) | 2 | $140 | $280 |
| **Subtotal** | | **8** | | **$700** |

### 3. RDS PostgreSQL

| Item | Spec | Monthly |
|---|---|---|
| Primary | db.r6g.large Multi-AZ | $280 |
| Storage | 100 GiB gp3 (auto-scale) | $12 |
| Backups | 100 GiB (7-day) | $10 |
| **Subtotal** | | **$302** |

### 4. ElastiCache Redis

| Item | Spec | Monthly |
|---|---|---|
| Primary | cache.r6g.medium | $55 |
| Replica | cache.r6g.medium | $55 |
| **Subtotal** | | **$110** |

### 5. Networking

| Item | Monthly |
|---|---|
| NAT Gateways (2) + data | $99 |
| ALB + LCUs | $80 |
| VPC Endpoints (6) | $44 |
| Data Transfer Out (~50 GiB) | $5 |
| **Subtotal** | **$228** |

### 6. Storage (EBS)

| Item | Size | Monthly |
|---|---|---|
| App nodes (3 x 50 GiB) | 150 GiB | $12 |
| NATS nodes (3 x 100 GiB) | 300 GiB | $24 |
| Observability (2 x 200 GiB) | 400 GiB | $32 |
| Prometheus PVC | 100 GiB | $8 |
| **Subtotal** | | **$76** |

### 7. CloudFront + S3 (Frontend)

| Item | Monthly |
|---|---|
| S3 (frontend assets + logs + Loki + audit) | $5 |
| CloudFront distribution | $3 |
| **Subtotal** | **$8** |

### 8. Security & Management

| Item | Monthly |
|---|---|
| AWS Secrets Manager (~30 secrets) | $12 |
| AWS WAF v2 (1 ACL + 5 rules) | $11 |
| Route 53 (1 hosted zone) | $1 |
| ACM certificates | $0 |
| **Subtotal** | **$24** |

### 9. AWS Cognito

| Item | Monthly |
|---|---|
| User Pool (< 50K MAU free tier) | $0 |

### 10. Observability (CloudWatch supplement)

| Item | Monthly |
|---|---|
| CloudWatch Logs overflow (~5 GiB) | $3 |
| CloudWatch custom metrics (~50) | $15 |
| **Subtotal** | **$18** |

### Production Total

| Category | Monthly |
|---|---|
| EKS Control Plane | $73 |
| EC2 (Node Groups) | $700 |
| RDS PostgreSQL | $302 |
| ElastiCache Redis | $110 |
| Networking | $228 |
| Storage (EBS) | $76 |
| CloudFront + S3 | $8 |
| Security & Management | $24 |
| Cognito | $0 |
| Observability (CW) | $18 |
| **Total (On-Demand)** | **$1,539/mo** |

---

## Staging Environment

| Category | Spec Differences | Monthly |
|---|---|---|
| EKS Control Plane | Same | $73 |
| EC2 | 1 node group: 3 x m6i.large | $210 |
| RDS | db.t4g.medium, Single-AZ, 50 GiB | $50 |
| ElastiCache | Single cache.t4g.small | $15 |
| Networking | 1 NAT GW, no VPC endpoints | $55 |
| Storage (EBS) | 3 x 50 GiB | $12 |
| CloudFront + S3 | Same config, less traffic | $3 |
| Security | Fewer secrets | $8 |
| Observability | Reduced stack | $5 |
| **Total** | | **$431/mo** |

---

## Dev Environment

| Category | Spec Differences | Monthly |
|---|---|---|
| EKS Control Plane | Same | $73 |
| EC2 | 1 node group: 2 x t3.large (burstable) | $60 |
| RDS | db.t4g.small, Single-AZ, 20 GiB | $25 |
| ElastiCache | Single cache.t4g.micro | $7 |
| Networking | 1 NAT GW, no VPC endpoints | $50 |
| Storage (EBS) | 2 x 50 GiB | $8 |
| CloudFront + S3 | Minimal | $2 |
| Security | Minimal secrets | $5 |
| Observability | Prometheus + Grafana only | $3 |
| **Total** | | **$233/mo** |

---

## All Environments Summary

| Environment | Monthly (On-Demand) |
|---|---|
| Dev | $233 |
| Staging | $431 |
| Production | $1,539 |
| **Combined** | **$2,203/mo** |

---

## Cost Optimization Opportunities

| Optimization | Savings/mo | When |
|---|---|---|
| Reserved Instances 1yr (EC2 app+nats) | ~$210 (30%) | After 3 months |
| Reserved Instances 1yr (RDS) | ~$85 (30%) | After schema stable |
| Spot for observability nodes | ~$140 (50%) | Acceptable for monitoring |
| Graviton instances (m7g) | ~$70 (10%) | Validate ARM64 Go builds |
| Single NAT GW (prod AZ 1c via 1a) | Already applied | -- |
| Shut down dev nights/weekends | ~$100 (43%) | Non-working hours |

**Optimized production estimate (RI + Spot + Graviton):** ~$1,050/mo
**Optimized combined (all envs):** ~$1,600/mo

---

## Scaling Cost Projections

| Scale | Tenants | Users | Prod Monthly |
|---|---|---|---|
| Small (current) | 1-10 | < 1K | $1,539 |
| Medium | 10-50 | 1-5K | $2,500-3,500 |
| Large | 50-200 | 5-20K | $5,000-8,000 |

Key cost drivers at scale:
- **RDS instance size** grows with tenant count (more databases = more connections)
- **EC2 nodes** scale with request volume (NATS throughput)
- **PgBouncer** may need more replicas at 50+ tenants
- **NATS storage** grows with event volume and retention
- **NAT Gateway** data transfer scales with outbound traffic

---

## Revision History

| Date | Run | Change |
|---|---|---|
| 2026-03-16 | 858978e0 | Full rewrite: 3-environment breakdown (dev $233, staging $431, prod $1,539), added CloudFront/S3 for frontend, added NATS-dedicated node group cost, dev/staging optimization profiles (SRE over-provisioning fix), shut-down savings for dev |
| 2026-03-10 | 4f5f5de0 | Single-environment estimate ($1,395). |
