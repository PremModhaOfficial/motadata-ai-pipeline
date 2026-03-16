---
name: ddd-decomposition
description: >
  Domain-Driven Design decomposition skill for multi-tenant microservice
  platforms. Guides identification of bounded contexts, selection of
  aggregate roots, decisions between shared kernel and anti-corruption
  layer boundaries, production of context maps, and provides a service
  boundary decision framework. Targets Go 1.22+ microservices on AWS EKS
  with PostgreSQL 16 and NATS JetStream.
  Keywords: DDD, bounded context, aggregate root, context mapping,
  domain events, ubiquitous language, anti-corruption layer, shared
  kernel, service decomposition, multi-tenant.
---

## When to Activate

Activate when decomposing a platform into bounded contexts, defining
aggregate roots, drawing context maps, or deciding whether two capabilities
belong in one service or two.

Used by: system-decomposer, architecture-lead.

## Bounded Context Identification

### Context Discovery Process

Bounded contexts emerge from the domain itself. Follow this process to
identify them for any software system:

1. Identify the core domain and supporting subdomains.
2. Map the nouns in domain expert language (ubiquitous language).
3. Group nouns that change together and share invariants.
4. Look for linguistic boundaries: same word, different meaning across groups.
5. Verify each context has a single authoritative data owner.
6. Confirm each context can be deployed independently.
7. Validate against team boundaries (Conway's Law alignment).

### Context Table Template

Document each discovered context using this format:

| Context | Core Entities | Owner Service |
|---------|---------------|---------------|
| *<Context Name>* | *<Entity1, Entity2, ...>* | *<service-name>* |

**Examples across domains:**

*E-commerce:*

| Context | Core Entities | Owner Service |
|---------|---------------|---------------|
| Catalog | Product, Category, PriceList | catalog-service |
| Ordering | Order, OrderLine, Cart | order-service |
| Payment | Payment, Refund, Invoice | payment-service |
| Fulfillment | Shipment, Warehouse, Inventory | fulfillment-service |
| Customer | CustomerProfile, Address, Preferences | customer-service |

*ITSM:*

| Context | Core Entities | Owner Service |
|---------|---------------|---------------|
| Ticketing | Incident, ServiceRequest, Problem | ticket-service |
| Asset Management | Asset, License, Contract | asset-service |
| SLA Management | SLAPolicy, SLATarget, Breach | sla-service |

*Healthcare:*

| Context | Core Entities | Owner Service |
|---------|---------------|---------------|
| Patient Records | Patient, MedicalHistory, Allergy | patient-service |
| Scheduling | Appointment, Provider, TimeSlot | scheduling-service |
| Billing | Claim, Invoice, InsurancePlan | billing-service |

Every multi-tenant platform should also include these cross-cutting contexts:

| Context | Core Entities | Owner Service |
|---------|---------------|---------------|
| Notification | Channel, Template, DeliveryRecord | notification-service |
| Analytics | Metric, Report, Dashboard | analytics-service |
| Tenant Management | Tenant, Subscription, BillingPlan | tenant-service |
| Identity | User, Role, Permission, Group | identity-service (Cognito) |

## Aggregate Root Selection Criteria

An entity qualifies as an aggregate root when it satisfies ALL of:

1. **Identity** -- it has a globally unique identifier (UUID).
2. **Consistency boundary** -- all invariants within the aggregate can be
   enforced transactionally without crossing a network call.
3. **Lifecycle owner** -- child entities do not exist without the root
   (e.g., OrderLine does not exist without Order).
4. **Concurrency unit** -- optimistic locking version lives on the root.
5. **Size discipline** -- the aggregate is small enough to load in a single
   query; large collections are separate aggregates linked by ID.

### Aggregate Sizing Rule

If loading the aggregate requires joining more than 3 tables or the payload
exceeds 64 KB in typical use, split it into smaller aggregates connected by
domain events.

## Shared Kernel vs Anti-Corruption Layer

### Shared Kernel

Use when two contexts are owned by the **same team** and share a small,
stable set of types.

Allowed shared kernel types in a typical project:

- `pkg/domain/tenant.go` -- TenantID value object
- `pkg/domain/pagination.go` -- cursor pagination types
- `pkg/domain/audit.go` -- audit metadata struct
- `pkg/domain/money.go` -- monetary value object

Rules:
- Maximum 10 types in the shared kernel.
- Every change requires approval from all consuming teams.
- No business logic in the shared kernel -- value objects and DTOs only.

### Anti-Corruption Layer (ACL)

Use when contexts are owned by **different teams** or the upstream model is
unstable.

```
// GOOD: ACL translates upstream external model into local domain model
// internal/<context>/adapters/<upstream>_acl.go

type UpstreamTranslator struct {
    client upstream.Client
}

func (t *UpstreamTranslator) FetchLocalModel(
    ctx context.Context,
    tenantID string,
    entityID string,
) (local.DomainModel, error) {
    raw, err := t.client.GetEntity(ctx, tenantID, entityID)
    if err != nil {
        return local.DomainModel{}, fmt.Errorf("upstream acl: %w", err)
    }
    return translateToLocalModel(raw), nil
}
```

## Context Mapping Patterns

| Pattern | When to Use |
|---------|-------------|
| Partnership | Two contexts co-evolve; same team, aligned roadmaps |
| Customer-Supplier | Upstream provides API; downstream adapts |
| Conformist | Downstream adopts upstream model as-is (e.g., Cognito user model) |
| ACL | Downstream protects itself from upstream changes |
| Open Host Service | Upstream publishes a well-defined public API / events |
| Published Language | Shared event schema (CloudEvents + AsyncAPI) |

### Example Context Maps

**E-commerce:**
```
Ordering <--[Partnership]--> Payment
Ordering --[Open Host/Events]--> Fulfillment
Ordering --[Open Host/Events]--> Notification
Catalog --[Customer-Supplier]--> Ordering
Identity (Cognito) <--[Conformist]-- All Services
Tenant Management --[Published Language]--> All Services
```

**ITSM:**
```
Ticketing <--[Partnership]--> SLA Management
Ticketing --[Open Host/Events]--> Notification
Asset Management --[Customer-Supplier]--> CMDB
```

Adapt the patterns to your domain -- the key is that every relationship
between contexts is explicitly mapped and documented.

## Service Boundary Decision Framework

### When to SPLIT into Separate Services

Score each criterion 0-2. Split if total >= 6.

| # | Criterion | Score |
|---|-----------|-------|
| 1 | Different deployment cadences | 0-2 |
| 2 | Different scaling profiles (CPU vs I/O) | 0-2 |
| 3 | Different data storage requirements | 0-2 |
| 4 | Owned by different teams | 0-2 |
| 5 | Distinct bounded context language | 0-2 |
| 6 | Failure in one must not cascade to the other | 0-2 |

### When to MERGE into One Service

- Combined entity count < 5 aggregates.
- Both capabilities always deploy together.
- Splitting would require synchronous calls to maintain a single transaction.
- Total team size is <= 3 engineers covering both areas.

## Inter-Context Communication: NATS-Only

Bounded context boundaries are enforced by NATS subject hierarchies. ALL
inter-context communication uses domain events via NATS pub/sub or NATS
request-reply. No synchronous HTTP or gRPC calls between bounded contexts.

- **Events (async)**: `tenant.{id}.<domain>.<event_type>` via NATS JetStream pub/sub
- **Queries (sync-style)**: `tenant.{id}.<domain>.query.<operation>` via NATS request-reply
- **HTTP**: Only at the API Gateway boundary for external clients

Each bounded context owns its NATS subject namespace (the `{domain}` segment).
Cross-context subscriptions are explicit and documented in the context map.

## Domain Event Design

Events flow between contexts via NATS JetStream using CloudEvents envelope.

```go
// GOOD: Domain event follows naming convention and is immutable
// internal/<context>/domain/events.go

type EntityCreatedEvent struct {
    TenantID    string    `json:"tenant_id"`
    EntityID    string    `json:"entity_id"`
    Name        string    `json:"name"`
    Category    string    `json:"category"`
    CreatedBy   string    `json:"created_by,omitempty"`
    OccurredAt  time.Time `json:"occurred_at"`
}

// Subject returns the NATS subject for this event.
func (e EntityCreatedEvent) Subject() string {
    return fmt.Sprintf("tenant.%s.<domain>.<event_type>", e.TenantID)
    // e.g., "tenant.%s.orders.created" or "tenant.%s.tickets.created"
}
```

```go
// BAD: Mutable event, no tenant scoping, generic name
type Event struct {
    Type string
    Data map[string]interface{}
}
```

## Examples

### GOOD: Aggregate Root with Invariant Enforcement

```go
// internal/<context>/domain/<entity>.go

type Order struct {
    ID          uuid.UUID
    TenantID    string
    Status      OrderStatus
    Priority    Priority
    Title       string
    Description string
    AssigneeID  *string
    Version     int
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// Complete enforces the invariant: only active orders can be completed.
func (o Order) Complete(resolution string, now time.Time) (Order, error) {
    if o.Status != StatusActive && o.Status != StatusInProgress {
        return o, fmt.Errorf("cannot complete entity in status %s", o.Status)
    }
    return Order{
        ID:          o.ID,
        TenantID:    o.TenantID,
        Status:      StatusCompleted,
        Priority:    o.Priority,
        Title:       o.Title,
        Description: o.Description,
        AssigneeID:  o.AssigneeID,
        Version:     o.Version + 1,
        CreatedAt:   o.CreatedAt,
        UpdatedAt:   now,
    }, nil
}
```

### BAD: Aggregate Root That Mutates In-Place

```go
// BAD: Mutates receiver, no invariant check, no version bump
func (o *Order) Complete() {
    o.Status = StatusCompleted
}
```

### GOOD: Context Boundary in SQL -- Separate Schemas

```sql
-- Each bounded context owns its own PostgreSQL schema.
CREATE SCHEMA IF NOT EXISTS ordering;
CREATE SCHEMA IF NOT EXISTS inventory;
CREATE SCHEMA IF NOT EXISTS billing;

-- Ordering context never directly queries inventory tables.
-- Cross-context reads go through the service API or event projections.
```

### BAD: Cross-Context Join

```sql
-- BAD: Ordering query joins directly into inventory schema
SELECT o.id, i.name
FROM ordering.orders o
JOIN inventory.items i ON i.id = o.item_id;
```

## Common Mistakes

1. **Treating CRUD resources as bounded contexts.** A "Users" CRUD is not a
   bounded context. Group by business capability (Identity, Tenant Mgmt),
   not by database table.

2. **Oversized aggregates.** Loading an entire entity with all 10,000
   child records in one aggregate. Large collections should be a separate
   aggregate linked by parent ID.

3. **HTTP or gRPC calls between bounded contexts.** All inter-context
   communication must use NATS JetStream (pub/sub for events, request-reply
   for queries). If Context A needs data from Context B, use NATS
   request-reply, not HTTP or gRPC. For write-side coordination, use
   domain events via NATS pub/sub.

4. **Shared database across contexts.** Two services reading/writing the
   same table breaks context autonomy. Each context owns its schema.

5. **Skipping ubiquitous language validation.** If domain experts use one
   term but the code uses another, the model diverges from reality.
   Align code names with domain language.

6. **Putting business logic in the shared kernel.** The shared kernel
   carries value objects and DTOs only -- never validation rules, workflow
   logic, or policies.
