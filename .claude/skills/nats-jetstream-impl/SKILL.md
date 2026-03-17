---
name: nats-jetstream-impl
description: Concrete Go implementation patterns for JetStream-only NATS communication. Covers per-service stream bootstrapping, ReplyRouter for request-reply via reply topics, queue group subscribers, CloudEvents publishing, and banned core NATS patterns. PRIMARY reference for sdk-implementor and code-generator.
---

# NATS JetStream Implementation Patterns

Concrete Go implementation patterns for the JetStream-only communication model. Every inter-service message flows through JetStream — core NATS publish/subscribe/request-reply is banned.

## When to Activate
- When sdk-implementor builds the NATS SDK library (`src/pkg/nats/`)
- When code-generator writes NATS adapter code for any service
- When test-generator writes NATS integration tests
- When guardrail-validator checks for banned core NATS patterns
- Used by: sdk-implementor, code-generator, test-generator, guardrail-validator

## 1. Per-Service Stream Bootstrap

Every service creates its own JetStream stream at startup. This is idempotent — safe to call on every boot.

```go
package natsutil

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

// ServiceStreamConfig defines the JetStream stream configuration for a service.
type ServiceStreamConfig struct {
	ServiceName string
	Replicas    int           // 3 for prod, 1 for dev
	MaxAge      time.Duration // How long messages are retained
	Retention   nats.RetentionPolicy // WorkQueuePolicy for tasks, LimitsPolicy for events
}

// EnsureStream creates or updates the service's JetStream stream (idempotent).
// It creates a stream named after the service (UPPER_SNAKE_CASE) that captures
// both tenant-scoped domain subjects and reply subjects for request-reply.
func EnsureStream(js nats.JetStreamContext, cfg ServiceStreamConfig) error {
	streamName := toStreamName(cfg.ServiceName) // e.g., "identity" -> "IDENTITY"
	subjects := []string{
		fmt.Sprintf("tenant.*.%s.>", cfg.ServiceName),  // domain events and commands
		fmt.Sprintf("%s._reply.>", cfg.ServiceName),     // reply subjects for request-reply
	}
	streamCfg := &nats.StreamConfig{
		Name:       streamName,
		Subjects:   subjects,
		Retention:  cfg.Retention,
		Storage:    nats.FileStorage,
		Replicas:   cfg.Replicas,
		MaxAge:     cfg.MaxAge,
		Discard:    nats.DiscardOld,
		Duplicates: 2 * time.Minute, // dedup window
	}

	info, err := js.StreamInfo(streamName)
	if err == nil {
		// Stream exists — update config if needed (merge subjects to avoid dropping existing ones)
		streamCfg.Subjects = mergeSubjects(info.Config.Subjects, subjects)
		_, err = js.UpdateStream(streamCfg)
		return err
	}
	_, err = js.AddStream(streamCfg)
	if err != nil && !errors.Is(err, nats.ErrStreamNameAlreadyInUse) {
		return fmt.Errorf("creating stream %s: %w", streamName, err)
	}
	return nil
}

// toStreamName converts a service name to the stream naming convention (UPPER_SNAKE_CASE).
func toStreamName(service string) string {
	return strings.ToUpper(strings.ReplaceAll(service, "-", "_"))
}

// mergeSubjects returns the union of existing and new subjects, preserving order.
func mergeSubjects(existing, new []string) []string {
	set := make(map[string]struct{}, len(existing)+len(new))
	result := make([]string, 0, len(existing)+len(new))
	for _, s := range existing {
		if _, ok := set[s]; !ok {
			set[s] = struct{}{}
			result = append(result, s)
		}
	}
	for _, s := range new {
		if _, ok := set[s]; !ok {
			set[s] = struct{}{}
			result = append(result, s)
		}
	}
	return result
}
```

## 2. ReplyRouter — JetStream Request-Reply

Replaces core NATS `nc.Request()`. Publishes a request to a JetStream subject with a custom `Reply-Subject` header, then waits for the reply on that subject via a shared subscription.

```go
package natsutil

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

// ReplyRouter handles JetStream-based request-reply by managing a shared
// subscription on {service}._reply.> and routing replies to waiting goroutines
// via correlation IDs.
type ReplyRouter struct {
	js          nats.JetStreamContext
	serviceName string
	sub         *nats.Subscription

	mu      sync.RWMutex
	pending map[string]chan *nats.Msg // correlationID -> reply channel

	done chan struct{}
}

// NewReplyRouter creates a ReplyRouter that subscribes to {service}._reply.>
// with a queue group for load balancing across service instances.
func NewReplyRouter(js nats.JetStreamContext, serviceName string) (*ReplyRouter, error) {
	rr := &ReplyRouter{
		js:          js,
		serviceName: serviceName,
		pending:     make(map[string]chan *nats.Msg),
		done:        make(chan struct{}),
	}

	replySubject := fmt.Sprintf("%s._reply.>", serviceName)
	queueGroup := fmt.Sprintf("%s-reply-router", serviceName)
	durable := fmt.Sprintf("%s-reply-router", serviceName)

	sub, err := js.QueueSubscribe(replySubject, queueGroup, rr.handleReply,
		nats.Durable(durable),
		nats.ManualAck(),
		nats.AckWait(30*time.Second),
		nats.MaxDeliver(3),
	)
	if err != nil {
		return nil, fmt.Errorf("subscribing to reply subject %s: %w", replySubject, err)
	}
	rr.sub = sub
	return rr, nil
}

// Request publishes a request to the given subject and waits for a reply.
// The reply is routed back via the ReplyRouter's shared subscription.
// Headers (tenant ID, trace context) are propagated to the request message.
func (rr *ReplyRouter) Request(ctx context.Context, js nats.JetStreamContext, subject string, data []byte, headers nats.Header) (*nats.Msg, error) {
	correlationID := uuid.New().String()
	replySubject := fmt.Sprintf("%s._reply.%s", rr.serviceName, correlationID)

	// Register the pending request
	replyCh := make(chan *nats.Msg, 1)
	rr.mu.Lock()
	rr.pending[correlationID] = replyCh
	rr.mu.Unlock()

	// Clean up on exit
	defer func() {
		rr.mu.Lock()
		delete(rr.pending, correlationID)
		rr.mu.Unlock()
	}()

	// Build the request message
	msg := &nats.Msg{
		Subject: subject,
		Data:    data,
		Header:  nats.Header{},
	}
	// Propagate all incoming headers (tenant ID, trace context, auth)
	for k, v := range headers {
		msg.Header[k] = v
	}
	msg.Header.Set("Reply-Subject", replySubject)
	msg.Header.Set("Correlation-ID", correlationID)
	// Set Nats-Msg-Id for dedup
	msg.Header.Set("Nats-Msg-Id", correlationID)

	// Publish via JetStream
	if _, err := js.PublishMsg(msg); err != nil {
		return nil, fmt.Errorf("publishing request to %s: %w", subject, err)
	}

	// Wait for reply or context cancellation
	select {
	case reply := <-replyCh:
		return reply, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("request to %s timed out: %w", subject, ctx.Err())
	case <-rr.done:
		return nil, fmt.Errorf("reply router closed while waiting for %s", subject)
	}
}

// handleReply routes incoming reply messages to the correct waiting goroutine.
func (rr *ReplyRouter) handleReply(msg *nats.Msg) {
	correlationID := msg.Header.Get("Correlation-ID")
	if correlationID == "" {
		// No correlation ID — cannot route; ack to avoid redelivery
		msg.Ack()
		return
	}

	rr.mu.RLock()
	ch, ok := rr.pending[correlationID]
	rr.mu.RUnlock()

	if ok {
		select {
		case ch <- msg:
		default:
			// Channel full — reply already received (duplicate)
		}
	}
	msg.Ack()
}

// Close drains the reply subscription and cancels all pending requests.
func (rr *ReplyRouter) Close() error {
	close(rr.done)
	if rr.sub != nil {
		return rr.sub.Drain()
	}
	return nil
}
```

## 3. Queue Group Subscriber

All subscriptions MUST use queue groups. This ensures horizontal scaling — only one instance in the group processes each message.

```go
package natsutil

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

// CloudEvent represents the standard envelope for all domain events.
type CloudEvent struct {
	ID              string          `json:"id"`
	Source          string          `json:"source"`
	Type            string          `json:"type"`
	Subject         string          `json:"subject"`
	Time            time.Time       `json:"time"`
	DataContentType string          `json:"datacontenttype"`
	Data            json.RawMessage `json:"data"`
	TenantID        string          `json:"tenantid"`
	TraceID         string          `json:"traceid"`
}

// EventHandler is the handler function signature for queue group subscribers.
// Return nil to ack, return error to nak (retry), return ErrPermanentFailure to term (DLQ).
type EventHandler func(ctx context.Context, event *CloudEvent) error

// ErrPermanentFailure signals that the message should be terminated (sent to DLQ),
// not retried. Wrap with this to prevent infinite retry loops.
var ErrPermanentFailure = fmt.Errorf("permanent failure")

// SubscribeHandler subscribes to a JetStream subject with a queue group.
// It enforces ManualAck, MaxDeliver, and AckWait. The handler receives a
// parsed CloudEvent and returns an error to control ack behavior.
//
// Queue group name convention: {service}-{handler-name}
// Durable name convention: {service}-{handler-name}
func SubscribeHandler(
	js nats.JetStreamContext,
	subject string,
	queueGroup string,
	durable string,
	handler EventHandler,
) (*nats.Subscription, error) {
	return js.QueueSubscribe(subject, queueGroup, func(msg *nats.Msg) {
		ctx := extractContext(msg)

		var event CloudEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			// Malformed message — term to avoid infinite retries
			msg.Term()
			return
		}

		err := handler(ctx, &event)
		if err == nil {
			msg.Ack()
			return
		}

		// Check if this is a permanent failure (should not retry)
		if isPermanentFailure(err) {
			msg.Term() // Send to DLQ via MaxDeliver exhaustion
			return
		}

		// Transient error — nak for retry with backoff
		msg.Nak()
	},
		nats.Durable(durable),
		nats.ManualAck(),
		nats.AckWait(30*time.Second),
		nats.MaxDeliver(5),
	)
}

// extractContext builds a context.Context from NATS message headers.
// Extracts tenant ID, trace ID, and sets a deadline from AckWait.
func extractContext(msg *nats.Msg) context.Context {
	ctx := context.Background()

	tenantID := msg.Header.Get("X-Tenant-ID")
	if tenantID != "" {
		ctx = context.WithValue(ctx, tenantIDKey{}, tenantID)
	}

	traceID := msg.Header.Get("X-Trace-ID")
	if traceID != "" {
		ctx = context.WithValue(ctx, traceIDKey{}, traceID)
	}

	// Set a deadline slightly shorter than AckWait to ensure we ack/nak in time
	ctx, _ = context.WithTimeout(ctx, 25*time.Second)
	return ctx
}

type tenantIDKey struct{}
type traceIDKey struct{}

func isPermanentFailure(err error) bool {
	return errors.Is(err, ErrPermanentFailure)
}
```

## 4. Cross-Service Subscription

When service A needs to consume events from service B's stream, it creates a consumer bound to B's stream. This avoids duplicating events across streams.

```go
package natsutil

import (
	"time"

	"github.com/nats-io/nats.go"
)

// SubscribeCrossService creates a consumer on another service's stream.
// Use this when a service needs to react to domain events published by
// a different service.
//
// Example: notification-service subscribing to identity service's user.created events
//   SubscribeCrossService(js, "IDENTITY", "tenant.*.identity.user.created",
//       "notification-user-events", "notification-user-events", handler)
func SubscribeCrossService(
	js nats.JetStreamContext,
	sourceStream string,
	subject string,
	queueGroup string,
	durable string,
	handler nats.MsgHandler,
) (*nats.Subscription, error) {
	return js.QueueSubscribe(subject, queueGroup, handler,
		nats.BindStream(sourceStream),   // Bind to source service's stream
		nats.Durable(durable),
		nats.ManualAck(),
		nats.AckWait(30*time.Second),
		nats.MaxDeliver(5),
	)
}
```

## 5. Publisher (JetStream Only)

All publishes go through JetStream with dedup headers and retry logic.

```go
package natsutil

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

// Publish publishes a CloudEvent to a JetStream subject with deduplication,
// tenant/trace header propagation, and retry with exponential backoff.
func Publish(ctx context.Context, js nats.JetStreamContext, subject string, event *CloudEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshaling event for %s: %w", subject, err)
	}

	msg := &nats.Msg{
		Subject: subject,
		Data:    data,
		Header:  nats.Header{},
	}

	// Set dedup ID (Nats-Msg-Id) — JetStream uses this for exactly-once within the dedup window
	if event.ID == "" {
		event.ID = uuid.New().String()
	}
	msg.Header.Set("Nats-Msg-Id", event.ID)

	// Propagate tenant and trace context
	if event.TenantID != "" {
		msg.Header.Set("X-Tenant-ID", event.TenantID)
	}
	if event.TraceID != "" {
		msg.Header.Set("X-Trace-ID", event.TraceID)
	}

	// Retry with exponential backoff (3 attempts)
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * 100 * time.Millisecond
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return fmt.Errorf("publish to %s cancelled: %w", subject, ctx.Err())
			}
		}

		_, lastErr = js.PublishMsg(msg, nats.Context(ctx))
		if lastErr == nil {
			return nil
		}
	}
	return fmt.Errorf("publishing to %s after 3 attempts: %w", subject, lastErr)
}
```

## 6. Responder Pattern (Handling Incoming Requests)

Services that handle request-reply must read the `Reply-Subject` header and publish the response back via JetStream (not `msg.Respond()`).

```go
package natsutil

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

// RequestHandler processes an incoming request and returns a response payload.
type RequestHandler func(ctx context.Context, data []byte) ([]byte, error)

// HandleRequest subscribes to a subject for incoming requests and publishes
// replies to the Reply-Subject specified in the message header.
// This replaces the banned msg.Respond() pattern.
func HandleRequest(
	js nats.JetStreamContext,
	subject string,
	queueGroup string,
	durable string,
	handler RequestHandler,
) (*nats.Subscription, error) {
	return js.QueueSubscribe(subject, queueGroup, func(msg *nats.Msg) {
		ctx := extractContext(msg)
		replySubject := msg.Header.Get("Reply-Subject")

		resp, err := handler(ctx, msg.Data)
		if err != nil {
			if replySubject != "" {
				publishErrorReply(js, replySubject, msg.Header.Get("Correlation-ID"), err)
			}
			msg.Ack() // Ack the request even on error — we replied with an error
			return
		}

		if replySubject != "" {
			replyMsg := &nats.Msg{
				Subject: replySubject,
				Data:    resp,
				Header:  nats.Header{},
			}
			replyMsg.Header.Set("Status", "ok")
			replyMsg.Header.Set("Correlation-ID", msg.Header.Get("Correlation-ID"))
			// Propagate tenant context back
			if tid := msg.Header.Get("X-Tenant-ID"); tid != "" {
				replyMsg.Header.Set("X-Tenant-ID", tid)
			}
			js.PublishMsg(replyMsg)
		}
		msg.Ack()
	},
		nats.Durable(durable),
		nats.ManualAck(),
		nats.AckWait(30*time.Second),
		nats.MaxDeliver(5),
	)
}

// ErrorReply is the standard error response for request-reply failures.
type ErrorReply struct {
	Error   string `json:"error"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// publishErrorReply sends an error response to the reply subject via JetStream.
func publishErrorReply(js nats.JetStreamContext, replySubject, correlationID string, err error) {
	errReply := ErrorReply{
		Error:   "error",
		Code:    "INTERNAL_ERROR",
		Message: err.Error(),
	}
	data, _ := json.Marshal(errReply)
	replyMsg := &nats.Msg{
		Subject: replySubject,
		Data:    data,
		Header:  nats.Header{},
	}
	replyMsg.Header.Set("Status", "error")
	replyMsg.Header.Set("Correlation-ID", correlationID)
	js.PublishMsg(replyMsg)
}
```

## 7. Service Initialization Order

Every service MUST follow this initialization sequence. Stream bootstrap and ReplyRouter setup happen before any handler registration.

```
1.  Load config (env vars, config file)
2.  Connect to NATS (with reconnect handler, max reconnect attempts)
3.  Get JetStream context (js := nc.JetStream())
4.  EnsureStream(js, serviceConfig)       <- auto-create/update stream on boot
5.  Initialize ReplyRouter(js, serviceName) <- for outbound request-reply
6.  Register request handlers              <- QueueSubscribe with queue groups
7.  Register event handlers                <- QueueSubscribe with queue groups
                                              (may bind to other service streams)
8.  Connect to PostgreSQL (via TenantRouter for tenant-scoped data)
9.  Start health check endpoint
10. Block on shutdown signal (signal.NotifyContext)
11. Drain NATS subscriptions -> close ReplyRouter -> close DB pools
```

Example `main()` skeleton:

```go
func main() {
	cfg := config.Load()

	// 2. Connect to NATS
	nc, err := nats.Connect(cfg.NATSUrl,
		nats.MaxReconnects(60),
		nats.ReconnectWait(2*time.Second),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			slog.Error("nats error", "error", err)
		}),
	)
	if err != nil {
		slog.Error("connecting to NATS", "error", err)
		os.Exit(1)
	}
	defer nc.Drain()

	// 3. JetStream context
	js, err := nc.JetStream()
	if err != nil {
		slog.Error("getting jetstream context", "error", err)
		os.Exit(1)
	}

	// 4. Bootstrap stream
	if err := natsutil.EnsureStream(js, natsutil.ServiceStreamConfig{
		ServiceName: "identity",
		Replicas:    cfg.NATSReplicas,
		MaxAge:      72 * time.Hour,
		Retention:   nats.LimitsPolicy,
	}); err != nil {
		slog.Error("bootstrapping stream", "error", err)
		os.Exit(1)
	}

	// 5. Reply router for outbound requests
	replyRouter, err := natsutil.NewReplyRouter(js, "identity")
	if err != nil {
		slog.Error("creating reply router", "error", err)
		os.Exit(1)
	}
	defer replyRouter.Close()

	// 6-7. Register handlers...
	// 8. Connect DB...
	// 9. Health check...

	// 10. Block on shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	// 11. Graceful shutdown (drain handles in-flight messages)
	slog.Info("shutting down")
}
```

## 8. Banned Patterns (BLOCKER if found in code)

These patterns are **forbidden** in all service code. Guardrail GR-012 scans for them.

```go
// FORBIDDEN — core NATS publish (bypasses JetStream persistence and dedup)
nc.Publish(subject, data)        // Use js.Publish() or js.PublishMsg()

// FORBIDDEN — core NATS subscribe (no persistence, no ack, no replay)
nc.Subscribe(subject, handler)   // Use js.QueueSubscribe()
nc.QueueSubscribe(s, q, h)      // Use js.QueueSubscribe() (JetStream version)

// FORBIDDEN — core NATS request-reply (bypasses JetStream, no persistence)
nc.Request(subject, data, timeout)      // Use ReplyRouter.Request()
nc.RequestWithContext(ctx, subject, data) // Use ReplyRouter.Request()
nc.RequestMsg(msg)                       // Use ReplyRouter.Request()
msg.Respond(data)                        // Use js.PublishMsg() to reply subject

// FORBIDDEN — subscribe without queue group (prevents horizontal scaling)
js.Subscribe(subject, handler)  // Always use js.QueueSubscribe()
```

**Why these are banned:**
- Core NATS has no persistence — messages are lost if no subscriber is listening
- Core NATS has no ack — no guarantee of processing
- Core NATS request-reply creates ephemeral inbox subjects that bypass JetStream
- Subscribe without queue group means every instance processes every message (no load balancing)

## 9. Testing Patterns

### Testing EnsureStream with Embedded NATS

```go
package natsutil_test

import (
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	natsserver "github.com/nats-io/nats-server/v2/test"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
)

func startEmbeddedNATS(t *testing.T) (*server.Server, nats.JetStreamContext) {
	t.Helper()
	opts := &natsserver.DefaultTestOptions
	opts.JetStream = true
	opts.StoreDir = t.TempDir()

	ns := natsserver.RunServer(opts)
	t.Cleanup(ns.Shutdown)

	nc, err := nats.Connect(ns.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)

	js, err := nc.JetStream()
	require.NoError(t, err)
	return ns, js
}

func TestEnsureStream_CreatesNewStream(t *testing.T) {
	_, js := startEmbeddedNATS(t)

	err := natsutil.EnsureStream(js, natsutil.ServiceStreamConfig{
		ServiceName: "identity",
		Replicas:    1,
		MaxAge:      1 * time.Hour,
		Retention:   nats.LimitsPolicy,
	})
	require.NoError(t, err)

	info, err := js.StreamInfo("IDENTITY")
	require.NoError(t, err)
	require.Contains(t, info.Config.Subjects, "tenant.*.identity.>")
	require.Contains(t, info.Config.Subjects, "identity._reply.>")
}

func TestEnsureStream_IdempotentOnSecondCall(t *testing.T) {
	_, js := startEmbeddedNATS(t)

	cfg := natsutil.ServiceStreamConfig{
		ServiceName: "identity",
		Replicas:    1,
		MaxAge:      1 * time.Hour,
		Retention:   nats.LimitsPolicy,
	}

	require.NoError(t, natsutil.EnsureStream(js, cfg))
	require.NoError(t, natsutil.EnsureStream(js, cfg)) // Second call must not fail
}
```

### Testing ReplyRouter

```go
func TestReplyRouter_RequestReply(t *testing.T) {
	_, js := startEmbeddedNATS(t)

	// Bootstrap streams for both services
	require.NoError(t, natsutil.EnsureStream(js, natsutil.ServiceStreamConfig{
		ServiceName: "caller",
		Replicas:    1,
		MaxAge:      1 * time.Hour,
		Retention:   nats.LimitsPolicy,
	}))
	require.NoError(t, natsutil.EnsureStream(js, natsutil.ServiceStreamConfig{
		ServiceName: "responder",
		Replicas:    1,
		MaxAge:      1 * time.Hour,
		Retention:   nats.LimitsPolicy,
	}))

	// Set up a responder on the target service
	natsutil.HandleRequest(js, "tenant.*.responder.get-user", "responder-get-user", "responder-get-user",
		func(ctx context.Context, data []byte) ([]byte, error) {
			return []byte(`{"name":"Alice"}`), nil
		},
	)

	// Set up the caller's reply router
	rr, err := natsutil.NewReplyRouter(js, "caller")
	require.NoError(t, err)
	defer rr.Close()

	// Send a request
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	headers := nats.Header{}
	headers.Set("X-Tenant-ID", "tenant-123")

	reply, err := rr.Request(ctx, js, "tenant.tenant-123.responder.get-user", []byte(`{"id":"u1"}`), headers)
	require.NoError(t, err)
	require.Equal(t, "ok", reply.Header.Get("Status"))
	require.Contains(t, string(reply.Data), "Alice")
}
```

### Testing Queue Group Subscribers

```go
func TestSubscribeHandler_AcksOnSuccess(t *testing.T) {
	_, js := startEmbeddedNATS(t)

	require.NoError(t, natsutil.EnsureStream(js, natsutil.ServiceStreamConfig{
		ServiceName: "identity",
		Replicas:    1,
		MaxAge:      1 * time.Hour,
		Retention:   nats.LimitsPolicy,
	}))

	received := make(chan *natsutil.CloudEvent, 1)
	_, err := natsutil.SubscribeHandler(js, "tenant.*.identity.user.created",
		"identity-user-handler", "identity-user-handler",
		func(ctx context.Context, event *natsutil.CloudEvent) error {
			received <- event
			return nil
		},
	)
	require.NoError(t, err)

	// Publish a test event
	event := &natsutil.CloudEvent{
		ID:       "evt-1",
		Type:     "user.created",
		TenantID: "t1",
		Data:     json.RawMessage(`{"email":"test@example.com"}`),
	}
	require.NoError(t, natsutil.Publish(context.Background(), js, "tenant.t1.identity.user.created", event))

	select {
	case got := <-received:
		require.Equal(t, "user.created", got.Type)
		require.Equal(t, "t1", got.TenantID)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for event")
	}
}

func TestSubscribeHandler_NaksOnTransientError(t *testing.T) {
	_, js := startEmbeddedNATS(t)

	require.NoError(t, natsutil.EnsureStream(js, natsutil.ServiceStreamConfig{
		ServiceName: "identity",
		Replicas:    1,
		MaxAge:      1 * time.Hour,
		Retention:   nats.WorkQueuePolicy,
	}))

	attempts := 0
	_, err := natsutil.SubscribeHandler(js, "tenant.*.identity.task.process",
		"identity-task-handler", "identity-task-handler",
		func(ctx context.Context, event *natsutil.CloudEvent) error {
			attempts++
			if attempts < 3 {
				return fmt.Errorf("transient error")
			}
			return nil // Succeed on third attempt
		},
	)
	require.NoError(t, err)

	event := &natsutil.CloudEvent{ID: "evt-retry", Type: "task.process", TenantID: "t1"}
	require.NoError(t, natsutil.Publish(context.Background(), js, "tenant.t1.identity.task.process", event))

	// Wait for retries to complete
	require.Eventually(t, func() bool { return attempts >= 3 }, 10*time.Second, 100*time.Millisecond)
}
```

## Common Mistakes

1. **Using `nc.Request()` instead of `ReplyRouter.Request()`** — Core NATS request-reply creates ephemeral inbox subjects that bypass JetStream entirely. Messages are lost if the responder is down. Always use the ReplyRouter which routes replies through JetStream subjects.

2. **Forgetting `nats.ManualAck()` on QueueSubscribe** — Without ManualAck, messages are auto-acked on delivery, not on successful processing. A crash during processing loses the message permanently.

3. **Using `js.Subscribe()` without queue group** — Every instance of the service receives every message, causing duplicate processing. Always use `js.QueueSubscribe()` with a named queue group.

4. **Not calling `EnsureStream()` at startup** — If the stream does not exist, all publishes and subscribes fail. EnsureStream is idempotent and must run on every service boot.

5. **Using `msg.Respond()` to reply** — This uses core NATS under the hood and bypasses JetStream. Always publish replies via `js.PublishMsg()` to the Reply-Subject header value.

6. **Hardcoding stream names** — Stream names must be derived from service names using `toStreamName()`. Hardcoding leads to mismatches and orphaned streams.

7. **Not propagating tenant ID in headers** — Every NATS message must carry `X-Tenant-ID` in headers for downstream connection routing, logging, and tracing. Missing tenant context breaks multi-tenancy.

8. **Publishing without `Nats-Msg-Id` header** — Without a dedup ID, JetStream cannot deduplicate messages within the dedup window. Always set `Nats-Msg-Id` to a unique value (event ID or UUID).
