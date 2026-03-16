---
name: go-hexagonal-architecture
description: Provides Go hexagonal (ports and adapters) architecture patterns for multi-tenant microservices. Covers package structure (cmd/, internal/domain/, internal/application/, internal/ports/, internal/adapters/), port interface design, adapter implementation, domain model isolation, and application service layer. Use when designing microservice package layouts, dependency injection wiring, or service internal structure.
---

# Go Hexagonal Architecture

Standardizes the internal package layout for every microservice using hexagonal (ports and adapters) architecture. Domain logic stays isolated from infrastructure; all external dependencies flow through port interfaces.

## When to Activate
- When designing the internal package structure of a Go microservice
- When defining port interfaces for repositories, messaging, or external integrations
- When implementing adapters for PostgreSQL, NATS, or third-party services
- When wiring application services with dependency injection
- When reviewing service structure for proper domain isolation
- Used by: component-designer, simulated-senior-developer, simulated-tech-lead

## Package Structure

Every microservice follows this canonical layout. Replace `<service-name>` and `<entity>` with your domain (e.g., `order-service`/`order`, `patient-service`/`patient`, `account-service`/`account`):

### Domain Service Layout (NATS-primary inbound)

For all domain services, the primary inbound adapter is NATS (subscriptions
for events, request-reply handlers for queries). HTTP inbound adapters are
NOT used for inter-service communication. Only the API Gateway has HTTP
inbound adapters for business endpoints.

```
services/<service-name>/
├── cmd/
│   └── server/
│       └── main.go              # Wiring, config, graceful shutdown
├── internal/
│   ├── domain/
│   │   ├── model/
│   │   │   ├── <entity>.go      # Domain entities, value objects
│   │   │   └── rule.go
│   │   ├── event/
│   │   │   └── <entity>_events.go # Domain events
│   │   └── service/
│   │       └── <entity>_svc.go  # Domain services (pure logic, no I/O)
│   ├── application/
│   │   ├── command/
│   │   │   └── create_<entity>.go # Command handlers (use-case orchestration)
│   │   ├── query/
│   │   │   └── get_<entity>.go    # Query handlers
│   │   └── dto/
│   │       └── <entity>_dto.go    # Input/output DTOs for the application layer
│   ├── ports/
│   │   ├── inbound/
│   │   │   └── <entity>_api.go    # Inbound port interfaces
│   │   └── outbound/
│   │       ├── <entity>_repo.go   # Repository port
│   │       ├── event_pub.go       # Messaging port (NATS publish)
│   │       └── service_query.go   # Inter-service query port (NATS request-reply)
│   └── adapters/
│       ├── inbound/
│       │   └── nats/
│       │       ├── subscriber.go  # NATS event subscriber adapter
│       │       └── responder.go   # NATS request-reply responder adapter
│       └── outbound/
│           ├── postgres/
│           │   └── <entity>_repo.go # PostgreSQL adapter
│           ├── nats/
│           │   ├── event_pub.go     # NATS publisher adapter
│           │   └── requester.go     # NATS request-reply client adapter
│           └── email/
│               └── notifier.go      # Email adapter (via NATS to notification service)
├── migrations/
│   ├── 000001_create_<entities>.up.sql
│   └── 000001_create_<entities>.down.sql
└── config/
    └── config.go                  # Service-specific config struct
```

### API Gateway Layout (HTTP-primary inbound)

Only the API Gateway has HTTP inbound adapters for business endpoints.
It translates HTTP requests into NATS request-reply calls to domain services.

```
services/api-gateway/
├── cmd/server/main.go
├── internal/
│   ├── adapters/
│   │   ├── inbound/
│   │   │   └── http/
│   │   │       └── handler.go     # HTTP adapter (external client endpoints)
│   │   └── outbound/
│   │       └── nats/
│   │           └── requester.go   # NATS request-reply to domain services
│   ├── ports/
│   │   ├── inbound/
│   │   │   └── gateway_api.go     # HTTP inbound port
│   │   └── outbound/
│   │       └── service_client.go  # Inter-service query port (NATS)
│   └── middleware/                 # Auth, rate limit, tenant extraction
└── config/config.go
```

### Package Rules

| Rule | Rationale |
|------|-----------|
| `domain/` imports NOTHING outside `domain/` | Domain must be pure, testable without infrastructure |
| `application/` imports `domain/` and `ports/` only | Orchestrates use cases via port interfaces |
| `ports/` imports `domain/` types only | Interfaces reference domain models, not adapter types |
| `adapters/` imports `ports/`, `domain/`, and external libs | Adapters implement ports with real infrastructure |
| `cmd/` wires everything together | The composition root, no business logic |

## Port Interface Design

### Repository Port

```go
// internal/ports/outbound/<entity>_repo.go
package outbound

import (
	"context"

	"github.com/google/uuid"
	"github.com/yourorg/<service-name>/internal/domain/model"
)

// OrderRepository defines data access operations for orders.
// Every method receives tenant context to enforce data isolation.
type OrderRepository interface {
	FindByID(ctx context.Context, tenantID, orderID uuid.UUID) (*model.Order, error)
	FindByFilter(ctx context.Context, tenantID uuid.UUID, filter model.OrderFilter) ([]model.Order, error)
	Create(ctx context.Context, order *model.Order) error
	Update(ctx context.Context, order *model.Order) error
	Delete(ctx context.Context, tenantID, orderID uuid.UUID) error
}
```

### Messaging Port (NATS Publish)

```go
// internal/ports/outbound/event_pub.go
package outbound

import "context"

// EventPublisher abstracts the messaging infrastructure.
// Implementations target NATS JetStream in this project.
type EventPublisher interface {
	Publish(ctx context.Context, subject string, payload []byte) error
	PublishAsync(ctx context.Context, subject string, payload []byte) error
}
```

### Inter-Service Query Port (NATS Request-Reply)

```go
// internal/ports/outbound/service_query.go
package outbound

import "context"

// ServiceQuerier abstracts NATS request-reply calls to other services.
// This replaces HTTP clients and gRPC stubs for inter-service queries.
type ServiceQuerier interface {
	Query(ctx context.Context, subject string, request []byte) ([]byte, error)
}
```

### External Service Port (via NATS)

```go
// internal/ports/outbound/notification.go
package outbound

import (
	"context"

	"github.com/google/uuid"
)

// Notifier abstracts notification delivery via NATS to the notification service.
// No direct HTTP calls to other services -- communication goes through NATS.
type Notifier interface {
	SendEntityCreated(ctx context.Context, tenantID uuid.UUID, entityID uuid.UUID) error
	SendDeadlineApproaching(ctx context.Context, tenantID uuid.UUID, entityID uuid.UUID) error
}
```

## Adapter Implementation

Adapters implement port interfaces with real infrastructure dependencies.

```go
// internal/adapters/outbound/postgres/<entity>_repo.go
package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourorg/<service-name>/internal/domain/model"
	"github.com/yourorg/<service-name>/internal/ports/outbound"
)

// Compile-time interface check.
var _ outbound.OrderRepository = (*OrderRepo)(nil)

// OrderRepo implements OrderRepository using PostgreSQL.
type OrderRepo struct {
	pool *pgxpool.Pool
}

// NewOrderRepo returns a new PostgreSQL-backed OrderRepository.
func NewOrderRepo(pool *pgxpool.Pool) *OrderRepo {
	return &OrderRepo{pool: pool}
}

// FindByID retrieves an order by ID within a tenant boundary.
func (r *OrderRepo) FindByID(ctx context.Context, tenantID, orderID uuid.UUID) (*model.Order, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, customer_id, status, created_at, updated_at
		 FROM orders WHERE tenant_id = $1 AND id = $2`,
		tenantID, orderID,
	)
	o := &model.Order{}
	if err := row.Scan(&o.ID, &o.TenantID, &o.CustomerID, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
		return nil, fmt.Errorf("finding order %s: %w", orderID, err)
	}
	return o, nil
}
```

## Application Service Layer

Application services orchestrate use cases by composing domain logic with port calls.

```go
// internal/application/command/create_order.go
package command

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/yourorg/<service-name>/internal/domain/model"
	"github.com/yourorg/<service-name>/internal/ports/outbound"
)

// CreateOrderHandler orchestrates order creation.
type CreateOrderHandler struct {
	repo      outbound.OrderRepository
	publisher outbound.EventPublisher
}

// NewCreateOrderHandler returns a handler wired to its ports.
func NewCreateOrderHandler(repo outbound.OrderRepository, pub outbound.EventPublisher) *CreateOrderHandler {
	return &CreateOrderHandler{repo: repo, publisher: pub}
}

// Handle executes the create-order use case.
func (h *CreateOrderHandler) Handle(ctx context.Context, cmd model.CreateOrderCommand) (*model.Order, error) {
	order := model.NewOrder(cmd)

	if err := h.repo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("creating order: %w", err)
	}

	payload, err := json.Marshal(order)
	if err != nil {
		return nil, fmt.Errorf("marshalling order event: %w", err)
	}

	subject := fmt.Sprintf("tenant.%s.order.created", order.TenantID)
	if err := h.publisher.Publish(ctx, subject, payload); err != nil {
		return nil, fmt.Errorf("publishing order.created: %w", err)
	}

	return order, nil
}
```

## Composition Root (cmd/main.go)

```go
// cmd/server/main.go
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourorg/<service-name>/internal/adapters/outbound/postgres"
	natspub "github.com/yourorg/<service-name>/internal/adapters/outbound/nats"
	"github.com/yourorg/<service-name>/internal/application/command"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, "postgres://localhost:5432/appdb")
	if err != nil {
		log.Fatalf("connecting to database: %v", err)
	}
	defer pool.Close()

	repo := postgres.NewOrderRepo(pool)
	pub := natspub.NewPublisher( /* nats conn */ )
	handler := command.NewCreateOrderHandler(repo, pub)

	_ = handler // wire into HTTP/NATS inbound adapters
	<-ctx.Done()
}
```

## Examples

### GOOD
```go
// Domain model depends on nothing external.
// internal/domain/model/order.go
package model

import (
	"time"

	"github.com/google/uuid"
)

// Order represents the core order entity.
type Order struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	CustomerID uuid.UUID
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
```

### BAD
```go
// WRONG: Domain model imports infrastructure (pgx).
package model

import (
	"github.com/jackc/pgx/v5"
)

type Order struct {
	Row pgx.Row // Domain leaks infrastructure detail
}
```

### GOOD
```go
// Compile-time interface satisfaction check.
var _ outbound.OrderRepository = (*OrderRepo)(nil)
```

### BAD
```go
// WRONG: No compile-time check. A broken adapter is only caught at runtime.
type OrderRepo struct{}
// Missing: var _ outbound.OrderRepository = (*OrderRepo)(nil)
```

## Common Mistakes

1. **Domain imports infrastructure packages** -- The `domain/` package must never import `pgx`, `nats`, `net/http`, or any adapter library. If domain code needs I/O, define a port interface in `ports/outbound/` and inject the adapter.

2. **Business logic in adapters** -- Adapters (NATS subscribers, request-reply responders) should only translate between external formats and application-layer calls. Move validation, orchestration, and rules into `application/` or `domain/service/`.

3. **Skipping compile-time interface checks** -- Always add `var _ PortInterface = (*Adapter)(nil)` in every adapter file. Without this, interface drift goes undetected until runtime.

4. **Putting wiring logic in application services** -- Constructor calls, config parsing, and connection setup belong in `cmd/`. Application services receive fully constructed dependencies through their constructors.

5. **Missing TenantID in port method signatures** -- Every method that queries or mutates data must accept tenant context. A repository method without `tenantID` breaks tenant isolation.

6. **Using HTTP inbound adapters for inter-service communication** -- Domain services must NOT have HTTP inbound adapters for business endpoints. Only the API Gateway has HTTP inbound adapters. Domain services use NATS inbound adapters (subscriptions for events, responders for request-reply queries).
