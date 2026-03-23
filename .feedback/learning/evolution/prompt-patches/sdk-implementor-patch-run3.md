<!-- Source: SP-2, impl-retro runs #2+#3, BP-004 -->
<!-- Confidence: high -->
<!-- Run: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c -->

## Learned Patterns

### NATS Service Wiring in cmd/main.go (MANDATORY)
Every `cmd/{service}/main.go` MUST include the following NATS wiring steps:
1. Create NATS connection and JetStream context using `pkg/nats` helpers
2. Call `EnsureStream()` for the service's dedicated stream (e.g., `IDENTITY` for identity-service)
3. Register `QueueSubscribe` for ALL handler subjects defined in the service's AsyncAPI spec
4. Add NATS `Drain()` to the graceful shutdown sequence (before `os.Exit`)
5. Embed `pkg/config.BaseConfig` for configuration loading
6. Call `observability.Init()` and use returned providers for structured logging and OTel tracing

Without steps 1-4, the service starts but cannot process any NATS message. This gap appeared in 2 consecutive runs.

### SDK Usage Mandate
Services MUST use the shared SDK packages, not create their own:
- Use `pkg/observability.NewLogger()` instead of raw `slog.New()`
- Use `pkg/config.BaseConfig` instead of custom config structs
- Use `pkg/tenant.InjectNATSHeaders()` in reply router `Request()` calls to propagate tenant-id, user-id, and roles
- Use `msg.Ack()` on success and `msg.Nak()` on error in all subscriber `wrapHandler` functions

Source: H-01, H-02, H-06, H-07 from implementation code review (run #3)
