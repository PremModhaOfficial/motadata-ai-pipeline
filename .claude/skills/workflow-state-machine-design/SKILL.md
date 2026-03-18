---
name: workflow-state-machine-design
description: >
  Guides design of workflow engines and finite state machines for entity
  lifecycles in Go 1.26+ multi-tenant systems. Covers state definitions,
  transition guards, side effects (notifications, timer/deadline updates,
  NATS JetStream events), table-driven versus state pattern implementation,
  tenant-configurable workflow definitions stored in PostgreSQL 16, and
  deadline/timer integration with business-hours calendars. Produces
  pseudocode with complexity analysis and test scenarios for domain entity
  state machines across any business domain.
---

## When to Activate

Activate when designing or reviewing state machines, workflow engines, or
entity lifecycle logic for any multi-tenant platform.

**Triggers:**
- Defining entity states, transitions, or lifecycle rules
- Designing timer/deadline start/pause/stop behavior
- Making table-driven vs state pattern decisions in Go
- Implementing tenant-configurable workflows
- Reviewing workflow engine designs for correctness

**Used by:** algorithm-designer, component-designer

---

## Core State Model

### Generic Entity Lifecycle Pattern

Most business entities follow a lifecycle with creation, active processing,
waiting, completion, and archival stages. The specific states depend on the
domain.

```
Created --> Active --> InProgress --> Waiting --> InProgress (resume)
                          |                          |
                          +-------> Completed -------+
                                        |
                                        v
                                     Archived
```

**Example lifecycles by domain:**
- **E-commerce order:** Placed -> Confirmed -> Fulfilling -> Shipped -> Delivered -> Closed
- **ITSM ticket:** New -> Open -> InProgress -> Pending -> Resolved -> Closed
- **Loan application:** Submitted -> UnderReview -> Approved/Rejected -> Disbursed -> Closed
- **Content moderation:** Submitted -> InReview -> Approved/Flagged -> Published/Removed

**Canonical states** (baseline for all tenants, customize per domain):

| State      | Timer      | Description                          |
|------------|------------|--------------------------------------|
| Created    | Stopped    | Entity created, not yet processed    |
| Active     | Running    | Accepted/triaged, awaiting action    |
| InProgress | Running    | Actively being worked                |
| Waiting    | Paused     | Blocked on external input            |
| Completed  | Stopped    | Processing finished, awaiting review |
| Archived   | Stopped    | Final state, read-only               |

### State Representation in Go

```go
// State is a string type for readability and database storage.
type State string

const (
    StateCreated    State = "created"
    StateActive     State = "active"
    StateInProgress State = "in_progress"
    StateWaiting    State = "waiting"
    StateCompleted  State = "completed"
    StateArchived   State = "archived"
)
```

---

## Transition Guards

A guard is a pure function that returns an error if the transition is not allowed.
Guards MUST NOT mutate state or produce side effects.

```go
// Guard checks whether a transition is permitted.
// Returns nil if allowed, a domain error otherwise.
type Guard func(ctx context.Context, entity Entity) error
```

**Example guards (customize per domain):**

| Transition              | Guard                                          |
|-------------------------|------------------------------------------------|
| Created -> Active       | OwnerAssigned, RequiredFieldsSet               |
| Active -> InProgress    | OwnerAssigned                                  |
| InProgress -> Waiting   | WaitReasonProvided                             |
| InProgress -> Completed | CompletionCriterionMet                         |
| Completed -> Archived   | ReviewPeriodElapsed OR StakeholderConfirmed     |
| Completed -> Active     | ReopenReasonProvided                           |

Guards compose with AND semantics: all guards for a transition must pass.

---

## Side Effects

Side effects execute AFTER a successful transition. They are separate functions
from guards to maintain single responsibility.

```go
// SideEffect runs after a transition completes successfully.
// Receives the old and new state for context.
type SideEffect func(ctx context.Context, entity Entity, from, to State) error
```

**Example side effects per transition:**

| Transition              | Side Effects                                            |
|-------------------------|---------------------------------------------------------|
| Created -> Active       | StartDeadlineTimer, PublishEntityActivated, NotifyOwner |
| Active -> InProgress    | PublishStatusChanged, UpdateAssignmentMetrics           |
| InProgress -> Waiting   | PauseDeadlineTimer, PublishStatusChanged, NotifyStakeholder |
| Waiting -> InProgress   | ResumeDeadlineTimer, PublishStatusChanged               |
| InProgress -> Completed | StopDeadlineTimer, PublishEntityCompleted, NotifyStakeholder |
| Completed -> Archived   | PublishEntityArchived, FinalizeAuditTrail               |
| Completed -> Active     | RestartDeadlineTimer, PublishEntityReopened, NotifyOwner |

Side effects publish domain events via JetStream `js.PublishMsg` (core NATS
`nc.Publish` is FORBIDDEN) on subject pattern:
`tenant.{tenant_id}.{service}.{entity_type}.{event_type}`

---

## Table-Driven vs State Pattern

### Decision Framework

| Criteria                    | Table-Driven              | State Pattern (interface) |
|-----------------------------|---------------------------|---------------------------|
| Number of states            | Works well for 4-15       | Better for 15+            |
| Per-state behavior variance | Low (same guard/effect)   | High (unique per state)   |
| Tenant configurability      | Easy (load from DB/JSON)  | Harder (code changes)     |
| Runtime modification        | Supported                 | Requires restart          |
| Testability                 | Excellent (data-driven)   | Good (per-state unit)     |
| Go idiom fit                | Preferred for most domains| Heavier abstraction       |

**Recommendation:** Table-driven for most multi-tenant workflows. Typical
business entity lifecycles have a moderate number of states with uniform
transition logic, and tenant configurability is a hard requirement.

### Table-Driven Implementation Pattern

```go
// Transition defines a single allowed state change.
type Transition struct {
    From        State
    To          State
    Guards      []Guard
    SideEffects []SideEffect
}

// WorkflowDefinition is a complete tenant-configurable state machine.
type WorkflowDefinition struct {
    TenantID       string
    WorkflowID     string
    EntityType     string
    States         []State
    Transitions    []Transition
    InitialState   State
    TerminalStates []State
}

// Engine executes transitions against a workflow definition.
type Engine struct {
    definition         WorkflowDefinition
    guardRegistry      map[string]Guard
    sideEffectRegistry map[string]SideEffect
}
```

The `guardRegistry` and `sideEffectRegistry` map string names (stored in DB)
to actual Go functions, enabling tenant-configurable workflows without
arbitrary code execution.

---

## Tenant-Configurable Workflows

Each tenant can customize:
1. **Which states exist** (subset or superset of canonical states)
2. **Which transitions are allowed** (restrict or add paths)
3. **Which guards apply** (from a registered guard catalog)
4. **Which side effects fire** (from a registered effect catalog)

### Storage Schema (PostgreSQL 16)

```sql
-- Per-tenant database: no tenant_id column needed (each tenant has its own DB)
CREATE TABLE workflow_definitions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL,
    entity_type     TEXT NOT NULL,  -- domain entity type, e.g., 'order', 'request', 'application'
    definition_json JSONB NOT NULL, -- serialized WorkflowDefinition
    version         INT NOT NULL DEFAULT 1,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (entity_type, is_active) WHERE is_active = true
);
```

### Loading and Caching

- Load workflow definition on first use per tenant, cache in memory
- Invalidate cache on JetStream event `tenant.{tenant_id}.{service}.workflow.updated`
- Use read-through cache pattern with TTL fallback (5 min)
- Never serve stale definitions for guard evaluation

---

## Deadline/Timer Integration

### Timer Behavior Per State

```go
type TimerAction string

const (
    TimerStart  TimerAction = "start"
    TimerPause  TimerAction = "pause"
    TimerResume TimerAction = "resume"
    TimerStop   TimerAction = "stop"
)

// Map state transitions to timer actions.
var timerActions = map[State]TimerAction{
    StateActive:     TimerStart,
    StateInProgress: TimerResume,
    StateWaiting:    TimerPause,
    StateCompleted:  TimerStop,
    StateArchived:   TimerStop,
}
```

### Business Hours Calculation

Elapsed time for deadlines counts only business hours, which are tenant-configurable:
- Per-tenant business calendar (holidays, work hours)
- Store calendar in `tenant_business_calendars` table
- Compute elapsed = sum of business-hour intervals between timer events
- Use `pgx` interval arithmetic for DB-side calculations where possible

### Breach Prediction

Predict deadline breach by computing remaining business-hour budget:
```
remaining = deadline_target - elapsed_business_hours
if remaining < threshold:
    publish warning event
if remaining <= 0:
    publish breach event, trigger escalation
```

---

## Examples

### GOOD

```go
// Table-driven: tenant workflow loaded from DB, guards are pure functions.
func (e *Engine) Transition(ctx context.Context, entity Entity, to State) (Entity, error) {
    tr, err := e.findTransition(entity.Status, to)
    if err != nil {
        return entity, fmt.Errorf("invalid transition %s -> %s: %w", entity.Status, to, err)
    }
    for _, g := range tr.Guards {
        if err := g(ctx, entity); err != nil {
            return entity, fmt.Errorf("guard failed for %s -> %s: %w", entity.Status, to, err)
        }
    }
    updated := entity.WithStatus(to) // immutable update
    for _, effect := range tr.SideEffects {
        if err := effect(ctx, updated, entity.Status, to); err != nil {
            return entity, fmt.Errorf("side effect failed for %s -> %s: %w", entity.Status, to, err)
        }
    }
    return updated, nil
}
```

```go
// Guard as a pure function - no side effects, no I/O.
func OwnerAssigned(_ context.Context, e Entity) error {
    if e.OwnerID == "" {
        return ErrOwnerRequired
    }
    return nil
}
```

### BAD

```go
// BAD: Mutating entity in place.
func (e *Engine) Transition(entity *Entity, to State) {
    entity.Status = to  // mutation
}

// BAD: Guard that writes to the database (side effect in guard).
func OwnerAssigned(ctx context.Context, e Entity, db *sql.DB) error {
    db.ExecContext(ctx, "UPDATE entities SET checked_at = now()") // side effect!
    if e.OwnerID == "" {
        return errors.New("no owner")
    }
    return nil
}

// BAD: Hardcoded transitions (not tenant-configurable).
switch entity.Status {
case "created":
    entity.Status = "active"  // no guards, no side effects, not configurable
}

// BAD: Missing TenantID on workflow definition.
type WorkflowDefinition struct {
    ID     string
    States []State  // no TenantID - violates multi-tenancy requirement
}
```

---

## Common Mistakes

1. **Mixing guards and side effects.** Guards must be pure predicate functions.
   Side effects (notifications, event publishing, timer updates) belong in
   separate functions that run only after all guards pass. Combining them makes
   transitions non-atomic and hard to test.

2. **Hardcoding state machines instead of loading from configuration.** Every
   tenant may have a different workflow. Store workflow definitions in each
   tenant's database, load them at runtime via TenantRouter, and cache with
   invalidation via NATS events.

3. **Forgetting timer actions on new transitions.** Every transition must
   declare its timer effect. Missing a pause on Waiting or a resume on
   InProgress causes deadline calculation drift. Map timer actions in the
   transition table, not in scattered if-statements.

4. **Not handling the reopen path.** Reopening a completed entity must
   restart the deadline timer, re-notify the owner, and publish a reopen event.
   Omitting this transition creates a dead end where stakeholders cannot reopen
   incorrectly completed work items.

5. **Ignoring context.Context in guards and side effects.** All guard and side
   effect functions must accept `context.Context` as the first parameter to
   support cancellation, timeouts, tenant propagation, and OpenTelemetry
   tracing.

6. **Storing Go function references in the database.** The database stores
   guard and side effect names as strings. A registry maps names to functions
   at startup. Never attempt to serialize Go functions or use reflection-based
   dispatch.
