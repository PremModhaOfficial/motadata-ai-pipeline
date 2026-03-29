---
name: openapi-spec-design
description: >
  OpenAPI 3.1 specification design patterns for multi-tenant microservice
  platforms. Defines standard response envelope, cursor-based pagination
  schema, error response format with RFC 7807 problem details, multi-tenant
  header propagation (X-Tenant-ID), AWS Cognito JWT bearer security scheme,
  URL path versioning (/v1/), rate limit response headers, and reusable
  component schemas. Targets Go 1.26+ services behind AWS ALB + Kubernetes
  Ingress on EKS with PostgreSQL 18. Keywords: OpenAPI, REST API, Swagger,
  response envelope, pagination, cursor, JWT, Cognito, rate limiting,
  multi-tenant, error handling, API versioning, YAML spec.
---

## IMPORTANT: API Gateway External Endpoints ONLY

OpenAPI specs are ONLY for the API Gateway's external-facing endpoints
exposed to clients outside the platform boundary. DO NOT use OpenAPI for
inter-service communication. All service-to-service communication uses
NATS JetStream with AsyncAPI 2.6 contracts instead. If you are designing
a contract between two internal services, use `/asyncapi-nats-design`.

## When to Activate

Activate when designing REST API contracts for the API Gateway's external
endpoints, writing OpenAPI specs for client-facing APIs, or defining
request/response schemas for the gateway layer.

Used by: api-designer, interface-designer.

## Versioning Strategy

All API paths use URL path versioning:

```
/v1/orders
/v1/products/{productId}
/v2/reports
```

Rules:
- Major version in URL path (`/v1/`, `/v2/`).
- Minor/patch changes are backward-compatible; no URL change.
- Deprecate previous version with `Sunset` header for 6 months minimum.
- Never expose internal implementation versions in the API.

## Standard Response Envelope

Every successful response wraps data in a consistent envelope.

```yaml
# components/schemas/Envelope.yaml
components:
  schemas:
    SuccessResponse:
      type: object
      required: [success, data]
      properties:
        success:
          type: boolean
          const: true
        data:
          description: The response payload.
        meta:
          $ref: "#/components/schemas/PaginationMeta"

    PaginationMeta:
      type: object
      properties:
        next_cursor:
          type: string
          nullable: true
          description: Opaque cursor for the next page. Null if no more results.
        prev_cursor:
          type: string
          nullable: true
        has_more:
          type: boolean
        total_count:
          type: integer
          format: int64
          description: >
            Approximate total. Omitted on expensive counts; present when
            X-Include-Count: true header is sent.
```

## Cursor-Based Pagination

Offset pagination is prohibited. All list endpoints use cursor pagination.

```yaml
# Query parameters for any list endpoint
parameters:
  - name: cursor
    in: query
    schema:
      type: string
    description: Opaque pagination cursor from a previous response.
  - name: limit
    in: query
    schema:
      type: integer
      minimum: 1
      maximum: 100
      default: 25
    description: Number of items per page.
  - name: sort
    in: query
    schema:
      type: string
      enum: [created_at, updated_at]
      default: created_at
  - name: order
    in: query
    schema:
      type: string
      enum: [asc, desc]
      default: desc
```

Cursor encoding: Base64-encoded JSON of `{"id":"<uuid>","sort_value":"<val>"}`.
Clients must treat cursors as opaque strings.

## Error Response Format (RFC 7807)

```yaml
components:
  schemas:
    ErrorResponse:
      type: object
      required: [success, error]
      properties:
        success:
          type: boolean
          const: false
        error:
          type: object
          required: [code, message]
          properties:
            code:
              type: string
              description: Machine-readable error code.
              example: "RESOURCE_NOT_FOUND"
            message:
              type: string
              description: Human-readable summary.
              example: "The requested resource does not exist."
            details:
              type: array
              items:
                type: object
                properties:
                  field:
                    type: string
                  reason:
                    type: string
              description: Field-level validation errors.
            trace_id:
              type: string
              description: Correlation ID for log lookup.
```

### Standard Error Codes

| HTTP | Code | When |
|------|------|------|
| 400 | VALIDATION_ERROR | Request body fails schema validation |
| 401 | UNAUTHORIZED | Missing or expired JWT |
| 403 | FORBIDDEN | Valid JWT but insufficient permissions |
| 404 | RESOURCE_NOT_FOUND | Entity does not exist for this tenant |
| 409 | CONFLICT | Optimistic locking version mismatch |
| 422 | BUSINESS_RULE_VIOLATION | Domain invariant violated |
| 429 | RATE_LIMIT_EXCEEDED | Tenant rate limit hit |
| 500 | INTERNAL_ERROR | Unhandled server error |

## Multi-Tenant Header Propagation

```yaml
components:
  parameters:
    TenantHeader:
      name: X-Tenant-ID
      in: header
      required: true
      schema:
        type: string
        format: uuid
      description: >
        Tenant identifier. Extracted from the JWT claim by the API gateway
        and forwarded to all downstream services via NATS message headers.
        Services MUST validate that X-Tenant-ID matches the JWT tenant claim.
```

The API Gateway propagates these headers to downstream services via NATS
message headers. Services must never trust a client-supplied X-Tenant-ID
without JWT validation.

## Security Scheme -- Cognito JWT

```yaml
components:
  securitySchemes:
    CognitoJWT:
      type: http
      scheme: bearer
      bearerFormat: JWT
      description: >
        AWS Cognito User Pool JWT. The `sub` claim identifies the user.
        Custom claim `custom:tenant_id` identifies the tenant. Token
        validation is performed at the API Gateway and again in each
        service middleware.

security:
  - CognitoJWT: []
```

Required JWT claims:

| Claim | Purpose |
|-------|---------|
| `sub` | User ID |
| `custom:tenant_id` | Tenant scope |
| `cognito:groups` | Role-based access |
| `exp` | Expiration check |
| `iss` | Issuer validation (Cognito User Pool URL) |

## Rate Limit Headers

Every response includes rate limit information:

```yaml
components:
  headers:
    X-RateLimit-Limit:
      schema:
        type: integer
      description: Max requests per window for this tenant.
    X-RateLimit-Remaining:
      schema:
        type: integer
      description: Remaining requests in the current window.
    X-RateLimit-Reset:
      schema:
        type: integer
      description: Unix timestamp when the window resets.
    Retry-After:
      schema:
        type: integer
      description: Seconds to wait before retrying (only on 429).
```

Rate limits are per-tenant, enforced at the API Gateway (Redis-backed).

## Examples

### GOOD: Complete Endpoint Definition

```yaml
paths:
  /v1/orders:
    get:
      operationId: listOrders
      summary: List orders for the authenticated tenant.
      tags: [Orders]
      security:
        - CognitoJWT: []
      parameters:
        - $ref: "#/components/parameters/TenantHeader"
        - name: cursor
          in: query
          schema:
            type: string
        - name: limit
          in: query
          schema:
            type: integer
            minimum: 1
            maximum: 100
            default: 25
        - name: status
          in: query
          schema:
            type: string
            enum: [pending, processing, shipped, delivered, cancelled]
      responses:
        "200":
          description: Paginated list of orders.
          headers:
            X-RateLimit-Limit:
              $ref: "#/components/headers/X-RateLimit-Limit"
            X-RateLimit-Remaining:
              $ref: "#/components/headers/X-RateLimit-Remaining"
            X-RateLimit-Reset:
              $ref: "#/components/headers/X-RateLimit-Reset"
          content:
            application/x-msgpack:
              schema:
                allOf:
                  - $ref: "#/components/schemas/SuccessResponse"
                  - type: object
                    properties:
                      data:
                        type: array
                        items:
                          $ref: "#/components/schemas/OrderSummary"
        "401":
          description: Unauthorized.
          content:
            application/x-msgpack:
              schema:
                $ref: "#/components/schemas/ErrorResponse"
        "429":
          description: Rate limit exceeded.
          headers:
            Retry-After:
              $ref: "#/components/headers/Retry-After"
          content:
            application/x-msgpack:
              schema:
                $ref: "#/components/schemas/ErrorResponse"

    post:
      operationId: createOrder
      summary: Create a new order.
      tags: [Orders]
      security:
        - CognitoJWT: []
      parameters:
        - $ref: "#/components/parameters/TenantHeader"
      requestBody:
        required: true
        content:
          application/x-msgpack:
            schema:
              $ref: "#/components/schemas/CreateOrderRequest"
      responses:
        "201":
          description: Order created.
          content:
            application/x-msgpack:
              schema:
                allOf:
                  - $ref: "#/components/schemas/SuccessResponse"
                  - type: object
                    properties:
                      data:
                        $ref: "#/components/schemas/Order"
        "400":
          description: Validation error.
          content:
            application/x-msgpack:
              schema:
                $ref: "#/components/schemas/ErrorResponse"
```

### BAD: Missing Envelope, No Auth, Offset Pagination

```yaml
# BAD: Raw array response, no security, offset pagination
paths:
  /orders:
    get:
      parameters:
        - name: page
          in: query
          schema:
            type: integer
        - name: pageSize
          in: query
          schema:
            type: integer
      responses:
        "200":
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: "#/components/schemas/Order"
```

### GOOD: API Gateway Go Handler Returning Standard Envelope (MsgPack)

**Note:** The API Gateway serializes ALL HTTP responses as MsgPack (`application/x-msgpack`).
Frontend clients MUST use `@msgpack/msgpack` (or equivalent) to decode responses.
`encoding/json` is FORBIDDEN for HTTP responses. Use `github.com/vmihailenco/msgpack/v5`.

```go
// internal/adapters/http/handler.go (API Gateway only)
// Response bodies are MsgPack-encoded, Content-Type: application/x-msgpack

func (h *ResourceHandler) List(w http.ResponseWriter, r *http.Request) {
    tenantID := r.Header.Get("X-Tenant-ID")
    if tenantID == "" {
        writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "missing X-Tenant-ID")
        return
    }

    cursor := r.URL.Query().Get("cursor")
    limit := parseLimit(r.URL.Query().Get("limit"), 25, 100)

    result, err := h.service.List(r.Context(), tenantID, cursor, limit)
    if err != nil {
        writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list resources")
        return
    }

    writeSuccess(w, http.StatusOK, result.Items, &PaginationMeta{
        NextCursor: result.NextCursor,
        HasMore:    result.HasMore,
    })
}
```

### BAD: Go Handler with Inconsistent Response Shape

```go
// BAD: Returns raw slice, no envelope, no tenant check, uses json.Encode (API Gateway)
func (h *ResourceHandler) List(w http.ResponseWriter, r *http.Request) {
    items, _ := h.repo.FindAll()
    json.NewEncoder(w).Encode(items) // WRONG: use msgpack.NewEncoder(w).Encode(items)
}

// BAD: HTTP handler in a domain service for inter-service call
// Domain services must NOT have HTTP business endpoints.
// Use NATS request-reply responders instead.
func (h *ResourceHandler) InternalGet(w http.ResponseWriter, r *http.Request) {
    // WRONG: This should be a NATS responder, not an HTTP handler
}
```

## Common Mistakes

1. **Using offset pagination.** Offset pagination breaks with concurrent
   inserts and is O(n) on large tables. Always use cursor-based pagination
   with an indexed sort column.

2. **Omitting X-Tenant-ID from every endpoint.** Every endpoint must
   include the tenant header parameter. Missing it causes cross-tenant
   data leaks when a downstream service defaults to no tenant filter.

3. **Returning raw arrays instead of the envelope.** Clients depend on
   `{ success, data, meta }` shape. Returning a bare array breaks client
   parsing and removes pagination metadata.

4. **Hardcoding error messages without error codes.** Clients need
   machine-readable codes (e.g., `RESOURCE_NOT_FOUND`) for branching logic.
   Human messages alone are not stable API surface.

5. **Forgetting rate limit headers on success responses.** Rate limit
   headers must appear on all responses (200, 201, etc.), not only on 429.
   Clients use them to implement client-side throttling.

6. **Using TIMESTAMP instead of TIMESTAMPTZ in date fields.** All datetime
   fields in request/response schemas must use ISO 8601 with timezone
   (`format: date-time`), matching PostgreSQL TIMESTAMPTZ storage.

7. **Using OpenAPI specs for inter-service contracts.** OpenAPI is for the
   API Gateway's external endpoints only. Inter-service communication
   contracts use AsyncAPI 2.6 with NATS JetStream subjects. If you are
   defining a contract between two internal services, use
   `/asyncapi-nats-design` instead.
