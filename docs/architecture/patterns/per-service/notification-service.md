<!-- Generated: 2026-03-16T10:35:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- RERUN — Outbox deferred (email.sent/failed are audit only). Template Method pattern removed (unnecessary: render() is a pure function). gRPC refs removed. -->

# Pattern Recommendations — notification-service

[traces-to: notification-service]

## Service Profile

- **Bounded Context:** BC-4 (Notification)
- **Entities:** SmtpConfiguration, EmailTemplate, DeliveryRecord
- **Scale:** 1 replica default; scales on NATS consumer lag during notification storms
- **Communication:** NATS pub/sub (event consumer), NATS request-reply (calls account-service), NATS event publisher
- **External dependency:** SMTP provider (network call)

---

## Pattern 1: Hexagonal Architecture (Ports & Adapters)

**YAGNI Gate Result:**
- Q1: YES — SMTP sender and NATS consumer must be mockable; integration tests use fake SMTP
- Q2: YES — SMTP sender isolation needed for unit testing pipeline logic
- Q3: NO

**Verdict:** RECOMMENDED

**Package layout:**
```
internal/notification/
  domain/
    smtp_config.go        # SmtpConfiguration aggregate; password encryption enforcement
    template.go           # EmailTemplate aggregate; IsEnabled check; event_type uniqueness
    delivery.go           # DeliveryRecord entity; status transitions
    renderer.go           # Render(template, data, branding) — pure function
    errors.go
  port/
    smtp_config_repository.go
    template_repository.go
    delivery_repository.go
    email_sender.go       # Send(ctx, email RenderedEmail) error
    branding_client.go    # GetBranding(ctx) (Branding, error) via NATS request-reply
  app/
    smtp_service.go       # SMTP config CRUD; test email
    template_service.go   # Template CRUD; enable/disable
    pipeline_service.go   # resolve → check suppression → fetch branding → render → send
  adapter/
    postgres/
    smtp/                 # CircuitBreakerSender(RetrySender(SMTPSender))
    nats/                 # Event consumer (queue group), NATSBrandingClient, inline publisher
  cmd/
    main.go               # DI wiring; start worker pool; subscribe to NATS events
```

---

## Pattern 2: Pipeline Pattern (Notification Processing)

**YAGNI Gate Result:**
- Q1: YES — the pipeline is the core product feature; each stage has distinct failure modes
- Q2: YES — needed from the first email sent
- Q3: NO — a single monolithic send function hides stage boundaries and makes error attribution impossible

**Verdict:** RECOMMENDED

```go
// app/pipeline_service.go
func (p *PipelineService) Process(ctx context.Context, req NotificationRequest) error {
    // Stage 1: Resolve template by event type
    tmpl, err := p.templates.FindByEventType(ctx, req.EventType)
    if err != nil {
        return fmt.Errorf("resolve template(%s): %w", req.EventType, err)
    }

    // Stage 2: Suppression check
    if !tmpl.IsEnabled {
        return p.deliveries.RecordSuppressed(ctx, tmpl.ID, req.RecipientEmail)
    }

    // Stage 3: Fetch branding (NATS request-reply to account-service)
    branding, err := p.brandingClient.GetBranding(ctx)
    if err != nil {
        return fmt.Errorf("fetch branding: %w", err)
    }

    // Stage 4: Render (pure function — no network calls)
    rendered, err := domain.Render(tmpl, req.Data, branding)
    if err != nil {
        return fmt.Errorf("render template(%s): %w", tmpl.ID, err)
    }

    // Stage 5: Send via SMTP (wrapped with circuit breaker + retry)
    if err := p.sender.Send(ctx, rendered); err != nil {
        _ = p.deliveries.RecordFailed(ctx, tmpl.ID, req.RecipientEmail, err.Error())
        return fmt.Errorf("send email: %w", err)
    }

    // Stage 6: Record success
    return p.deliveries.RecordSent(ctx, tmpl.ID, req.RecipientEmail)
}
```

---

## Pattern 3: Circuit Breaker (SMTP Protection)

**YAGNI Gate Result:**
- Q1: YES — SMTP provider failures are a known operational reality; system must not hammer a failing SMTP server
- Q2: YES — needed from the first SMTP call
- Q3: NO — without a circuit breaker, a downed SMTP server fills the delivery queue and blocks worker pool threads indefinitely

**Verdict:** RECOMMENDED

```go
// adapter/smtp/circuit_breaker.go
// Use: github.com/sony/gobreaker or implement directly
// Threshold: Open after 5 consecutive failures
// Reset after: 60 seconds in Open state
// Half-open probe: 1 request allowed to test recovery
// Returns ErrCircuitOpen immediately when Open — do NOT block waiting
```

Compose adapters: `CircuitBreakerSender(RetrySender(SMTPSender))`. Wrap at the port boundary so pipeline_service calls one `email_sender.Send()` method.

---

## Pattern 4: Retry with Exponential Backoff (SMTP Transient Failures)

**YAGNI Gate Result:**
- Q1: YES — SMTP transient errors (connection timeout, rate limit) are common; retry is required per PRD quality expectations
- Q2: YES — needed from first production use
- Q3: NO — single-attempt sends are not acceptable for transient failures

**Verdict:** RECOMMENDED

```go
// adapter/smtp/retry.go
type RetryConfig struct {
    MaxAttempts int           // default: 3
    BaseDelay   time.Duration // default: 1s
    MaxDelay    time.Duration // default: 30s
    Multiplier  float64       // default: 2.0
}
```

Classify errors: permanent failures (invalid address, mailbox full, domain not found) must NOT be retried. Transient failures (connection timeout, 4xx temporary rejection) ARE retried.

---

## Pattern 5: Worker Pool (Bounded Concurrency)

**YAGNI Gate Result:**
- Q1: YES — downstream modules (Incident SLA breach) will trigger burst notifications
- Q2: YES — unbounded goroutines on burst load exhaust memory
- Q3: NO — NATS consumer without a pool processes one message at a time or spawns unbounded goroutines

**Verdict:** RECOMMENDED

```go
type DeliveryPool struct {
    jobs chan DeliveryJob
    size int
}

func NewDeliveryPool(size int, bufferSize int) *DeliveryPool {
    return &DeliveryPool{
        jobs: make(chan DeliveryJob, bufferSize),
        size: size,
    }
}

func (p *DeliveryPool) Start(ctx context.Context) {
    for i := 0; i < p.size; i++ {
        go p.worker(ctx)
    }
}
```

Default configuration: 5 workers, 100-message buffer. When buffer is full, the NATS consumer NAKs the message. NATS redelivers after backoff. This provides natural backpressure from SMTP to NATS.

---

## Pattern 6: Outbox Pattern — DEFERRED

**YAGNI Gate Result:**
- Q1 (subscriber exists?): NO — `notification.email.sent` and `notification.email.failed` are consumed only by audit. No service performs a business action on these events.
- Q2: NO — audit gap on event loss is acceptable; delivery status is already in `DeliveryRecord` table
- Q3: YES — `DeliveryRecord` in PostgreSQL is the authoritative delivery log. Inline NATS publish for audit is sufficient.

**Verdict:** DEFERRED — use inline NATS publish (best-effort)

---

## Template Method Pattern — ELIMINATED

**YAGNI Gate Result:**
- Q1: Not applicable
- Q2: NO — there is only one rendering mechanism: `{{entity.field}}` substitution (INV-7). No per-category variation.
- Q3: YES — `domain.Render()` is a pure function that handles all categories identically. A Template Method interface adds zero value.

**Verdict:** NOT RECOMMENDED — `Render()` is a pure function; no pattern needed.

---

## NATS KV Branding Cache (In-Process)

account-service branding is called on every email rendered. Rather than hitting NATS on each render, cache the branding result in-process with event-driven invalidation.

```go
// adapter/nats/branding_client.go
type CachingBrandingClient struct {
    natsClient NATSClient
    cache      atomic.Value // stores *domain.Branding
}

func (c *CachingBrandingClient) GetBranding(ctx context.Context) (domain.Branding, error) {
    if v := c.cache.Load(); v != nil {
        return *(v.(*domain.Branding)), nil
    }
    // Cache miss: call account-service via NATS request-reply
    branding, err := c.natsClient.RequestBranding(ctx)
    if err != nil {
        return domain.Branding{}, err
    }
    c.cache.Store(&branding)
    return branding, nil
}

// Called when account.branding.updated event is received
func (c *CachingBrandingClient) Invalidate() {
    c.cache.Store((*domain.Branding)(nil))
}
```

This is the simpler alternative to a Read-Through Cache pattern — just `atomic.Value` + invalidation on event.

---

## Error Handling

```go
var (
    ErrSmtpNotConfigured   = apperr.New(apperr.ErrValidation, "SMTP not configured for this tenant")
    ErrTemplateNotFound    = apperr.New(apperr.ErrNotFound, "email template not found for event type")
    ErrTemplateSuppressed  = apperr.New(apperr.ErrValidation, "template is disabled")
    ErrSmtpDeliveryFailed  = apperr.New(apperr.ErrExternal, "SMTP delivery failed")
    ErrCircuitOpen         = apperr.New(apperr.ErrExternal, "SMTP circuit breaker open — delivery suspended")
    ErrRenderFailed        = apperr.New(apperr.ErrInternal, "template rendering failed")
)
```

---

## NATS Integration

**Events consumed (durable, queue group "notification-service"):**
- `tenant.{tid}.identity.user.created` → welcome email
- `tenant.{tid}.identity.user.password-reset.requested` → reset email
- `tenant.{tid}.account.branding.updated` → invalidate branding cache
- `tenant.{tid}.tenant.provisioned` → seed default email templates

**Request-reply called:**
- `tenant.{tid}.account.branding.get` → account-service (branding for rendering)

**Events published (inline, best-effort):**
- `tenant.{tid}.notification.email.sent`
- `tenant.{tid}.notification.email.failed`

---

## Anti-Patterns to Avoid

- Do NOT send emails synchronously in the NATS handler — submit to worker pool, return ACK
- Do NOT retry permanent SMTP failures (invalid recipient, domain not found)
- Do NOT store SMTP credentials in plaintext — encrypt at rest; never log; never include in responses
- Do NOT expose raw SMTP error messages to API consumers — map to generic delivery failure
- Do NOT add a Template Method interface — `Render()` is a pure function for all template categories
- Do NOT use gRPC or HTTP for cross-service calls — NATS request-reply to account-service only
