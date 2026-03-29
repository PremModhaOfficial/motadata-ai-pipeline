---
name: pact-contracts
description: >
  Pact-go contract testing patterns for Go microservices. Covers consumer
  test setup, interaction definition, provider states, provider verification,
  state handlers, broker integration, versioning with git SHA, and NATS
  event contracts. Keywords: pact, contract test, consumer, provider,
  interaction, state handler, broker, verification, CDC, event schema.
---

# Pact Contracts

Standardizes consumer-driven contract (CDC) testing across all
microservices. NATS event contracts and NATS request-reply contracts
use Pact message testing to prevent breaking changes at deploy time.
There are no gRPC proto contracts -- AsyncAPI specs are the source of
truth for all inter-service contract testing. HTTP contract tests
apply only to the API Gateway's external-facing endpoints.

## When to Activate
- When defining NATS message contracts (events and request-reply payloads) between services
- When writing consumer-side or provider-side contract tests
- When setting up Pact Broker integration for CI/CD
- When defining NATS event schemas as contracts
- When defining API Gateway HTTP contracts for external clients
- Used by: test-generator, code-generator, simulated-qa-engineer

## Consumer Test Setup

The consumer defines what it expects from the provider.

```go
func TestConsumer_GetUserRoles(t *testing.T) {
    mockProvider, err := consumer.NewV4Pact(consumer.MockHTTPProviderConfig{
        Consumer: "access-control-service", Provider: "identity-service",
    })
    require.NoError(t, err)

    err = mockProvider.AddInteraction().
        UponReceiving("a request for user roles").
        WithRequest("GET", "/api/v1/users/user-123/roles", func(b *consumer.V4RequestBuilder) {
            b.Header("Authorization", matchers.Like("Bearer token-abc"))
            b.Header("X-Tenant-ID", matchers.Like("tenant-001"))
        }).
        WillRespondWith(http.StatusOK, func(b *consumer.V4ResponseBuilder) {
            b.Header("Content-Type", matchers.String("application/x-msgpack"))
            b.JSONBody(matchers.Map{
                "success": matchers.Like(true),
                "data": matchers.Map{
                    "user_id": matchers.Like("user-123"),
                    "roles":   matchers.EachLike(matchers.Map{"id": matchers.Like("role-001"), "name": matchers.Like("admin")}, 1),
                },
            })
        }).
        ExecuteTest(t, func(config consumer.MockServerConfig) error {
            client := NewIdentityClient(fmt.Sprintf("http://%s:%d", config.Host, config.Port))
            roles, err := client.GetUserRoles("tenant-001", "user-123", "Bearer token-abc")
            if err != nil { return err }
            assert.NotEmpty(t, roles)
            return nil
        })
    require.NoError(t, err)
}
```

## Provider Verification and State Handlers

The provider verifies it can fulfill all consumer contracts. State handlers set up test data per interaction.

```go
func TestProvider_IdentityService(t *testing.T) {
    verifier := provider.NewVerifier()
    err := verifier.VerifyProvider(t, provider.VerifyRequest{
        ProviderBaseURL: "http://localhost:8081",
        Provider:        "identity-service",
        ProviderVersion: os.Getenv("GIT_SHA"),
        ProviderBranch:  os.Getenv("GIT_BRANCH"),
        PactFiles:       []string{"./pacts/access-control-service-identity-service.json"},
        StateHandlers: map[string]provider.StateHandlerFunc{
            "user exists with roles": func(setup bool, s provider.ProviderState) (provider.ProviderStateResponse, error) {
                if setup { seedUserWithRoles("user-123", []string{"admin", "viewer"}) }
                return nil, nil
            },
            "user does not exist": func(setup bool, s provider.ProviderState) (provider.ProviderStateResponse, error) {
                if setup { clearUsers() }
                return nil, nil
            },
        },
    })
    require.NoError(t, err)
}
```

Consumer declares state: `mockProvider.AddInteraction().Given("user exists with roles").UponReceiving(...)`.
Provider handles it: `setup=true` inserts data, `setup=false` tears down.

## Broker Integration and Versioning

```go
// Provider verifies from broker in CI/CD
err := verifier.VerifyProvider(t, provider.VerifyRequest{
    ProviderBaseURL: "http://localhost:8081", Provider: "identity-service",
    ProviderVersion: os.Getenv("GIT_SHA"), ProviderBranch: os.Getenv("GIT_BRANCH"),
    BrokerURL: os.Getenv("PACT_BROKER_URL"), BrokerToken: os.Getenv("PACT_BROKER_TOKEN"),
    PublishVerificationResults: true,
    ConsumerVersionSelectors: []provider.Selector{{MainBranch: true}, {DeployedOrReleased: true}},
    StateHandlers: stateHandlers,
})
```

```bash
# Publish pacts and gate deployments
pact-broker publish ./pacts --consumer-app-version=$(git rev-parse HEAD) --branch=$(git branch --show-current)
pact-broker can-i-deploy --pacticipant=access-control-service --version=$(git rev-parse HEAD) --to-environment=production
```

Version strategy: use git SHA as consumer/provider version, branch name as tag, `can-i-deploy` gates all deployments.

## NATS JetStream Event Contracts

Define expected event schemas as message pacts. Events are published to
per-service JetStream streams using the subject convention
`tenant.{tenant_id}.{service}.{entity}.{action}`.

```go
func TestConsumer_UserCreatedEvent(t *testing.T) {
    mockProvider, err := consumer.NewV4Pact(consumer.MockHTTPProviderConfig{
        Consumer: "notification-service",
        Provider: "identity-service",
    })
    require.NoError(t, err)

    err = mockProvider.
        AddAsynchronousMessage().
        ExpectsToReceive("a user created event").
        WithMetadata(map[string]string{
            "subject": "tenant.*.identity-service.user.created",
            "stream":  "IDENTITY-SERVICE",
        }).
        WithJSONContent(matchers.Map{
            "event_type": matchers.Like("user.created"),
            "tenant_id":  matchers.Like("tenant-001"),
            "data": matchers.Map{
                "user_id": matchers.Like("user-123"),
                "email":   matchers.Like("new@example.com"),
                "name":    matchers.Like("New User"),
            },
            "timestamp": matchers.Like("2026-01-15T10:00:00Z"),
        }).
        AsType(&UserCreatedEvent{}).
        ConsumedBy(func(contents consumer.AsynchronousMessage) error {
            event := contents.Body.(*UserCreatedEvent)
            assert.Equal(t, "user.created", event.EventType)
            assert.NotEmpty(t, event.Data.UserID)
            return nil
        }).
        Verify(t)
    require.NoError(t, err)
}
```

## NATS JetStream Request-Reply Contracts

In addition to event contracts, verify JetStream request-reply message
schemas for inter-service queries. These replace gRPC proto contracts.
Request-reply uses JetStream reply topics (not core NATS `nc.Request`):
the requester publishes with a `Reply-Subject` header, and the responder
publishes the response to that subject on the requester's reply stream.

```go
func TestConsumer_GetOrderQuery(t *testing.T) {
    mockProvider, err := consumer.NewV4Pact(consumer.MockHTTPProviderConfig{
        Consumer: "api-gateway",
        Provider: "order-service",
    })
    require.NoError(t, err)

    err = mockProvider.
        AddAsynchronousMessage().
        ExpectsToReceive("a get order query response").
        WithMetadata(map[string]string{
            "subject": "tenant.*.order-service.query.get_by_id",
            "stream":  "ORDER-SERVICE",
            "reply_pattern": "api-gateway._reply.{correlation_id}",
        }).
        WithJSONContent(matchers.Map{
            "id":        matchers.Like("order-123"),
            "tenant_id": matchers.Like("tenant-001"),
            "status":    matchers.Like("active"),
            "total":     matchers.Like(99.99),
        }).
        AsType(&OrderDTO{}).
        ConsumedBy(func(contents consumer.AsynchronousMessage) error {
            order := contents.Body.(*OrderDTO)
            assert.NotEmpty(t, order.ID)
            return nil
        }).
        Verify(t)
    require.NoError(t, err)
}
```

Use AsyncAPI specs as the single source of truth for all contract tests.
Pact message contracts should align with the AsyncAPI channel definitions.

## Common Mistakes

1. **Testing provider internals in consumer tests** -- Consumer tests define what the consumer needs, not how the provider implements it. Use `matchers.Like()` for flexible matching.
2. **Missing state handlers** -- Every `Given` state in consumer pacts must have a matching `StateHandlers` entry on the provider. Missing handlers cause silent verification failures.
3. **Not publishing verification results** -- Without `PublishVerificationResults: true`, the broker cannot track compatibility, making `can-i-deploy` unreliable.
4. **Overly strict matchers** -- Using exact values instead of `matchers.Like()` makes contracts brittle. Match by type and structure, not exact content.
5. **Skipping can-i-deploy in CI** -- Deploying without a `can-i-deploy` check defeats the purpose of CDC testing. Gate every deployment on broker compatibility.
6. **Using HTTP contract tests for inter-service communication** -- Inter-service contracts are NATS message contracts (event schemas and request-reply payloads), not HTTP contracts. HTTP contract tests apply only to the API Gateway's external endpoints.
7. **Defining gRPC proto contracts** -- There is no gRPC in the platform. Use AsyncAPI specs and Pact message contracts for all inter-service schema verification.
