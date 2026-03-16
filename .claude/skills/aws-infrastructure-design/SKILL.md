---
name: aws-infrastructure-design
description: >
  AWS infrastructure design patterns for EKS-based multi-tenant
  microservice platforms. Covers EKS managed node groups with Karpenter
  autoscaling, VPC layout with public/private/data subnets across 3 AZs,
  Kubernetes NetworkPolicy for pod isolation, cert-manager for TLS,
  ALB Ingress Controller, RDS Aurora PostgreSQL 16 (Multi-AZ, r6g instances,
  encrypted), ElastiCache Redis cluster mode, NATS JetStream on EKS (Helm,
  3 replicas), IRSA, and cost estimation. Keywords: AWS, EKS, Kubernetes,
  Karpenter, VPC, ALB, NetworkPolicy, cert-manager, Aurora PostgreSQL,
  ElastiCache, Redis, NATS, IRSA.
---

## When to Activate

Activate when designing AWS infrastructure, planning EKS cluster topology,
configuring networking, sizing databases, or estimating cloud costs for a
multi-tenant platform.

Used by: infrastructure-architect, simulated-cto, simulated-sre.

## VPC Layout

### CIDR Allocation

```
VPC:               10.0.0.0/16   (65,536 IPs)

Public Subnets:    (ALB, NAT Gateway, Bastion)
  us-east-1a:      10.0.0.0/20   (4,096 IPs)
  us-east-1b:      10.0.16.0/20
  us-east-1c:      10.0.32.0/20

Private Subnets:   (EKS nodes, application workloads)
  us-east-1a:      10.0.64.0/18  (16,384 IPs)
  us-east-1b:      10.0.128.0/18
  us-east-1c:      10.0.192.0/18

Data Subnets:      (RDS, ElastiCache -- no internet access)
  us-east-1a:      10.0.48.0/22  (1,024 IPs)
  us-east-1b:      10.0.52.0/22
  us-east-1c:      10.0.56.0/22
```

### Subnet Design Rules

1. Private subnets get the largest CIDR blocks (EKS pod IPs consume
   addresses rapidly with VPC CNI).
2. Data subnets have no NAT gateway route -- completely isolated.
3. Each AZ has all three subnet tiers for HA.
4. Enable VPC Flow Logs to S3 for security auditing.

## EKS Cluster Configuration

### Node Group Design

| Node Group | Instance Types | Capacity | Min/Max | Purpose |
|------------|---------------|----------|---------|---------|
| system | m6i.large | On-Demand | 2/4 | CoreDNS, cert-manager, kube-system, monitoring |
| workload-ondemand | m6i.xlarge | On-Demand | 3/10 | Stateful services, NATS |
| workload-spot | m6i.xlarge, m5.xlarge, m5a.xlarge | Spot | 0/20 | Stateless services, batch |
| memory-optimized | r6i.xlarge | On-Demand | 1/4 | Analytics, report generation |

### Node Group Rules

1. **System node group** runs only infrastructure pods (taints + tolerations).
2. **On-Demand** for anything with persistent volumes or leader election.
3. **Spot** for stateless HTTP services (e.g., API gateway, read-heavy services).
4. Spot node groups use at least 3 instance types for availability.
5. Karpenter manages scaling (preferred over Cluster Autoscaler for flexibility).

```yaml
# GOOD: EKS managed node group with proper taints
# terraform/modules/eks/node_groups.tf (conceptual YAML)
system_node_group:
  instance_types: ["m6i.large"]
  capacity_type: ON_DEMAND
  scaling_config:
    min_size: 2
    max_size: 4
    desired_size: 2
  taints:
    - key: CriticalAddonsOnly
      effect: NO_SCHEDULE
  labels:
    node-role: system

workload_spot:
  instance_types: ["m6i.xlarge", "m5.xlarge", "m5a.xlarge"]
  capacity_type: SPOT
  scaling_config:
    min_size: 0
    max_size: 20
    desired_size: 3
  labels:
    node-role: workload
    capacity-type: spot
```

### Karpenter Autoscaling

Karpenter provisions right-sized nodes on demand, replacing the need for pre-defined node groups for workloads.

```yaml
# GOOD: Karpenter NodePool for workload pods
apiVersion: karpenter.sh/v1beta1
kind: NodePool
metadata:
  name: workload
spec:
  template:
    spec:
      requirements:
        - key: kubernetes.io/arch
          operator: In
          values: ["amd64"]
        - key: karpenter.sh/capacity-type
          operator: In
          values: ["on-demand", "spot"]
        - key: node.kubernetes.io/instance-type
          operator: In
          values: ["m6i.xlarge", "m5.xlarge", "m5a.xlarge", "m6a.xlarge"]
      nodeClassRef:
        name: default
  limits:
    cpu: "160"
    memory: "640Gi"
  disruption:
    consolidationPolicy: WhenUnderutilized
    expireAfter: 720h
---
apiVersion: karpenter.k8s.aws/v1beta1
kind: EC2NodeClass
metadata:
  name: default
spec:
  amiFamily: AL2
  subnetSelectorTerms:
    - tags:
        karpenter.sh/discovery: platform-cluster
  securityGroupSelectorTerms:
    - tags:
        karpenter.sh/discovery: platform-cluster
  role: KarpenterNodeRole-platform-cluster
```

Rules:
- System node group remains a managed node group (Karpenter manages workload scaling only).
- Set `consolidationPolicy: WhenUnderutilized` to bin-pack pods and reduce cost.
- Specify multiple instance types for Spot availability.
- Use `expireAfter` to rotate nodes periodically for security patching.

## Kubernetes Networking & TLS

### NetworkPolicy for Pod Isolation

```yaml
# GOOD: Default deny all ingress, then allow only required traffic
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny-all
  namespace: ordering
spec:
  podSelector: {}
  policyTypes:
    - Ingress
    - Egress
---
# GOOD: Allow ingress only from specific services and NATS
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-nats-and-api-gateway
  namespace: ordering
spec:
  podSelector:
    matchLabels:
      app: order-service
  policyTypes:
    - Ingress
    - Egress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: api-gateway
        - podSelector:
            matchLabels:
              app.kubernetes.io/name: nats
      ports:
        - port: 8080
          protocol: TCP
  egress:
    - to:
        - podSelector:
            matchLabels:
              app.kubernetes.io/name: nats
      ports:
        - port: 4222
          protocol: TCP
    - to:
        - namespaceSelector:
            matchLabels:
              name: data
      ports:
        - port: 5432
          protocol: TCP
        - port: 6379
          protocol: TCP
```

### cert-manager for TLS Certificates

```yaml
# GOOD: cert-manager ClusterIssuer with Let's Encrypt
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: platform-team@example.com
    privateKeySecretRef:
      name: letsencrypt-prod-key
    solvers:
      - http01:
          ingress:
            class: alb
---
# GOOD: Certificate for the API Gateway
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: api-gateway-cert
  namespace: api-gateway
spec:
  secretName: api-gateway-tls
  issuerRef:
    name: letsencrypt-prod
    kind: ClusterIssuer
  dnsNames:
    - api.platform.example.com
```

Rules:
- Default-deny NetworkPolicy in every namespace, then allow only required traffic.
- Use cert-manager for automated TLS certificate provisioning and rotation.
- All external traffic terminates TLS at the ALB or Kubernetes Ingress.
- Internal pod-to-pod communication for NATS uses NATS TLS configuration (not a sidecar proxy).

## Security Group Rules

### Principle of Least Privilege

| SG Name | Inbound | Source | Port |
|---------|---------|--------|------|
| alb-sg | HTTPS | 0.0.0.0/0 | 443 |
| eks-nodes-sg | All traffic | eks-nodes-sg (self) | all |
| eks-nodes-sg | TCP | alb-sg | 8080 |
| rds-sg | TCP | eks-nodes-sg | 5432 |
| elasticache-sg | TCP | eks-nodes-sg | 6379 |
| nats-sg | TCP | eks-nodes-sg | 4222, 6222, 8222 |

Rules:
- No security group allows 0.0.0.0/0 inbound except ALB on 443.
- Database SGs only accept connections from EKS node SG.
- All inter-node communication within EKS uses the self-referencing rule.

## ALB + Kubernetes Ingress

```
Internet --> ALB (TLS termination, WAF) --> Kubernetes Ingress --> API Gateway Pod
```

### Configuration Pattern

```yaml
# GOOD: AWS Load Balancer Controller annotations
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: api-gateway-ingress
  namespace: api-gateway
  annotations:
    kubernetes.io/ingress.class: alb
    alb.ingress.kubernetes.io/scheme: internet-facing
    alb.ingress.kubernetes.io/target-type: ip
    alb.ingress.kubernetes.io/certificate-arn: arn:aws:acm:us-east-1:ACCOUNT:certificate/CERT-ID
    alb.ingress.kubernetes.io/listen-ports: '[{"HTTPS":443}]'
    alb.ingress.kubernetes.io/ssl-policy: ELBSecurityPolicy-TLS13-1-2-2021-06
    alb.ingress.kubernetes.io/wafv2-acl-arn: arn:aws:wafv2:us-east-1:ACCOUNT:regional/webacl/platform-waf/ID
    alb.ingress.kubernetes.io/healthcheck-path: /healthz/ready
    alb.ingress.kubernetes.io/healthcheck-port: "8080"
spec:
  rules:
    - host: api.platform.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: api-gateway
                port:
                  number: 8080
```

The ALB routes external traffic to the API Gateway pod, which is the ONLY HTTP entry point. The API Gateway translates HTTP requests to NATS request-reply for downstream services. No sidecar proxy is used.

## RDS Aurora PostgreSQL Configuration

```yaml
# Production Aurora PostgreSQL 16
engine: aurora-postgresql
engine_version: "16.1"
instance_class: db.r6g.xlarge
instances:
  writer: 1
  readers: 2          # One per AZ for read replicas
storage:
  encrypted: true
  kms_key: alias/platform-rds-key
backup:
  retention_period: 14  # days
  preferred_window: "03:00-04:00"
parameters:
  shared_preload_libraries: "pg_stat_statements,auto_explain"
  log_min_duration_statement: 100  # ms -- log slow queries
  max_connections: 1000
  work_mem: "64MB"
  maintenance_work_mem: "512MB"
  effective_cache_size: "24GB"     # 75% of instance RAM
  random_page_cost: 1.1            # SSD storage
monitoring:
  enhanced_monitoring: true
  performance_insights: true
  cloudwatch_logs_exports: ["postgresql"]
multi_az: true
deletion_protection: true
```

### Connection Pooling

Use PgBouncer sidecar in each service pod (not a shared proxy) with
transaction-level pooling. Max pool size per service = 10 connections.

```go
// GOOD: Connection string with PgBouncer sidecar
dsn := fmt.Sprintf(
    "host=localhost port=6432 dbname=%s user=%s password=%s sslmode=disable "+
        "pool_max_conns=10 pool_min_conns=2",
    cfg.DBName, cfg.DBUser, cfg.DBPassword,
)
```

## ElastiCache Redis Configuration

```yaml
engine: redis
engine_version: "7.1"
node_type: cache.r6g.large
num_cache_clusters: 3     # 1 primary + 2 replicas across AZs
automatic_failover: true
at_rest_encryption: true
in_transit_encryption: true
auth_token: "${ssm:/platform/redis/auth-token}"
parameter_group:
  maxmemory-policy: volatile-lru
  notify-keyspace-events: ""
```

Usage in the platform:
- **Rate limiting**: Per-tenant sliding window counters.
- **Session cache**: Cognito token validation cache (5 min TTL).
- **Distributed locks**: Leader election for batch jobs.
- NOT for primary data storage. Redis is cache-only; PostgreSQL is source of truth.

## NATS JetStream Cluster on EKS

```yaml
# GOOD: NATS Helm values for production
nats:
  jetstream:
    enabled: true
    memStorage:
      enabled: true
      size: 2Gi
    fileStorage:
      enabled: true
      size: 20Gi
      storageClassName: gp3
  cluster:
    enabled: true
    replicas: 3
  resources:
    requests:
      cpu: "500m"
      memory: "2Gi"
    limits:
      cpu: "2"
      memory: "4Gi"
  affinity:
    podAntiAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        - labelSelector:
            matchLabels:
              app.kubernetes.io/name: nats
          topologyKey: topology.kubernetes.io/zone
  tolerations: []
  nodeSelector:
    node-role: workload
    capacity-type: on-demand
```

Rules:
- NATS pods run on **On-Demand** nodes (not Spot) due to statefulness.
- Pod anti-affinity ensures one NATS replica per AZ.
- File storage uses gp3 EBS volumes for JetStream persistence.

## IAM Roles for Service Accounts (IRSA)

Each microservice gets its own IAM role scoped to minimum permissions via the `eks.amazonaws.com/role-arn` annotation. Never share a single IAM role across services -- each role should permit only the AWS resources that service needs (e.g., an upload service: S3 bucket access, KMS decrypt; a notification service: SES send).

## Cost Estimation Methodology

### Monthly Cost Model (Production)

| Component | Spec | Est. Monthly |
|-----------|------|-------------|
| EKS Control Plane | 1 cluster | $73 |
| System Nodes | 2x m6i.large On-Demand | $140 |
| Workload Nodes (OD) | 3x m6i.xlarge On-Demand | $420 |
| Workload Nodes (Spot) | 5x m6i.xlarge avg | $350 |
| Aurora PostgreSQL | 1 writer + 2 readers r6g.xlarge | $1,650 |
| ElastiCache Redis | 3x cache.r6g.large | $780 |
| ALB | 1 ALB + LCUs | $50 |
| NAT Gateway | 3 AZs + data transfer | $300 |
| S3 + ECR | Storage + transfer | $100 |
| CloudWatch + Monitoring | Logs, metrics, traces | $200 |
| **Total** | | **~$4,063/mo** |

### Cost Optimization Levers

1. Use Spot for stateless workloads (40-60% savings).
2. Purchase Savings Plans for On-Demand baseline (30% savings).
3. Right-size Aurora after 30 days of Performance Insights data.
4. Enable S3 Intelligent-Tiering for object storage.
5. Set CloudWatch log retention to 30 days (not indefinite).

## Examples

### GOOD: Terraform Module Structure

```
terraform/
  environments/
    production/
      main.tf
      variables.tf
      backend.tf        # S3 + DynamoDB state locking
    staging/
      main.tf
  modules/
    vpc/
    eks/
    rds/
    elasticache/
    nats/
    irsa/
```

### BAD: Single-AZ Deployment Without Resource Limits

```yaml
# BAD: No topology spread, no resource limits, no health probes
spec:
  replicas: 1
  template:
    spec:
      containers:
        - name: my-service
          image: my-service:latest   # Mutable tag, no resource limits
```

Why it is wrong: Single replica, no `topologySpreadConstraints`, no resource requests/limits, no liveness/readiness probes, and mutable `latest` tag. Production deployments require 3+ replicas spread across AZs with immutable image tags.

## Common Mistakes

1. **Using a single NAT Gateway.** A single NAT Gateway is a single point
   of failure. Deploy one per AZ for HA and to avoid cross-AZ data
   transfer charges.

2. **Running NATS on Spot instances.** NATS JetStream stores persistent
   state. Spot termination causes leader election storms and potential
   data loss. Always use On-Demand for stateful workloads.

3. **Sharing one RDS instance across all services.** Each bounded context
   should use separate schemas. If using a shared Aurora cluster, enforce
   schema-level isolation with separate database users per service, each
   restricted to its own schema via `GRANT` privileges.

4. **Skipping pod topology spread constraints.** Without
   `topologySpreadConstraints`, Kubernetes may schedule all replicas in
   one AZ. An AZ outage then takes out 100% of the service.

5. **Using `latest` tag for container images.** The `latest` tag is
   mutable and makes rollbacks impossible. Always use immutable tags
   (git SHA or semver).

6. **Oversized node instances from day one.** Start with m6i.xlarge and
   right-size after observing actual resource utilization for 2-4 weeks.
   Use Kubernetes VPA recommendations as a guide.
