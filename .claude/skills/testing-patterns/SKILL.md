---
name: testing-patterns
description: >
  Go testing patterns for microservices. Covers table-driven tests with
  subtests, testcontainers-go PostgreSQL setup/teardown, embedded NATS
  server for integration tests, gomock usage (mockgen command, mock setup,
  assertion), httptest handler testing, test fixture loading, benchmark
  test templates, and coverage enforcement. Targets Go 1.22+ with 80%
  minimum coverage.
  Keywords: test, table-driven, testcontainers, gomock, httptest,
  benchmark, coverage, fixture, subtests, integration, unit.
---

# Testing Patterns

Standardizes testing across all microservices: table-driven tests for
units, testcontainers for database integration, embedded NATS for
messaging tests, and gomock for port isolation.

## When to Activate
- When writing unit, integration, or benchmark tests
- When setting up test infrastructure (PostgreSQL, NATS)
- When generating and using mocks for port interfaces
- Used by: component-designer, simulated-senior-developer, simulated-tech-lead

## Table-Driven Tests

```go
func TestCalculateDiscount(t *testing.T) {
    t.Parallel()
    tests := []struct {
        name     string
        quantity int
        price    float64
        want     float64
        wantErr  bool
    }{
        {"no discount under 10", 5, 100.0, 500.0, false},
        {"10% discount at 10+", 10, 100.0, 900.0, false},
        {"negative quantity errors", -1, 100.0, 0, true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            got, err := service.CalculateDiscount(tt.quantity, tt.price)
            if tt.wantErr { if err == nil { t.Fatal("expected error") }; return }
            if err != nil { t.Fatalf("unexpected error: %v", err) }
            if got != tt.want { t.Errorf("got %v, want %v", got, tt.want) }
        })
    }
}
```

## testcontainers-go PostgreSQL

```go
func setupPostgres(t *testing.T) *pgxpool.Pool {
    t.Helper()
    ctx := context.Background()
    container, err := postgres.Run(ctx, "postgres:16-alpine",
        postgres.WithDatabase("testdb"),
        postgres.WithUsername("test"), postgres.WithPassword("test"),
        testcontainers.WithWaitStrategy(
            wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
        ),
    )
    if err != nil { t.Fatalf("starting postgres: %v", err) }
    t.Cleanup(func() { _ = container.Terminate(ctx) })

    connStr, _ := container.ConnectionString(ctx, "sslmode=disable")
    pool, err := pgxpool.New(ctx, connStr)
    if err != nil { t.Fatalf("connecting: %v", err) }
    t.Cleanup(pool.Close)
    applyMigrations(t, pool)
    return pool
}
```

## Embedded NATS Server

```go
func setupNATS(t *testing.T) (*nats.Conn, nats.JetStreamContext) {
    t.Helper()
    srv, err := natsserver.NewServer(&natsserver.Options{
        Port: -1, JetStream: true, StoreDir: t.TempDir(),
    })
    if err != nil { t.Fatalf("creating nats server: %v", err) }
    srv.Start()
    t.Cleanup(srv.Shutdown)
    if !srv.ReadyForConnections(5 * time.Second) { t.Fatal("nats not ready") }

    nc, err := nats.Connect(srv.ClientURL())
    if err != nil { t.Fatalf("connecting: %v", err) }
    t.Cleanup(nc.Close)
    js, _ := nc.JetStream()
    return nc, js
}
```

## gomock Usage

Generate: `mockgen -source=internal/ports/outbound/order_repo.go -destination=internal/ports/outbound/mocks/order_repo_mock.go -package=mocks`

```go
func TestCreateOrderHandler(t *testing.T) {
    ctrl := gomock.NewController(t)
    mockRepo := mocks.NewMockOrderRepository(ctrl)
    mockPub := mocks.NewMockEventPublisher(ctrl)

    mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
    mockPub.EXPECT().Publish(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

    handler := command.NewCreateOrderHandler(mockRepo, mockPub)
    _, err := handler.Handle(context.Background(), model.CreateOrderCommand{})
    if err != nil { t.Fatalf("unexpected error: %v", err) }
}
```

## httptest Handler Testing (API Gateway Only)

httptest is used only for testing API Gateway HTTP handlers. Domain services
do not have HTTP business endpoints -- they use NATS inbound adapters.

```go
func TestCreateHandler(t *testing.T) {
    handler := NewCreateHandler( /* inject mocked deps */ )
    body := `{"name":"test-item","quantity":5}`
    req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    rec := httptest.NewRecorder()
    handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusCreated {
        t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
    }
}
```

## NATS Message Handler Testing

Domain services receive messages via NATS. Use the embedded NATS server to
test NATS subscription handlers and request-reply responders.

```go
func TestOrderCreatedHandler(t *testing.T) {
    nc, js := setupNATS(t)

    // Create stream
    _, err := js.AddStream(&nats.StreamConfig{
        Name:     "ORDERS",
        Subjects: []string{"tenant.*.orders.>"},
    })
    require.NoError(t, err)

    // Register handler under test
    var received atomic.Bool
    sub, err := js.QueueSubscribe("tenant.*.orders.created", "test-group",
        func(msg *nats.Msg) {
            received.Store(true)
            msg.Ack()
        },
        nats.Durable("test-consumer"), nats.ManualAck(),
    )
    require.NoError(t, err)
    t.Cleanup(func() { _ = sub.Drain() })

    // Publish test message
    _, err = js.Publish("tenant.test-tenant.orders.created",
        []byte(`{"id":"order-1","tenant_id":"test-tenant"}`))
    require.NoError(t, err)

    // Wait for handler to process
    require.Eventually(t, func() bool { return received.Load() }, 5*time.Second, 50*time.Millisecond)
}
```

### NATS Request-Reply Handler Testing

```go
func TestGetOrderQueryHandler(t *testing.T) {
    nc, _ := setupNATS(t)

    // Register request-reply handler
    sub, err := nc.Subscribe("tenant.*.order.query.get_by_id", func(msg *nats.Msg) {
        resp := `{"id":"order-1","status":"active"}`
        _ = msg.Respond([]byte(resp))
    })
    require.NoError(t, err)
    t.Cleanup(func() { _ = sub.Drain() })

    // Send request and verify reply
    reply, err := nc.Request("tenant.test-tenant.order.query.get_by_id",
        []byte(`{"order_id":"order-1"}`), 2*time.Second)
    require.NoError(t, err)
    assert.Contains(t, string(reply.Data), "order-1")
}
```

## Test Fixture Loading

```go
func LoadFixture(t *testing.T, name string) []byte {
    t.Helper()
    _, file, _, _ := runtime.Caller(0)
    path := filepath.Join(filepath.Dir(file), "..", "testdata", name)
    data, err := os.ReadFile(path)
    if err != nil { t.Fatalf("loading fixture %s: %v", name, err) }
    return data
}
```

## Benchmark Template

```go
func BenchmarkSerializeOrder(b *testing.B) {
    order := model.Order{ID: uuid.New(), Status: "active"}
    b.ResetTimer()
    b.ReportAllocs()
    for range b.N {
        if _, err := json.Marshal(order); err != nil { b.Fatal(err) }
    }
}
```

## Coverage Enforcement

```bash
go test -race -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | grep total | awk '{print $3}' | \
  awk -F'%' '{if ($1 < 80) { print "FAIL: coverage " $1 "% < 80%"; exit 1 }}'
```

## Common Mistakes

1. **Not using `t.Parallel()`** -- Sequential tests waste CI time.
2. **Sharing test containers** -- Each test should get its own via `t.Cleanup`.
3. **Testing internals** -- Test behavior (inputs/outputs), not internal state.
4. **Missing `-race` flag** -- Always run with `-race` in CI.
5. **Fixtures with absolute paths** -- Use `runtime.Caller` for portability.
