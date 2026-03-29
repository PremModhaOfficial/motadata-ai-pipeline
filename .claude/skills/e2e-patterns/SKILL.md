---
name: e2e-patterns
description: >
  Multi-service end-to-end test patterns for Go microservices. Covers test
  orchestration, API chaining, helper functions, parallel tenant scenarios,
  environment configuration, retry logic for async operations, cleanup with
  t.Cleanup, build tags, and full cross-service provisioning flows.
  Keywords: e2e, end-to-end, integration, API chaining, multi-service,
  tenant isolation, retry, build tag, cleanup, orchestration.
---

# E2E Patterns

Standardizes end-to-end testing across the platform. E2E tests verify
complete user flows spanning multiple microservices, databases, and
message queues. They run against a deployed (or locally composed)
environment with real dependencies.

## When to Activate
- When testing flows that cross service boundaries
- When verifying tenant isolation across the full stack
- When testing async workflows (event-driven state changes)
- When setting up E2E test infrastructure and helpers
- Used by: test-generator, simulated-qa-engineer, simulated-sre

## Build Tag

All E2E tests use a build tag to exclude them from unit test runs.

```go
//go:build e2e

package e2e
```

Run with: `go test -tags=e2e -v ./tests/e2e/...`

## Test Orchestration and API Client

```go
//go:build e2e

package e2e

var (
    baseURL    string
    tenantAID  string
    tenantBID  string
    adminToken string
)

func TestMain(m *testing.M) {
    baseURL = envOrDefault("TEST_BASE_URL", "http://localhost:8080")
    tenantAID = envOrDefault("TEST_TENANT_A_ID", "tenant-aaa-111")
    tenantBID = envOrDefault("TEST_TENANT_B_ID", "tenant-bbb-222")
    adminToken = seedAdminUser(baseURL, tenantAID)
    os.Exit(m.Run())
}

// APIClient wraps HTTP calls with auth and tenant context.
type APIClient struct {
    baseURL, token, tenantID string
    http                     *http.Client
}

func NewAPIClient(baseURL, token, tenantID string) *APIClient {
    return &APIClient{baseURL: baseURL, token: token, tenantID: tenantID, http: &http.Client{}}
}

func (c *APIClient) Get(t *testing.T, path string) *http.Response {
    t.Helper()
    req, _ := http.NewRequest(http.MethodGet, c.baseURL+path, nil)
    req.Header.Set("Authorization", "Bearer "+c.token)
    req.Header.Set("X-Tenant-ID", c.tenantID)
    resp, err := c.http.Do(req)
    require.NoError(t, err)
    return resp
}

func (c *APIClient) Post(t *testing.T, path string, body interface{}) *http.Response {
    t.Helper()
    data, _ := msgpack.Marshal(body)
    req, _ := http.NewRequest(http.MethodPost, c.baseURL+path, bytes.NewReader(data))
    req.Header.Set("Content-Type", "application/x-msgpack")
    req.Header.Set("Authorization", "Bearer "+c.token)
    req.Header.Set("X-Tenant-ID", c.tenantID)
    resp, err := c.http.Do(req)
    require.NoError(t, err)
    return resp
}

func parseResponse[T any](t *testing.T, resp *http.Response) T {
    t.Helper()
    defer resp.Body.Close()
    body, _ := io.ReadAll(resp.Body)
    var envelope struct { Success bool `json:"success"`; Data T `json:"data"` }
    require.NoError(t, msgpack.Unmarshal(body, &envelope))
    return envelope.Data
}
```

## API Chaining

```go
func TestUserProvisioningFlow(t *testing.T) {
    client := NewAPIClient(baseURL, adminToken, tenantAID)

    // Step 1: Create user via identity-service
    createResp := client.Post(t, "/api/v1/users", map[string]string{
        "email": "e2e-user@example.com",
        "name":  "E2E User",
    })
    require.Equal(t, http.StatusCreated, createResp.StatusCode)
    user := parseResponse[UserDTO](t, createResp)
    t.Cleanup(func() { deleteUser(t, client, user.ID) })

    // Step 2: Assign role via access-control-service
    roleResp := client.Post(t, fmt.Sprintf("/api/v1/users/%s/roles", user.ID), map[string]string{
        "role_id": "role-viewer",
    })
    require.Equal(t, http.StatusOK, roleResp.StatusCode)

    // Step 3: Verify effective permissions
    permResp := client.Get(t, fmt.Sprintf("/api/v1/users/%s/permissions", user.ID))
    require.Equal(t, http.StatusOK, permResp.StatusCode)
    perms := parseResponse[PermissionsDTO](t, permResp)
    assert.Contains(t, perms.Actions, "read")
}
```

## Parallel Tenant Scenarios

```go
func TestTenantIsolation_UserVisibility(t *testing.T) {
    t.Parallel()
    clientA := NewAPIClient(baseURL, getToken(t, tenantAID), tenantAID)
    resp := clientA.Post(t, "/api/v1/users", map[string]string{"email": "a@example.com", "name": "A"})
    require.Equal(t, http.StatusCreated, resp.StatusCode)
    userA := parseResponse[UserDTO](t, resp)
    t.Cleanup(func() { deleteUser(t, clientA, userA.ID) })

    clientB := NewAPIClient(baseURL, getToken(t, tenantBID), tenantBID)
    resp = clientB.Get(t, fmt.Sprintf("/api/v1/users/%s", userA.ID))
    assert.Equal(t, http.StatusNotFound, resp.StatusCode, "Tenant B must not see Tenant A's user")
}
```

## Verifying Downstream NATS Event Flow

E2E tests enter via the API Gateway HTTP endpoints, but must verify that
downstream event flow through NATS is correct. Use NATS subscriptions to
intercept and assert on events triggered by HTTP requests.

```go
func TestCreateOrderTriggersNotification(t *testing.T) {
    client := NewAPIClient(baseURL, adminToken, tenantAID)

    // Subscribe to NATS JetStream to intercept downstream events
    nc, _ := nats.Connect(envOrDefault("TEST_NATS_URL", "nats://localhost:4222"))
    t.Cleanup(nc.Close)
    js, _ := nc.JetStream()

    // Use JetStream QueueSubscribe with queue group (mandatory)
    var receivedEvent atomic.Value
    sub, err := js.QueueSubscribe(
        fmt.Sprintf("tenant.%s.order-service.order.created", tenantAID),
        "e2e-test-group",
        func(msg *nats.Msg) {
            receivedEvent.Store(string(msg.Data))
            msg.Ack()
        },
        nats.Durable("e2e-order-watcher"),
        nats.ManualAck(),
    )
    require.NoError(t, err)
    t.Cleanup(func() { _ = sub.Drain() })

    // Step 1: Create order via API Gateway HTTP endpoint
    createResp := client.Post(t, "/api/v1/orders", map[string]string{
        "item": "test-product", "quantity": "1",
    })
    require.Equal(t, http.StatusCreated, createResp.StatusCode)

    // Step 2: Verify NATS event was published downstream
    waitForCondition(t, 10*time.Second, 200*time.Millisecond, "order.created event", func() bool {
        return receivedEvent.Load() != nil
    })

    eventData := receivedEvent.Load().(string)
    assert.Contains(t, eventData, "test-product")
}
```

## Retry Logic for Async Operations

```go
func waitForCondition(t *testing.T, timeout, interval time.Duration, desc string, check func() bool) {
    t.Helper()
    deadline := time.Now().Add(timeout)
    for time.Now().Before(deadline) {
        if check() { return }
        time.Sleep(interval)
    }
    t.Fatalf("timed out waiting for: %s", desc)
}

// Usage: poll until async role assignment propagates
waitForCondition(t, 10*time.Second, 500*time.Millisecond, "role assignment", func() bool {
    resp := client.Get(t, "/api/v1/users/user-123/roles")
    roles := parseResponse[[]RoleDTO](t, resp)
    for _, r := range roles { if r.ID == "role-admin" { return true } }
    return false
})
```

## Cleanup and Environment

Use `t.Cleanup` to delete resources in reverse creation order. Treat 404 as success in cleanup (cascading deletes).

```go
org := createOrg(t, client, "E2E Org")
t.Cleanup(func() { deleteOrg(t, client, org.ID) })
user := createUser(t, client, "e2e@example.com")
t.Cleanup(func() { deleteUser(t, client, user.ID) })
// Cleanup runs: user first, then org
```

```bash
# Run E2E tests
TEST_BASE_URL=http://localhost:8080 TEST_TENANT_A_ID=tenant-a TEST_TENANT_B_ID=tenant-b \
  go test -tags=e2e -v -timeout=5m ./tests/e2e/...
```

## Common Mistakes

1. **Not using build tags** -- Without `//go:build e2e`, slow E2E tests run during `go test ./...` and break CI unit test jobs.
2. **Missing cleanup** -- Leftover test data causes flaky subsequent runs. Always use `t.Cleanup` with idempotent delete operations.
3. **Hardcoded wait times** -- Use polling with `waitForCondition` instead of `time.Sleep(5*time.Second)`. Fixed sleeps are either too long (slow CI) or too short (flaky).
4. **Testing against shared environments without tenant isolation** -- Always use dedicated tenant IDs for E2E tests. Never run against production tenant data.
5. **Not handling 404 in cleanup** -- Resources may already be deleted by cascading deletes. Treat 404 as success in cleanup functions.
