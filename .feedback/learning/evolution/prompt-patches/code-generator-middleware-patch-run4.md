<!-- Source: IM-001 (BLOCKER), IM-007, IM-008, IM-M04 -->
<!-- Confidence: high -->
<!-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->

## Learned Patterns

### NATS Handler Middleware Chain — Mandatory
NEVER register raw `nats.MsgHandler` functions directly to `QueueSubscribeRequest`. ALL handler registrations MUST use the middleware chain:

```go
wrappedHandler := middleware.Chain(
    rawHandler,
    otel.NATSHandlerMiddleware(tracer, "operation-name"),
    middleware.SimpleTenantMiddleware(),
    middleware.AuthMiddleware(authorizer, resource, action),
)
nc.QueueSubscribeRequest(subject, queueGroup, wrappedHandler)
```

This ensures: (a) distributed tracing spans are created per request, (b) tenant context is extracted and propagated via context, (c) authorization is enforced per handler, (d) handler receives a proper `context.Context` instead of `context.Background()`.

If `RegisterAll()` registers N handlers, ALL N must be wrapped. Use a loop over a handler table to avoid repetition. Never use `context.Background()` in a NATS handler — the middleware chain provides the context.
