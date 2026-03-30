---
name: sdk-library-design
description: Provides internal SDK library design patterns for Go microservices. Covers functional options pattern (WithTimeout, WithRetries), interface-first design for testability, SDK package dependency rules, configuration loading, initialization ordering, and graceful shutdown integration. Defines APIs for NATS SDK, Auth SDK, Observability SDK, Tenant SDK, Error SDK, and Middleware SDK. Use when designing shared libraries, cross-cutting concerns, or service initialization patterns.
---

# SDK Library Design Patterns

Standardizes the design of internal shared libraries (SDKs) used across all microservices. Every SDK follows the functional options pattern, interface-first design, and strict dependency rules.

## When to Activate
- When designing a new shared SDK package
- When defining the public API surface of a cross-cutting library
- When wiring SDK initialization and shutdown into a service
- When reviewing SDK packages for dependency rule violations
- Used by: sdk-designer, component-designer, concurrency-designer

## SDK Package Dependency Rules

SDK packages form a layered dependency graph. Violations cause circular imports and tight coupling.

```
ALLOWED:
  service packages -> SDK packages -> standard library / external libs

FORBIDDEN:
  SDK packages -> service packages
  SDK packages -> other SDK packages (unless explicitly layered)
```

| Rule | Description |
|------|-------------|
| SDK must NOT import service packages | SDKs are shared; importing a service creates a circular dependency |
| SDKs may import other SDKs only downward | errors SDK < tenant SDK < nats SDK (lower layers first) |
| SDKs must NOT use `init()` | Explicit initialization via constructors; no hidden side effects |
| SDKs must NOT hold global mutable state | Pass dependencies via constructors and functional options |

### SDK Dependency Layer Order

```
Layer 0 (no SDK deps):  pkg/errors, pkg/config
Layer 1 (uses Layer 0): pkg/tenant, pkg/logging
Layer 2 (uses 0-1):     pkg/auth, pkg/observability
Layer 3 (uses 0-2):     pkg/nats (Publisher, Subscriber, core NATS request-reply, EnsureStream), pkg/middleware
Layer 4 (uses 0-3):     pkg/dal (DAL NATS client), pkg/cache (freecache L1 wrapper)
```

**NATS SDK is the primary communication abstraction.** The SDK must provide
JetStream-only wrappers (Publisher, Subscriber, core NATS request-reply) as the primary
inter-service communication abstraction. Core NATS (`nc.Publish`, `nc.Subscribe`,
`nc.Publish()` is FORBIDDEN (use `nc.Request()` for RPC instead)** -- all communication uses JetStream. There is no
HTTP client SDK for inter-service calls. HTTP client utilities, if any, are only
for external third-party API integrations (e.g., Cognito JWKS endpoint).

**SDK NATS Components:**
- `Publisher` -- publishes via `js.PublishMsg` only
- `Subscriber` -- always uses JetStream `QueueSubscribe` with queue groups
- `core NATS request-reply` -- handles request-reply via JetStream reply topics (no `nc.Request`)
- `EnsureStream` -- creates/updates per-service stream on startup

## Functional Options Pattern

Every SDK uses functional options for configuration. This provides backward-compatible API evolution without breaking callers.

```go
// pkg/nats/options.go
package nats

import "time"

// Option configures the NATS client.
type Option func(*clientConfig)

type clientConfig struct {
	url            string
	connectTimeout time.Duration
	maxReconnects  int
	retryOnFail    bool
	name           string
}

func defaultConfig() clientConfig {
	return clientConfig{
		url:            "nats://localhost:4222",
		connectTimeout: 5 * time.Second,
		maxReconnects:  60,
		retryOnFail:    true,
		name:           "my-service",
	}
}

// WithURL sets the NATS server URL.
func WithURL(url string) Option {
	return func(c *clientConfig) {
		c.url = url
	}
}

// WithConnectTimeout sets the connection timeout.
func WithConnectTimeout(d time.Duration) Option {
	return func(c *clientConfig) {
		c.connectTimeout = d
	}
}

// WithMaxReconnects sets the maximum reconnection attempts.
func WithMaxReconnects(n int) Option {
	return func(c *clientConfig) {
		c.maxReconnects = n
	}
}

// WithName sets the client connection name for monitoring.
func WithName(name string) Option {
	return func(c *clientConfig) {
		c.name = name
	}
}
```

### Applying Options in Constructors

```go
// pkg/nats/client.go
package nats

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go"
)

// Client wraps the NATS connection with project conventions.
type Client struct {
	conn *nats.Conn
	js   nats.JetStreamContext
	cfg  clientConfig
}

// NewClient creates a NATS client with the given options.
func NewClient(ctx context.Context, opts ...Option) (*Client, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	nc, err := nats.Connect(cfg.url,
		nats.Name(cfg.name),
		nats.Timeout(cfg.connectTimeout),
		nats.MaxReconnects(cfg.maxReconnects),
	)
	if err != nil {
		return nil, fmt.Errorf("connecting to NATS at %s: %w", cfg.url, err)
	}

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("creating JetStream context: %w", err)
	}

	return &Client{conn: nc, js: js, cfg: cfg}, nil
}

// Close drains and closes the NATS connection.
func (c *Client) Close() error {
	return c.conn.Drain()
}
```

## Interface-First Design for Testability

Every SDK exposes its behavior through an interface so services can mock it in tests.

```go
// pkg/nats/publisher.go
package nats

import "context"

// Publisher defines the JetStream publishing interface.
// Services depend on this interface, not the concrete Client.
// All publishing uses js.PublishMsg -- nc.Publish() is FORBIDDEN — use nc.Request() for RPC or js.PublishMsg() for events.
type Publisher interface {
	// Publish sends a message synchronously via JetStream with headers.
	Publish(ctx context.Context, subject string, data []byte, headers nats.Header) error
}

// Subscriber defines the JetStream subscription interface.
// All subscriptions use QueueSubscribe with queue groups -- core NATS
// nc.Subscribe() without queue group is FORBIDDEN — use nc.QueueSubscribe() for request handlers or js.QueueSubscribe() for event subscribers.
type Subscriber interface {
	// QueueSubscribe creates a JetStream queue group subscription.
	QueueSubscribe(subject, queue string, handler func(ctx context.Context, msg *nats.Msg) error, opts ...nats.SubOpt) (*nats.Subscription, error)
}

// core NATS request-reply handles JetStream-based request-reply.
// Instead of core NATS nc.Request, the requester publishes a message with
// a msg.Reply (core NATS auto-set) header, and the responder publishes the response to that
// subject. The core NATS request-reply subscribes to  on the service's
// own stream and routes replies to waiting callers.
type core NATS request-reply interface {
	// Request publishes a request via JetStream with a msg.Reply (core NATS auto-set) header
	// and waits for the response on the service's reply stream.
	Request(ctx context.Context, subject string, data []byte, headers nats.Header, timeout time.Duration) (*nats.Msg, error)
	// Start begins listening on the reply subject for incoming responses.
	Start(ctx context.Context) error
	// Stop gracefully drains the reply subscription.
	Stop() error
}

// Compile-time checks.
var _ Publisher = (*Client)(nil)
var _ Subscriber = (*Client)(nil)

// Publish sends a message synchronously via JetStream using js.PublishMsg.
func (c *Client) Publish(ctx context.Context, subject string, data []byte, headers nats.Header) error {
	msg := &nats.Msg{
		Subject: subject,
		Data:    data,
		Header:  headers,
	}
	_, err := c.js.PublishMsg(msg)
	if err != nil {
		return fmt.Errorf("publishing to %s: %w", subject, err)
	}
	return nil
}

// QueueSubscribe creates a JetStream queue group subscription.
func (c *Client) QueueSubscribe(subject, queue string, handler func(ctx context.Context, msg *nats.Msg) error, opts ...nats.SubOpt) (*nats.Subscription, error) {
	return c.js.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
		if err := handler(context.Background(), msg); err != nil {
			_ = msg.Nak()
			return
		}
		_ = msg.Ack()
	}, opts...)
}
```

Test code depends on the interface:

```go
// internal/application/command/create_order_test.go
package command_test

import (
	"context"
	"github.com/nats-io/nats.go"
)

// MockPublisher implements nats.Publisher for tests.
type MockPublisher struct {
	PublishedSubjects []string
	PublishedData     [][]byte
	PublishedHeaders  []nats.Header
}

func (m *MockPublisher) Publish(_ context.Context, subject string, data []byte, headers nats.Header) error {
	m.PublishedSubjects = append(m.PublishedSubjects, subject)
	m.PublishedData = append(m.PublishedData, data)
	m.PublishedHeaders = append(m.PublishedHeaders, headers)
	return nil
}
```

## SDK Package APIs

### Error SDK (`pkg/errors`)

Covered by `/go-error-handling-patterns`. Provides `AppError`, error codes, constructors, and HTTP status mapping.

### Tenant SDK (`pkg/tenant`)

```go
// pkg/tenant/context.go
package tenant

import (
	"context"
	"github.com/google/uuid"
)

type ctxKey struct{}

// WithID returns a context carrying the tenant ID.
func WithID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// IDFrom extracts the tenant ID from the context.
func IDFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(ctxKey{}).(uuid.UUID)
	return id, ok
}

// MustIDFrom extracts the tenant ID or panics. Use only in middleware
// where tenant presence is guaranteed by prior validation.
func MustIDFrom(ctx context.Context) uuid.UUID {
	id, ok := IDFrom(ctx)
	if !ok {
		panic("tenant ID not found in context; middleware misconfigured")
	}
	return id
}
```

### Auth SDK (`pkg/auth`)

```go
// pkg/auth/jwt.go
package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// Claims represents the validated JWT claims from the identity provider.
type Claims struct {
	UserID   uuid.UUID
	TenantID uuid.UUID
	Roles    []string
	Email    string
}

// Validator validates and extracts claims from JWT tokens.
type Validator interface {
	Validate(ctx context.Context, tokenString string) (*Claims, error)
}

// Option configures the JWT validator.
type Option func(*validatorConfig)

type validatorConfig struct {
	issuerURL string
	audience  string
}

// WithIssuerURL sets the OIDC issuer URL.
func WithIssuerURL(url string) Option {
	return func(c *validatorConfig) {
		c.issuerURL = url
	}
}

// WithAudience sets the expected JWT audience.
func WithAudience(aud string) Option {
	return func(c *validatorConfig) {
		c.audience = aud
	}
}
```

### Observability SDK (`pkg/observability`)

Follows the same functional options pattern: `WithServiceName(name)`, `WithExporterURL(url)`, `WithSampleRate(rate)`. Exposes a `Shutdown` interface for flushing pending spans on service termination. Wraps OpenTelemetry tracer, meter, and logger providers.

### Middleware SDK (`pkg/middleware`)

The middleware SDK provides two middleware chains: HTTP middleware for the
API Gateway only, and NATS message middleware for all domain services.

```go
// pkg/middleware/http_chain.go (API Gateway only)
package middleware

import "net/http"

// HTTPMiddleware is an HTTP middleware function. Used only in the API Gateway.
type HTTPMiddleware func(http.Handler) http.Handler

// ChainHTTP composes HTTP middleware in left-to-right order.
func ChainHTTP(middlewares ...HTTPMiddleware) HTTPMiddleware {
	return func(final http.Handler) http.Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			final = middlewares[i](final)
		}
		return final
	}
}
```

```go
// pkg/middleware/nats_chain.go (all domain services)
package middleware

import (
	"context"
	"github.com/nats-io/nats.go"
)

// NATSHandler processes a NATS message with context.
type NATSHandler func(ctx context.Context, msg *nats.Msg) error

// NATSMiddleware wraps a NATS message handler.
type NATSMiddleware func(NATSHandler) NATSHandler

// ChainNATS composes NATS middleware in left-to-right order.
func ChainNATS(middlewares ...NATSMiddleware) NATSMiddleware {
	return func(final NATSHandler) NATSHandler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			final = middlewares[i](final)
		}
		return final
	}
}
```
```

## Configuration Loading Pattern

SDKs load configuration from environment variables using a typed config struct.

```go
// pkg/config/loader.go
package config

import (
	"fmt"
	"os"
)

// Load populates a config struct from environment variables.
// Missing required variables return an error at startup (fail fast).
func MustEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		panic(fmt.Sprintf("required environment variable %s is not set", key))
	}
	return val
}

// Env returns the environment variable value or a default.
func Env(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
```

## Initialization Ordering

Services initialize SDKs in dependency layer order and shut down in reverse.

```go
// cmd/server/main.go -- initialization order
func run(ctx context.Context) error {
	// Layer 0: Config + Errors (no init needed, import-only)

	// Layer 1: Logging
	logger, err := logging.NewLogger(logging.WithLevel("info"))
	if err != nil {
		return fmt.Errorf("initializing logger: %w", err)
	}

	// Layer 2: Observability (tracer + metrics)
	tracer, err := observability.NewTracer(
		observability.WithServiceName("order-service"),
	)
	if err != nil {
		return fmt.Errorf("initializing tracer: %w", err)
	}

	// Layer 3: NATS client
	nc, err := nats.NewClient(ctx,
		nats.WithURL(config.MustEnv("NATS_URL")),
		nats.WithName("order-service"),
	)
	if err != nil {
		return fmt.Errorf("initializing NATS: %w", err)
	}

	// Layer 3a: Ensure per-service JetStream stream exists
	if err := nc.EnsureStream(ctx, "ORDER-SERVICE", []string{
		"tenant.*.order-service.>",
		"order-service._reply.>",
	}); err != nil {
		return fmt.Errorf("ensuring stream: %w", err)
	}

	// Layer 3b: Initialize core NATS request-reply for request-reply via JetStream
	replyRouter := nats.Newcore NATS request-reply(nc, "order-service")
	if err := replyRouter.Start(ctx); err != nil {
		return fmt.Errorf("starting request handler: %w", err)
	}

	// Layer 4: DAL client (all DB operations via NATS to data-access-layer)
	dalClient := dal.NewClient(nc, dal.WithTimeout(5*time.Second))

	// Layer 4a: L1 cache (freecache, in-process)
	l1Cache := cache.NewL1(cache.WithSize(100 * 1024 * 1024))

	// Shutdown in reverse order.
	defer dalClient.Close()
	defer replyRouter.Stop()
	defer nc.Close()
	defer tracer.Shutdown(ctx)
	defer logger.Sync()

	// ... wire application services and start NATS handlers ...
	<-ctx.Done()
	return nil
}
```

## Examples

### GOOD
```go
// Functional options, interface return, explicit init, no global state.
client, err := nats.NewClient(ctx,
	nats.WithURL("nats://nats.internal:4222"),
	nats.WithMaxReconnects(120),
	nats.WithName("inventory-service"),
)
if err != nil {
	return fmt.Errorf("creating NATS client: %w", err)
}
defer client.Close()
```

### BAD
```go
// WRONG: Global client, init() function, no options, no shutdown.
package nats

import "github.com/nats-io/nats.go"

var GlobalConn *nats.Conn // mutable global state

func init() { // hidden initialization
	GlobalConn, _ = nats.Connect("nats://localhost:4222") // swallowed error
}
```

### GOOD
```go
// SDK exposes an interface. Services depend on the interface.
type Publisher interface {
	Publish(ctx context.Context, subject string, data []byte) error
}
```

### BAD
```go
// WRONG: SDK imports a service package, creating a circular dependency.
package nats

import "github.com/yourorg/order-service/internal/domain/model" // FORBIDDEN
```

## Common Mistakes

1. **Using `init()` for SDK setup** -- `init()` functions run at import time with no error handling and no context. Use explicit constructor functions (`NewClient`, `NewValidator`) called from the service's `main()`.

2. **SDK importing service packages** -- An SDK in `pkg/nats` must never import `services/<service-name>/internal/...`. This creates circular dependencies and prevents other services from using the SDK.

3. **Skipping the functional options pattern** -- Using a large config struct as a constructor parameter forces callers to set every field. Functional options provide defaults, backward compatibility, and self-documenting configuration.

4. **Not defining an interface for the SDK's primary behavior** -- Without an interface, services cannot mock the SDK in unit tests. Every SDK must export an interface that its concrete type implements, with a compile-time `var _ Interface = (*ConcreteType)(nil)` check.

5. **Initializing SDKs in the wrong order** -- The observability SDK must be ready before the NATS SDK so that NATS operations are traced. Follow the layer order: config -> logging -> observability -> auth -> NATS -> EnsureStream -> core NATS request-reply -> DAL client -> L1 cache.

6. **Using core NATS instead of JetStream** -- `nc.Publish()`, `nc.Subscribe() without queue group is FORBIDDEN — use nc.QueueSubscribe() for request handlers or js.QueueSubscribe() for event subscribers — use nc.Request() for RPC, js.PublishMsg() for events. All publishing uses `js.PublishMsg`, all subscriptions use JetStream `QueueSubscribe` with queue groups, and all request-reply uses the hybrid model: nc.Request() for RPC, js.PublishMsg() for events.

7. **Subscribing without queue groups** -- Every JetStream subscription MUST use `QueueSubscribe` to ensure only one replica processes each message. Bare `Subscribe` without a queue group causes duplicate processing across replicas.
