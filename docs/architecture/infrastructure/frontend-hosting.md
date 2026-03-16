<!-- Generated: 2026-03-16T10:16:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Frontend SPA Hosting

## Overview

The React 18+ TypeScript SPA is served as static files via S3 + CloudFront CDN.
The frontend communicates exclusively with the api-gateway over HTTP REST and WebSocket.
No backend services are directly exposed to the frontend.

---

## Architecture

```
Browser
  |
  +-- Static assets (JS, CSS, images) --> CloudFront --> S3 Bucket
  |
  +-- API calls (/api/v1/*) ------------> CloudFront --> ALB --> api-gateway
  |
  +-- WebSocket (/ws) ------------------> ALB --> api-gateway
```

---

## S3 Bucket Configuration

| Property | Value |
|---|---|
| Bucket Name | `platform-frontend-{env}` |
| Versioning | Enabled |
| Encryption | SSE-S3 |
| Public Access | Blocked (CloudFront OAC only) |
| Lifecycle | Delete old versions after 30 days |

### Bucket Policy (CloudFront OAC)

```json
{
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "Service": "cloudfront.amazonaws.com" },
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::platform-frontend-{env}/*",
    "Condition": {
      "StringEquals": {
        "AWS:SourceArn": "arn:aws:cloudfront::ACCOUNT:distribution/DIST_ID"
      }
    }
  }]
}
```

---

## CloudFront Distribution

| Property | Prod | Dev |
|---|---|---|
| Domain | `app.platform.example.com` | `app.dev.platform.example.com` |
| Price Class | PriceClass_100 (US/EU) | PriceClass_100 |
| TLS | ACM cert (us-east-1) | ACM cert |
| HTTP/2 | Enabled | Enabled |
| WAF | None (WAF on ALB) | None |
| Logging | S3 access logs | Disabled |

### Origin Configuration

| Origin | Type | Path | Purpose |
|---|---|---|---|
| S3 (default) | S3 OAC | `/*` | Static SPA assets |
| ALB (API) | Custom | `/api/*` | API Gateway backend |

### Cache Behaviors

| Path | Origin | TTL | Cache Policy |
|---|---|---|---|
| `/api/*` | ALB | 0 (no cache) | Disabled (pass-through) |
| `/ws` | ALB | 0 | Disabled (WebSocket upgrade) |
| `/assets/*` | S3 | 1 year | Immutable (content-hashed) |
| `/index.html` | S3 | 0 (no-cache) | Must revalidate |
| `/*` (default) | S3 | 1 hour | Standard |

### SPA Routing

CloudFront custom error response to handle client-side routing:

| Error Code | Response Code | Response Page | TTL |
|---|---|---|---|
| 403 | 200 | `/index.html` | 0 |
| 404 | 200 | `/index.html` | 0 |

This ensures React Router handles all paths client-side.

---

## Multi-Tenant URL Strategy

Single domain for all tenants. Tenant context is determined by the JWT token, not the URL.

| URL | Purpose |
|---|---|
| `app.platform.example.com` | SPA entry point (all tenants) |
| `api.platform.example.com/api/v1/*` | API Gateway (all tenants) |

The JWT issued by Cognito contains the `tenant_id` claim. api-gateway extracts it and
routes to the correct tenant context. No subdomain-per-tenant needed for the prototype.

**Future option:** subdomain-per-tenant (`tenant1.app.platform.example.com`) can be
added via CloudFront Lambda@Edge that maps subdomain to tenant context.

---

## CI/CD Deployment

### Build and Deploy Pipeline (GitHub Actions)

```yaml
# Simplified -- actual pipeline in .github/workflows/
steps:
  - name: Build SPA
    run: npm run build  # Vite produces dist/ with content-hashed assets

  - name: Upload to S3
    run: |
      aws s3 sync dist/ s3://platform-frontend-{env}/ \
        --delete \
        --cache-control "public, max-age=31536000, immutable" \
        --exclude "index.html" \
        --exclude "*.json"

      aws s3 cp dist/index.html s3://platform-frontend-{env}/index.html \
        --cache-control "no-cache, no-store, must-revalidate"

  - name: Invalidate CloudFront
    run: |
      aws cloudfront create-invalidation \
        --distribution-id $DIST_ID \
        --paths "/index.html" "/"
```

Only `index.html` is invalidated because asset files are content-hashed and immutable.

---

## Cost Estimate (CloudFront + S3)

| Component | Prod/month | Dev/month |
|---|---|---|
| S3 Storage (~100 MB) | < $1 | < $1 |
| CloudFront (10 GB transfer, 100K requests) | ~$2 | < $1 |
| **Total** | **~$3** | **< $2** |

---

## Revision History

| Date | Run | Change |
|---|---|---|
| 2026-03-16 | 858978e0 | New file. S3 + CloudFront hosting, cache strategy, SPA routing, multi-tenant URL strategy, CI/CD deployment pipeline. |
