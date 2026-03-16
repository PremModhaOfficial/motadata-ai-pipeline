<!-- Generated: 2026-03-16T10:16:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Terraform Module Skeleton

## Overview

Infrastructure-as-Code for the platform on AWS. Modular Terraform structure with
per-environment configurations via `tfvars`. No Istio modules. Includes new modules
for CloudFront/S3 (frontend), PgBouncer, and tenant database management.

## Module Layout

```
terraform/
+-- environments/
|   +-- dev/
|   |   +-- main.tf              # Module invocations for dev
|   |   +-- terraform.tfvars     # Dev values (t3.large, single-AZ, etc.)
|   |   +-- backend.tf           # S3 backend for dev state
|   +-- staging/
|   |   +-- main.tf
|   |   +-- terraform.tfvars
|   |   +-- backend.tf
|   +-- prod/
|       +-- main.tf
|       +-- terraform.tfvars
|       +-- backend.tf
|
+-- modules/
|   +-- vpc/                     # VPC, subnets, NAT, IGW, VPC endpoints
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |
|   +-- eks/                     # EKS cluster, node groups, IAM roles
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |   +-- iam.tf               # IRSA roles for pod-level permissions
|   |
|   +-- rds/                     # RDS PostgreSQL (control-plane + tenant host)
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |   +-- parameter_group.tf   # Custom PG params for tenant workload
|   |
|   +-- elasticache/             # ElastiCache Redis/Valkey cluster
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |
|   +-- alb/                     # ALB, target groups, WAF, ACM cert
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |
|   +-- cloudfront/              # CloudFront distribution + S3 origin
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |
|   +-- s3/                      # S3 buckets (frontend, logs, Loki, audit)
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |
|   +-- secrets/                 # AWS Secrets Manager secrets
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |
|   +-- dns/                     # Route 53 hosted zone and records
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |
|   +-- observability/           # CloudWatch log groups, alarms
|   |   +-- main.tf
|   |   +-- variables.tf
|   |   +-- outputs.tf
|   |
|   +-- security/                # Security groups, NACLs
|       +-- main.tf
|       +-- variables.tf
|       +-- outputs.tf
|
+-- global/
    +-- state-bucket/            # S3 bucket + DynamoDB for TF state
    |   +-- main.tf
    +-- ecr/                     # ECR repositories per service
        +-- main.tf
```

## Module Descriptions

### `modules/vpc`

VPC with public/private subnets (3 AZs), NAT Gateways, IGW, route tables,
and optional VPC Endpoints.

| Variable | Default | Notes |
|---|---|---|
| `vpc_cidr` | `10.0.0.0/16` | |
| `az_count` | 3 | Prod=3, dev=1 |
| `enable_vpc_endpoints` | true | Disabled in dev |
| `nat_gateway_count` | 2 | Prod=2, dev/staging=1 |

### `modules/eks`

EKS cluster with managed node groups. Configures IRSA, EKS add-ons (CoreDNS,
kube-proxy, VPC-CNI, EBS CSI driver), and Cluster Autoscaler.

| Variable | Default | Notes |
|---|---|---|
| `cluster_version` | `1.29` | |
| `node_groups` | Map | Per-environment sizing |
| `enable_cluster_autoscaler` | true | |
| `enable_argo_rollouts` | true | Canary deployments |

### `modules/rds`

RDS PostgreSQL 16 instance. Hosts control-plane DB and all tenant databases.
Custom parameter group optimized for multi-database workload.

| Variable | Default | Notes |
|---|---|---|
| `instance_class` | `db.r6g.large` | Dev: `db.t4g.small` |
| `multi_az` | true | Dev/staging: false |
| `storage_gb` | 100 | Auto-scaling enabled |
| `max_storage_gb` | 500 | |
| `backup_retention_days` | 7 | Dev: 1 |

### `modules/elasticache`

ElastiCache Redis replication group for permission cache and session validation.

| Variable | Default | Notes |
|---|---|---|
| `node_type` | `cache.r6g.medium` | Dev: `cache.t4g.micro` |
| `num_replicas` | 1 | Dev: 0 |

### `modules/alb`

ALB with HTTPS listener (ACM cert), WAF v2, WebSocket support,
target group pointing to NGINX Ingress Controller.

| Variable | Default | Notes |
|---|---|---|
| `certificate_domain` | `*.platform.example.com` | |
| `enable_waf` | true | |
| `enable_websocket` | true | |

### `modules/cloudfront` (NEW)

CloudFront distribution with S3 origin (frontend SPA) and ALB origin (API).
Handles SPA routing with custom error responses.

| Variable | Default | Notes |
|---|---|---|
| `frontend_bucket_name` | `platform-frontend-{env}` | |
| `api_origin_domain` | ALB DNS | |
| `price_class` | `PriceClass_100` | US/EU only |

### `modules/s3` (UPDATED)

S3 buckets for frontend hosting, ALB logs, Loki chunks, audit logs.

| Variable | Default | Notes |
|---|---|---|
| `frontend_bucket` | true | New for SPA |
| `loki_bucket` | true | |
| `audit_bucket` | true | Glacier at 90d |
| `alb_log_bucket` | true | |

### `modules/security` (NEW)

Centralized security group definitions. Separated from individual modules
for clearer dependency management.

### `modules/secrets`

AWS Secrets Manager for DB credentials, NATS tokens, Cognito config, SMTP.
Includes tenant-scoped secret paths.

### `modules/dns`

Route 53 records: API (ALB alias) and frontend (CloudFront alias).

## Deployment Order

```
1.  global/state-bucket      # TF state backend
2.  global/ecr               # Container registries (7 services)
3.  modules/vpc              # Network foundation
4.  modules/security         # Security groups
5.  modules/rds              # Database (slow to provision)
6.  modules/elasticache      # Cache layer
7.  modules/eks              # Kubernetes cluster
8.  modules/alb              # Load balancer
9.  modules/s3               # Storage buckets
10. modules/cloudfront       # CDN for frontend
11. modules/secrets          # Secret injection
12. modules/dns              # DNS records
13. modules/observability    # CloudWatch resources
```

After Terraform: Helm/ArgoCD deploys NGINX Ingress, cert-manager, NATS,
PgBouncer, Argo Rollouts, observability stack, and application services.

## State Management

- State in S3 with DynamoDB locking
- Bucket: `platform-terraform-state-{account-id}`
- Lock table: `platform-terraform-locks`
- Separate state file per environment

## Tagging Convention

| Tag | Value |
|---|---|
| `Project` | `platform` |
| `Environment` | `dev` / `staging` / `prod` |
| `ManagedBy` | `terraform` |
| `Team` | `platform` |
| `CostCenter` | `{team-cost-center}` |

## ECR Repositories

```
global/ecr creates one repository per deployable unit:
- platform/api-gateway
- platform/identity-service
- platform/access-control-service
- platform/org-structure-service
- platform/notification-service
- platform/account-service
- platform/tenant-service
```

## Revision History

| Date | Run | Change |
|---|---|---|
| 2026-03-16 | 858978e0 | Full rewrite: added cloudfront module, security module, updated ECR for 7 services, parameter_group.tf for RDS, per-environment variable notes, Argo Rollouts in EKS module, removed Istio module references |
| 2026-03-10 | 4f5f5de0 | Initial skeleton. 9 modules. |
