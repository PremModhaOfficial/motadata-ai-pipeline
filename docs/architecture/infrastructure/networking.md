<!-- Generated: 2026-03-16T10:16:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Networking Architecture

## Design Principles

- No Istio. Network isolation via Kubernetes NetworkPolicy.
- TLS between pods via cert-manager with a private CA.
- HTTP exists only at the API Gateway ingress boundary (ALB -> NGINX -> api-gateway).
- All inter-service communication flows through NATS JetStream (no HTTP, no gRPC).
- api-gateway is the single HTTP entry point; it translates HTTP to NATS request-reply.

---

## VPC Design

| Property | Value |
|---|---|
| VPC Name | `platform-{env}-vpc` |
| CIDR | `10.0.0.0/16` (65,536 IPs) |
| Region | `us-east-1` |
| AZs | `us-east-1a`, `us-east-1b`, `us-east-1c` |
| DNS Hostnames | Enabled |
| DNS Resolution | Enabled |

---

## Subnet Layout

### Public Subnets (Internet-facing)

| Subnet | AZ | CIDR | Purpose |
|---|---|---|---|
| `public-1a` | us-east-1a | `10.0.1.0/24` | ALB, NAT Gateway |
| `public-1b` | us-east-1b | `10.0.2.0/24` | ALB, NAT Gateway |
| `public-1c` | us-east-1c | `10.0.3.0/24` | ALB |

### Private Subnets -- Application Tier

| Subnet | AZ | CIDR | Purpose |
|---|---|---|---|
| `private-app-1a` | us-east-1a | `10.0.10.0/23` | EKS worker nodes |
| `private-app-1b` | us-east-1b | `10.0.12.0/23` | EKS worker nodes |
| `private-app-1c` | us-east-1c | `10.0.14.0/23` | EKS worker nodes |

### Private Subnets -- Data Tier

| Subnet | AZ | CIDR | Purpose |
|---|---|---|---|
| `private-data-1a` | us-east-1a | `10.0.20.0/24` | RDS (control-plane + tenant DBs) |
| `private-data-1b` | us-east-1b | `10.0.21.0/24` | RDS, ElastiCache |
| `private-data-1c` | us-east-1c | `10.0.22.0/24` | RDS standby |

---

## Internet Connectivity

### NAT Gateways

| Environment | NAT Gateways | Rationale |
|---|---|---|
| prod | 2 (AZ 1a, 1b) | HA for outbound. AZ 1c routes via 1a. |
| staging | 1 (AZ 1a) | Cost optimization |
| dev | 1 (AZ 1a) | Cost optimization |

Outbound traffic needs: SMTP delivery, Cognito OIDC, ECR image pulls, AWS APIs.

---

## Ingress Architecture

```
Internet
    |
    v
+---------------------------+
|  CloudFront (frontend)    |  <-- Static SPA assets from S3
+---------------------------+

    |
    v
+---------------------------+
|  AWS ALB (API traffic)    |  <-- TLS termination (ACM cert)
+---------------------------+
    | HTTPS (port 443)
    v
+---------------------------+
|  NGINX Ingress Controller |  <-- Routes /api/* to api-gateway
+---------------------------+
    | ClusterIP
    v
+---------------------------+
|  api-gateway pod          |  <-- HTTP-to-NATS translation
|  (only HTTP listener)     |
+---------------------------+
    | NATS request-reply
    v
+---------------------------+
|  Backend services         |  <-- No HTTP listeners
|  (NATS subscribers only)  |
+---------------------------+
```

All HTTP traffic terminates at api-gateway. Backend services have zero HTTP listeners.

### ALB Configuration

| Property | Value |
|---|---|
| Type | Application Load Balancer |
| Scheme | Internet-facing |
| Subnets | public-1a, public-1b, public-1c |
| TLS | ACM certificate (`*.platform.example.com`) |
| Target Group | NGINX Ingress Controller (NodePort) |
| Health Check | `/healthz` on NGINX Ingress Controller |
| WAF | AWS WAF v2 (OWASP Core Rule Set) |
| Access Logs | S3 bucket (`platform-alb-logs-{env}`) |
| WebSocket | Enabled (sticky sessions for `/ws` path) |

### NGINX Ingress Routing

All HTTP routes point to api-gateway. NGINX does NOT route directly to backend services.

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: platform-api
  namespace: platform
  annotations:
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/proxy-read-timeout: "60"
    nginx.ingress.kubernetes.io/proxy-send-timeout: "60"
    nginx.ingress.kubernetes.io/websocket-services: "api-gateway"
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
spec:
  ingressClassName: nginx
  tls:
    - hosts:
        - "api.platform.example.com"
      secretName: platform-api-tls
  rules:
    - host: "api.platform.example.com"
      http:
        paths:
          - path: /api/v1
            pathType: Prefix
            backend:
              service:
                name: api-gateway
                port:
                  number: 8080
          - path: /ws
            pathType: Prefix
            backend:
              service:
                name: api-gateway
                port:
                  number: 8080
```

### Rate Limiting (NGINX Ingress Annotations)

| Endpoint Pattern | Rate Limit | Window |
|---|---|---|
| `/api/v1/auth/login` | 20 req | 1 min (per IP) |
| `/api/v1/auth/password-reset` | 5 req | 1 min (per IP) |
| `/api/v1/**` (authenticated) | 100 req | 1 min (per tenant) |

---

## Kubernetes NetworkPolicy

### Default Deny (All Namespaces)

Every namespace starts with a default-deny ingress policy.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny-ingress
  namespace: platform
spec:
  podSelector: {}
  policyTypes:
    - Ingress
```

### Allow: NGINX Ingress -> api-gateway Only

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-ingress-to-gateway
  namespace: platform
spec:
  podSelector:
    matchLabels:
      app: api-gateway
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: ingress-nginx
      ports:
        - port: 8080
```

### Allow: Platform Services -> NATS

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-platform-to-nats
  namespace: platform-nats
spec:
  podSelector:
    matchLabels:
      app: nats
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: platform
      ports:
        - port: 4222
```

### Allow: Platform Services -> PgBouncer

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-platform-to-pgbouncer
  namespace: platform-pgbouncer
spec:
  podSelector:
    matchLabels:
      app: pgbouncer
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: platform
      ports:
        - port: 6432
```

### Allow: OTel Collector Scraping

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-otel-scrape
  namespace: platform
spec:
  podSelector: {}
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: platform-observability
      ports:
        - port: 9090   # metrics port
```

---

## TLS via cert-manager (Replaces Istio mTLS)

### Private CA for Internal Traffic

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: platform-internal-ca
spec:
  selfSigned: {}
---
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: platform-internal-root
  namespace: cert-manager
spec:
  isCA: true
  commonName: platform-internal-ca
  secretName: platform-internal-ca-secret
  issuerRef:
    name: platform-internal-ca
    kind: ClusterIssuer
---
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: platform-ca-issuer
spec:
  ca:
    secretName: platform-internal-ca-secret
```

NATS cluster uses cert-manager certificates for client-to-server TLS.
Internal services do not use mTLS to each other (they only communicate via NATS).

### External TLS (Let's Encrypt)

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: platform-ops@example.com
    privateKeySecretRef:
      name: letsencrypt-prod-key
    solvers:
      - http01:
          ingress:
            class: nginx
```

---

## Security Groups

### EKS Worker Nodes SG

| Direction | Port | Source/Dest | Purpose |
|---|---|---|---|
| Inbound | All | Worker SG (self) | Pod-to-pod |
| Inbound | 443 | Cluster SG | API server to kubelet |
| Inbound | 30000-32767 | ALB SG | NodePort (NGINX Ingress) |
| Outbound | 5432 | Data SG | PostgreSQL (via PgBouncer) |
| Outbound | 6379 | Data SG | ElastiCache Redis |
| Outbound | 443 | 0.0.0.0/0 | AWS APIs, ECR, Cognito |
| Outbound | 587/465 | 0.0.0.0/0 | SMTP (notification-service) |

### RDS SG

| Direction | Port | Source/Dest | Purpose |
|---|---|---|---|
| Inbound | 5432 | Worker Nodes SG | PostgreSQL from PgBouncer |
| Inbound | 5432 | Bastion SG | Admin access |

### ALB SG

| Direction | Port | Source/Dest | Purpose |
|---|---|---|---|
| Inbound | 443 | 0.0.0.0/0 | HTTPS from internet |
| Inbound | 80 | 0.0.0.0/0 | HTTP redirect |
| Outbound | 30000-32767 | Worker Nodes SG | NGINX Ingress |

---

## VPC Endpoints

| Service | Type | Purpose |
|---|---|---|
| `ecr.api` | Interface | ECR API calls |
| `ecr.dkr` | Interface | Docker image pulls |
| `s3` | Gateway | ECR layers, logs, Loki |
| `secretsmanager` | Interface | Secrets retrieval |
| `sts` | Interface | IAM role assumption |
| `logs` | Interface | CloudWatch Logs |

**Dev profile:** VPC Endpoints disabled (uses NAT Gateway instead, simpler setup).

---

## DNS

Route 53 hosted zone for `platform.example.com`:

| Record | Type | Target |
|---|---|---|
| `api.platform.example.com` | A (alias) | ALB |
| `app.platform.example.com` | A (alias) | CloudFront (frontend SPA) |

---

## Encryption Summary

| Layer | Mechanism |
|---|---|
| External traffic | TLS 1.2+ at ALB (ACM cert) |
| NATS client connections | TLS via cert-manager (internal CA) |
| Data at rest (EBS) | AWS KMS (EKS managed key) |
| Data at rest (RDS) | AWS KMS (RDS managed key) |
| Data at rest (ElastiCache) | AWS KMS |
| Data at rest (S3) | SSE-S3 |
| Secrets | AWS Secrets Manager (KMS) |

---

## Revision History

| Date | Run | Change |
|---|---|---|
| 2026-03-16 | 858978e0 | Full rewrite: no Istio, NetworkPolicy-based isolation, NGINX routes only to api-gateway (not individual services), cert-manager for NATS TLS, WebSocket support, VPC endpoint toggle for dev |
| 2026-03-10 | 4f5f5de0 | Initial networking. NGINX routes to individual services via path prefix. |
