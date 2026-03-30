---
name: dto-validation-design
description: >
  Guides design of request/response DTOs, field-level and cross-field validation,
  and input sanitization for Go 1.26+ APIs in a multi-tenant platform. DTOs serve
  two roles: HTTP request/response types for the API Gateway's external endpoints,
  and NATS message payloads (MsgPack-serialized) for inter-service communication. Covers
  go-playground/validator struct tags (required, min, max, oneof, uuid), custom
  cross-field validators, DTO-to-domain model mapping functions, standard MsgPack
  response envelope with error codes, cursor-based pagination DTOs, CloudEvents
  envelope (MsgPack-serialized) for NATS JetStream messages, and XSS/HTML sanitization patterns.
  Produces implementation-ready Go struct definitions with validation tags and
  mapping functions for PostgreSQL 18 backed services.
---

## When to Activate

Activate when designing or reviewing API request/response types, validation
rules, message contracts, or DTO-to-domain mapping logic.

**Triggers:**
- Defining HTTP request/response structs for the API Gateway
- Defining NATS message payload structs for inter-service communication
- Adding or reviewing validation tags on Go structs
- Designing cross-field validation rules
- Building DTO-to-domain or domain-to-DTO mappers
- Designing NATS JetStream message envelopes
- Implementing pagination or response envelope patterns
- Reviewing input sanitization for XSS prevention

**Scope:** DTOs serve as NATS message payloads for inter-service communication
and as HTTP request/response types for the API Gateway's external endpoints only.
There are no gRPC DTOs -- all inter-service communication uses NATS JetStream.

**Used by:** interface-designer, component-designer, api-designer

---

## Request DTO Pattern

Every API Gateway endpoint has a dedicated request DTO struct. HTTP DTOs live
in the `internal/adapters/http` package (API Gateway only). NATS message DTOs
live in `internal/adapters/nats` or `internal/application/dto`. There are no
gRPC DTOs -- inter-service communication uses NATS message payloads.

### Struct Definition with Validator Tags

```go
// CreateEntityRequest is the DTO for POST /api/v1/{entities}.
// TenantID is extracted from the JWT, never from the request body.
type CreateEntityRequest struct {
    Name        string   `json:"name"        validate:"required,min=1,max=255"`
    Description string   `json:"description" validate:"required,min=1,max=10000"`
    Priority    string   `json:"priority"    validate:"required,oneof=low medium high critical"`
    CategoryID  string   `json:"category_id" validate:"required,uuid"`
    OwnerID     string   `json:"owner_id"    validate:"omitempty,uuid"`
    Tags        []string `json:"tags"        validate:"max=20,dive,min=1,max=50"`
    Metadata    map[string]any `json:"metadata" validate:"omitempty"`
}
```

### Field-Level Validation Tag Reference

| Tag                  | Purpose                          | Example                     |
|----------------------|----------------------------------|-----------------------------|
| `required`           | Field must be present and non-zero | `validate:"required"`     |
| `omitempty`          | Skip validation if zero value    | `validate:"omitempty,uuid"` |
| `min=N`              | Minimum length (string) or value (number) | `validate:"min=1"`  |
| `max=N`              | Maximum length or value          | `validate:"max=255"`        |
| `oneof=a b c`        | Value must be one of the listed  | `validate:"oneof=low high"` |
| `uuid`               | Must be valid UUID format        | `validate:"uuid"`           |
| `email`              | Must be valid email              | `validate:"email"`          |
| `url`                | Must be valid URL                | `validate:"url"`            |
| `gte=N`              | Greater than or equal (numbers)  | `validate:"gte=0"`          |
| `lte=N`              | Less than or equal (numbers)     | `validate:"lte=100"`        |
| `dive`               | Validate each element in slice   | `validate:"dive,uuid"`      |

### Validation Execution

```go
import "github.com/go-playground/validator/v10"

// validate is a package-level singleton, safe for concurrent use.
var validate *validator.Validate

func init() {
    validate = validator.New(validator.WithRequiredStructEnabled())
    // Register custom validators at startup.
    _ = validate.RegisterValidation("no_html", noHTMLValidator)
    _ = validate.RegisterValidation("safe_text", safeTextValidator)
}

// ValidateRequest validates any DTO and returns structured errors.
func ValidateRequest(dto any) []FieldError {
    err := validate.Struct(dto)
    if err == nil {
        return nil
    }
    var fieldErrors []FieldError
    for _, fe := range err.(validator.ValidationErrors) {
        fieldErrors = append(fieldErrors, FieldError{
            Field:   fe.Field(),
            Tag:     fe.Tag(),
            Value:   fe.Value(),
            Message: humanReadableMessage(fe),
        })
    }
    return fieldErrors
}
```

---

## Cross-Field Validation

For rules spanning multiple fields, register custom validators.

```go
// Example: EndDate must be after StartDate.
func endDateAfterStart(fl validator.FieldLevel) bool {
    parent := fl.Parent()
    startField := parent.FieldByName("StartDate")
    endField := fl.Field()
    if startField.IsZero() || endField.IsZero() {
        return true // let 'required' handle missing fields
    }
    start := startField.Interface().(time.Time)
    end := endField.Interface().(time.Time)
    return end.After(start)
}

// Registration (in init or setup function):
// validate.RegisterValidation("after_start_date", endDateAfterStart)

// Usage on struct:
type ScheduleRequest struct {
    StartDate time.Time `json:"start_date" validate:"required"`
    EndDate   time.Time `json:"end_date"   validate:"required,after_start_date"`
}
```

### Common Cross-Field Rules

| Rule                        | Fields Involved              | Condition                           |
|-----------------------------|------------------------------|-------------------------------------|
| `after_start_date`          | StartDate, EndDate           | EndDate > StartDate                 |
| `completion_note_required`  | Status, CompletionNote       | If Status=completed, note required  |
| `wait_reason_required`      | Status, WaitReason           | If Status=waiting, reason required  |
| `level_within_bounds`       | Priority, EscalationLevel    | Level <= max allowed for priority   |

---

## DTO to Domain Mapping

DTOs and domain models are separate types. Mapping functions convert between them
explicitly. Never reuse domain models as DTOs or vice versa.

```go
// ToDomain converts a CreateEntityRequest DTO to a domain Entity.
// TenantID comes from the authenticated context, not the DTO.
func (r CreateEntityRequest) ToDomain(tenantID, createdBy string) domain.Entity {
    return domain.Entity{
        ID:          uuid.New().String(),
        TenantID:    tenantID,
        Name:        sanitize.StripTags(r.Name),
        Description: sanitize.StripTags(r.Description),
        Priority:    domain.Priority(r.Priority),
        CategoryID:  r.CategoryID,
        OwnerID:     r.OwnerID,
        Tags:        r.Tags,
        Status:      domain.StateCreated,
        CreatedBy:   createdBy,
        CreatedAt:   time.Now().UTC(),
        UpdatedAt:   time.Now().UTC(),
    }
}

// FromDomain converts a domain Entity to an EntityResponse DTO.
func EntityResponseFromDomain(e domain.Entity) EntityResponse {
    return EntityResponse{
        ID:          e.ID,
        Name:        e.Name,
        Description: e.Description,
        Priority:    string(e.Priority),
        Status:      string(e.Status),
        OwnerID:     e.OwnerID,
        CreatedAt:   e.CreatedAt,
        UpdatedAt:   e.UpdatedAt,
    }
}
```

---

## Standard Response Envelope

All API responses use a consistent envelope format.

```go
// Response is the standard API response envelope.
type Response[T any] struct {
    Success bool        `json:"success"`
    Data    T           `json:"data,omitempty"`
    Error   *ErrorBody  `json:"error,omitempty"`
    Meta    *Pagination `json:"meta,omitempty"`
}

// ErrorBody provides structured error information.
type ErrorBody struct {
    Code    string       `json:"code"`              // machine-readable: "ENTITY_NOT_FOUND"
    Message string       `json:"message"`           // human-readable
    Details []FieldError `json:"details,omitempty"` // per-field validation errors
}

// FieldError describes a single field validation failure.
type FieldError struct {
    Field   string `json:"field"`
    Tag     string `json:"tag"`
    Value   any    `json:"value,omitempty"`
    Message string `json:"message"`
}
```

### Success Response

```json
{
  "success": true,
  "data": { "id": "uuid", "name": "..." },
  "meta": null
}
```

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Request validation failed",
    "details": [
      { "field": "Name", "tag": "required", "message": "Name is required" }
    ]
  }
}
```

---

## Cursor-Based Pagination

Use cursor-based pagination for all list endpoints. Never use OFFSET-based
pagination (performance degrades on large tables).

```go
// PaginationRequest captures cursor-based pagination parameters.
type PaginationRequest struct {
    Cursor    string `json:"cursor"     validate:"omitempty,base64"`
    Limit     int    `json:"limit"      validate:"omitempty,gte=1,lte=100"`
    SortBy    string `json:"sort_by"    validate:"omitempty,oneof=created_at updated_at priority"`
    SortOrder string `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// Pagination is included in list response envelopes.
type Pagination struct {
    NextCursor string `json:"next_cursor,omitempty"`
    PrevCursor string `json:"prev_cursor,omitempty"`
    HasMore    bool   `json:"has_more"`
    Total      *int64 `json:"total,omitempty"` // optional, expensive to compute
}

// DefaultLimit returns the limit with a default of 25.
func (p PaginationRequest) DefaultLimit() int {
    if p.Limit == 0 {
        return 25
    }
    return p.Limit
}
```

---

## CloudEvents NATS Message Envelope

All NATS JetStream messages use the CloudEvents 1.0 specification, serialized as MsgPack.
**MsgPack is the SOLE wire format for ALL inter-service NATS communication.** `encoding/json` is FORBIDDEN for NATS payloads. Use `github.com/vmihailenco/msgpack/v5`.

```go
// CloudEvent is the standard envelope for all NATS messages.
// Serialized as MsgPack — NOT JSON. Use msgpack.Marshal/Unmarshal.
type CloudEvent[T any] struct {
    SpecVersion     string    `msgpack:"specversion"`               // "1.0"
    Type            string    `msgpack:"type"`                      // "com.example.entity.created"
    Source          string    `msgpack:"source"`                    // "/services/entity-service"
    ID              string    `msgpack:"id"`                        // unique event ID (UUID)
    Time            time.Time `msgpack:"time"`                      // ISO 8601
    DataContentType string    `msgpack:"datacontenttype"`           // "application/x-msgpack"
    Subject         string    `msgpack:"subject,omitempty"`         // NATS subject
    TenantID        string    `msgpack:"tenantid"`                  // multi-tenant context
    Data            T         `msgpack:"data"`                      // typed payload
}

// NATS subject pattern: tenant.{tenant_id}.{service}.{entity}.{action}
// Example: tenant.abc123.order-service.order.created
// All NATS messages use JetStream js.PublishMsg -- `nc.Publish()` is FORBIDDEN (use `nc.Request()` for RPC or `js.PublishMsg()` for events).
// Reply-topic messages (request-reply pattern) also use CloudEvents format.
```

---

## Input Sanitization

### HTML/XSS Prevention

Sanitize all user-provided text fields before storage. Use `bluemonday` for
HTML stripping.

```go
import "github.com/microcosm-cc/bluemonday"

var textPolicy = bluemonday.StrictPolicy() // strips ALL HTML

// StripTags removes all HTML tags from input.
func StripTags(input string) string {
    return textPolicy.Sanitize(input)
}

// Custom validator for no-HTML fields.
func noHTMLValidator(fl validator.FieldLevel) bool {
    value := fl.Field().String()
    stripped := textPolicy.Sanitize(value)
    return value == stripped // fails if HTML was present
}
```

### Where to Sanitize

- **Request DTOs:** Sanitize in `ToDomain()` mapping functions
- **Never sanitize in domain layer** (domain should receive clean data)
- **Never sanitize on output** (sanitize on input, escape on output)
- **Log sanitized values** to avoid log injection

---

## Examples

### GOOD

```go
// Separate DTO from domain model, with validation tags.
type UpdateEntityRequest struct {
    Name       *string `json:"name"       validate:"omitempty,min=1,max=255,no_html"`
    Priority   *string `json:"priority"   validate:"omitempty,oneof=low medium high critical"`
    OwnerID    *string `json:"owner_id"   validate:"omitempty,uuid"`
}

// TenantID from context, not from request body.
func (h *EntityHandler) Update(w http.ResponseWriter, r *http.Request) {
    tenantID := middleware.TenantIDFromContext(r.Context())
    var req UpdateEntityRequest
    if err := msgpack.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, ErrInvalidJSON)
        return
    }
    if errs := ValidateRequest(req); errs != nil {
        writeValidationError(w, errs)
        return
    }
    // ...proceed with validated, tenant-scoped request
}
```

```go
// Cursor-based pagination with response envelope.
func (h *EntityHandler) List(w http.ResponseWriter, r *http.Request) {
    tenantID := middleware.TenantIDFromContext(r.Context())
    page := PaginationRequest{
        Cursor: r.URL.Query().Get("cursor"),
        Limit:  parseIntOrDefault(r.URL.Query().Get("limit"), 25),
    }
    entities, nextCursor, hasMore, err := h.svc.ListEntities(r.Context(), tenantID, page)
    if err != nil {
        writeError(w, err)
        return
    }
    writeJSON(w, Response[[]EntityResponse]{
        Success: true,
        Data:    mapSlice(entities, EntityResponseFromDomain),
        Meta:    &Pagination{NextCursor: nextCursor, HasMore: hasMore},
    })
}
```

### BAD

```go
// BAD: Reusing domain model as DTO (leaks internal fields).
type Entity struct {
    ID       string `json:"id" db:"id"`
    TenantID string `json:"tenant_id" db:"tenant_id"` // exposed to client!
    // internal fields leaked...
}

// BAD: TenantID accepted from request body (security vulnerability).
type CreateEntityRequest struct {
    TenantID string `json:"tenant_id" validate:"required,uuid"` // NEVER from body
    Name     string `json:"name"`
}

// BAD: No validation, no sanitization.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
    var e Entity
    msgpack.NewDecoder(r.Body).Decode(&e)  // no error check
    h.db.Insert(e)                       // no validation, no sanitization
}

// BAD: OFFSET-based pagination on large table.
type ListRequest struct {
    Page   int `json:"page"`   // OFFSET = (page-1) * limit -- degrades at scale
    Limit  int `json:"limit"`
}

// BAD: Inconsistent response format (no envelope).
func writeResponse(w http.ResponseWriter, data any) {
    msgpack.NewEncoder(w).Encode(data) // raw data, no success/error wrapper
}
```

---

## Common Mistakes

1. **Using domain models as DTOs.** Domain models contain internal fields
   (TenantID, audit columns, soft-delete flags) that must not be exposed to
   API consumers. Always define separate DTO structs and use explicit mapping
   functions.

2. **Accepting TenantID from the request body.** TenantID must always be
   extracted from the authenticated JWT token via middleware, never from the
   request payload. Accepting it from the body enables tenant impersonation
   attacks.

3. **Skipping input sanitization.** All user-provided text fields must be
   stripped of HTML tags before storage to prevent stored XSS. Use
   `bluemonday.StrictPolicy()` in the DTO-to-domain mapping layer, not in
   the domain layer itself.

4. **Using OFFSET pagination for list endpoints.** OFFSET-based pagination
   performs a sequential scan of skipped rows, degrading on large tables.
   Use cursor-based pagination with indexed columns (created_at, id) for
   consistent performance.

5. **Returning raw errors to API consumers.** Never expose internal error
   messages, stack traces, or database errors in API responses. Map all
   errors to structured `ErrorBody` responses with machine-readable codes
   and human-readable messages that do not leak implementation details.

6. **Forgetting `dive` tag on slice fields.** When validating slices of
   values (e.g., `[]string` tags), the `dive` tag is required to validate
   each element. Without it, only the slice length is checked, not the
   content of individual elements.
