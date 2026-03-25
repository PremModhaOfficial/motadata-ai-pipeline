---
name: auth-middleware
description: >
  Authentication and authorization middleware patterns for Go
  microservices. Covers Cognito JWT validation (RS256, JWKS endpoint),
  JWKS key caching with periodic refresh, tenant ID extraction from
  JWT claims, OPA policy evaluation via REST API, middleware chain
  assembly (requestid, recovery, auth, tenant, ratelimit, handler),
  service-to-service auth (internal JWT), and context value propagation.
  Keywords: auth, JWT, Cognito, JWKS, OPA, middleware, tenant, RBAC,
  ABAC, mTLS, context, claims, ratelimit.
---

# Auth Middleware

Standardizes authentication and authorization across all microservices.
Every handler pipeline uses the same middleware chain for JWT validation,
tenant extraction, and OPA policy checks.

## When to Activate
- When implementing auth middleware for a service
- When integrating with Cognito JWKS for token validation
- When adding OPA-based authorization or designing middleware chain order
- Used by: api-designer, component-designer, simulated-security-architect

## Context Keys and Values

```go
package authctx

import ("context"; "github.com/google/uuid")

type contextKey string
const (
    tenantKey contextKey = "tenant_id"
    userKey   contextKey = "user_id"
    permsKey  contextKey = "permissions"
)

func WithTenantID(ctx context.Context, id uuid.UUID) context.Context { return context.WithValue(ctx, tenantKey, id) }
func TenantID(ctx context.Context) uuid.UUID { id, _ := ctx.Value(tenantKey).(uuid.UUID); return id }
func WithUserID(ctx context.Context, id uuid.UUID) context.Context { return context.WithValue(ctx, userKey, id) }
func UserID(ctx context.Context) uuid.UUID { id, _ := ctx.Value(userKey).(uuid.UUID); return id }
func WithPermissions(ctx context.Context, p []string) context.Context { return context.WithValue(ctx, permsKey, p) }
func Permissions(ctx context.Context) []string { p, _ := ctx.Value(permsKey).([]string); return p }
```

## JWKS Key Caching

```go
type JWKSCache struct {
    url    string
    mu     sync.RWMutex
    keys   map[string]*rsa.PublicKey
    client *http.Client
}

func NewJWKSCache(ctx context.Context, jwksURL string, refreshInterval time.Duration) *JWKSCache {
    cache := &JWKSCache{url: jwksURL, keys: make(map[string]*rsa.PublicKey), client: &http.Client{Timeout: 10 * time.Second}}
    _ = cache.refresh(ctx)
    go func() {
        ticker := time.NewTicker(refreshInterval)
        defer ticker.Stop()
        for { select { case <-ctx.Done(): return; case <-ticker.C: _ = cache.refresh(ctx) } }
    }()
    return cache
}

func (c *JWKSCache) GetKey(kid string) (*rsa.PublicKey, error) {
    c.mu.RLock(); defer c.mu.RUnlock()
    key, ok := c.keys[kid]
    if !ok { return nil, fmt.Errorf("key %s not found in JWKS cache", kid) }
    return key, nil
}
```

## JWT Validation Middleware

```go
func JWTAuth(jwks *auth.JWKSCache) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            header := r.Header.Get("Authorization")
            if !strings.HasPrefix(header, "Bearer ") {
                http.Error(w, `{"error":"missing bearer token"}`, http.StatusUnauthorized); return
            }
            token, err := jwt.Parse(strings.TrimPrefix(header, "Bearer "), func(t *jwt.Token) (any, error) {
                kid, _ := t.Header["kid"].(string); return jwks.GetKey(kid)
            }, jwt.WithValidMethods([]string{"RS256"}))
            if err != nil || !token.Valid {
                http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized); return
            }
            claims, _ := token.Claims.(jwt.MapClaims)
            tenantID, _ := uuid.Parse(claims["custom:tenant_id"].(string))
            userID, _ := uuid.Parse(claims["sub"].(string))
            ctx := authctx.WithTenantID(authctx.WithUserID(r.Context(), userID), tenantID)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

## OPA Policy Evaluation

```go
type OPAInput struct {
    TenantID string `json:"tenant_id"`
    UserID   string `json:"user_id"`
    Action   string `json:"action"`
    Resource string `json:"resource"`
}

type OPAClient struct { baseURL string; client *http.Client }

func NewOPAClient(baseURL string) *OPAClient {
    return &OPAClient{baseURL: baseURL, client: &http.Client{Timeout: 5 * time.Second}}
}

func (c *OPAClient) IsAllowed(ctx context.Context, input OPAInput) (bool, error) {
    body, _ := json.Marshal(map[string]any{"input": input})
    req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/data/authz/allow", bytes.NewReader(body))
    if err != nil { return false, fmt.Errorf("creating OPA request: %w", err) }
    req.Header.Set("Content-Type", "application/json")
    resp, err := c.client.Do(req)
    if err != nil { return false, fmt.Errorf("calling OPA: %w", err) }
    defer resp.Body.Close()
    var result struct { Result bool `json:"result"` }
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil { return false, err }
    return result.Result, nil
}
```

## Middleware Chain Assembly

Order matters -- apply outermost first:

```go
func buildHandler(jwks *auth.JWKSCache, appHandler http.Handler) http.Handler {
    h := appHandler
    h = middleware.RateLimit(100)(h)       // 5. Rate limiting
    h = middleware.TenantContext()(h)      // 4. Set DB/NATS tenant scope
    h = middleware.JWTAuth(jwks)(h)        // 3. Validate JWT, extract claims
    h = middleware.Recovery()(h)           // 2. Panic recovery
    h = middleware.RequestID()(h)          // 1. Assign request ID
    return h
}
```

## Service-to-Service Auth via JetStream Message Headers

For inter-service calls via NATS JetStream, auth context is propagated via
JetStream message headers instead of HTTP Authorization headers. There are no
HTTP calls between services -- all inter-service communication uses NATS
JetStream exclusively (`nc.Publish()` is FORBIDDEN (use `nc.Request()` for RPC or `js.PublishMsg()` for events)).

### NATS Auth Context Propagation

```go
// InjectAuthHeaders propagates auth context into JetStream message headers.
// This replaces HTTP Authorization headers for inter-service calls.
// Used with js.PublishMsg -- headers are set on *nats.Msg before publishing.
func InjectAuthHeaders(ctx context.Context, headers nats.Header) {
    if tenantID := authctx.TenantID(ctx); tenantID != uuid.Nil {
        headers.Set("Tenant-ID", tenantID.String())
    }
    if userID := authctx.UserID(ctx); userID != uuid.Nil {
        headers.Set("User-ID", userID.String())
    }
    if perms := authctx.Permissions(ctx); len(perms) > 0 {
        headers.Set("Permissions", strings.Join(perms, ","))
    }
}

// ExtractAuthContext reads auth context from JetStream message headers
// and returns a context with tenant, user, and permissions set.
// Used in JetStream QueueSubscribe handlers to extract auth from incoming messages.
func ExtractAuthContext(ctx context.Context, headers nats.Header) context.Context {
    if tid := headers.Get("Tenant-ID"); tid != "" {
        if id, err := uuid.Parse(tid); err == nil {
            ctx = authctx.WithTenantID(ctx, id)
        }
    }
    if uid := headers.Get("User-ID"); uid != "" {
        if id, err := uuid.Parse(uid); err == nil {
            ctx = authctx.WithUserID(ctx, id)
        }
    }
    if perms := headers.Get("Permissions"); perms != "" {
        ctx = authctx.WithPermissions(ctx, strings.Split(perms, ","))
    }
    return ctx
}
```

### Legacy: Internal Service JWT (for NATS credential bootstrapping only)

```go
func IssueInternalToken(serviceName string, signingKey []byte, ttl time.Duration) (string, error) {
    claims := jwt.MapClaims{
        "iss": "internal", "sub": serviceName, "internal_svc": true,
        "iat": time.Now().Unix(), "exp": time.Now().Add(ttl).Unix(),
    }
    return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(signingKey)
}
```

## Common Mistakes

1. **Wrong middleware order** -- Auth before tenant; recovery wraps all; request ID outermost.
2. **Not refreshing JWKS** -- Cognito rotates keys. Refresh every 1-6 hours.
3. **Hardcoding signing keys** -- Load from env vars or secrets manager.
4. **Skipping OPA on internal routes** -- Internal NATS JetStream calls still need authorization. Validate Tenant-ID and Permissions headers on JetStream QueueSubscribe message handlers.
5. **Large objects in context** -- Store only UUIDs and strings, not full profiles.
6. **Using HTTP Authorization headers between services** -- Inter-service auth context is propagated via JetStream message headers (Tenant-ID, User-ID, Permissions), not HTTP headers. HTTP auth headers are only used at the API Gateway for external client requests.
7. **Using core NATS for auth propagation** -- Auth headers must be set on JetStream messages published via `js.PublishMsg`. Core NATS `nc.Publish` and `nc.Publish()` is FORBIDDEN (use `nc.Request()` for RPC instead) -- they do not support the JetStream persistence and queue group delivery model.
