<!-- Source: Testing-retro: per-function testcontainers (33+ container starts); SDET review SDET-003 flagged as MEDIUM -->
<!-- Confidence: medium -->
<!-- Run: feedback-run-2 -->
<!-- Target: integration-test-agent prompt | Append to: ## Learned Patterns -->

## Learned Patterns

### TestMain Shared Testcontainer Pattern (from feedback-run-2)
When writing PostgreSQL integration tests, use the TestMain pattern for shared containers:
1. In `TestMain(m *testing.M)`, start ONE PostgreSQL testcontainer for the entire package
2. For each test function, create a fresh database within that container (e.g., `CREATE DATABASE test_<testname>`) to maintain test isolation
3. Run migrations on each per-test database
4. This achieves equivalent isolation to per-function containers with ~90% fewer container start cycles

Per-function testcontainer startup was flagged by SDET review as MEDIUM priority: 33+ test functions each starting their own PostgreSQL container creates significant CI execution overhead and port pressure. The TestMain approach is well-established in Go testing and achieves identical isolation guarantees.
