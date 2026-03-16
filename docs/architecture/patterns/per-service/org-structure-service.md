<!-- Generated: 2026-03-16T10:35:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- RERUN — prev run recommended Outbox (no critical subscribers for org events). Deferred. gRPC refs removed. NATS request-reply for identity validation. -->

# Pattern Recommendations — org-structure-service

[traces-to: org-structure-service]

## Service Profile

- **Bounded Context:** BC-3 (Org Structure)
- **Entities:** Location, Department, DepartmentClosure
- **Scale:** 1 replica; org changes are infrequent admin operations
- **Communication:** NATS request-reply (server + client to identity-service), NATS pub/sub (event publisher and consumer)

---

## Pattern 1: Hexagonal Architecture (Ports & Adapters)

**YAGNI Gate Result:**
- Q1: YES — PostgreSQL and NATS adapters must be swappable for tests
- Q2: YES — closure table logic must be unit-testable independent of DB
- Q3: NO

**Verdict:** RECOMMENDED

**Package layout:**
```
internal/orgstructure/
  domain/
    location.go           # Location aggregate; tree invariants; path calculation
    department.go         # Department aggregate; closure table maintenance
    closure.go            # DepartmentClosure value object
    errors.go
  port/
    location_repository.go
    department_repository.go
    identity_client.go    # Port for NATS request-reply to identity-service (user existence check)
    event_publisher.go    # Best-effort inline publish
  app/
    location_service.go   # Location CRUD; tree navigation
    department_service.go # Department CRUD; subtree resolution; guard clauses
    assignment_service.go # User org assignment (primary location + department)
  adapter/
    postgres/             # All repo implementations; closure table queries
    nats/                 # NATSRequestClient (identity-svc), NATSEventPublisher
  cmd/
    main.go
```

---

## Pattern 2: Closure Table (Department Hierarchy)

**YAGNI Gate Result:**
- Q1: YES — access-control-service queries `org.department.subtree` via NATS request-reply for ABAC "My Department" scope
- Q2: YES — subtree queries are on the permission resolution hot path
- Q3: NO — recursive CTE on every permission check is too slow; closure table gives O(1) subtree reads

**Verdict:** RECOMMENDED

The `department_closure` table stores all ancestor-descendant pairs. This enables O(1) subtree reads at the cost of O(depth) writes on tree mutations. Tree mutations are infrequent admin operations, so this trade-off is correct.

```sql
-- Get all dept IDs in subtree of dept X (used by access-control-service)
SELECT descendant_id
FROM department_closure
WHERE ancestor_id = $1;
```

Closure maintenance rules:
- **Create department:** INSERT self-reference (depth=0) + copy all ancestor rows of parent with depth+1
- **Move department:** DELETE old closure rows for the moved subtree, re-insert under new parent
- **Delete department:** DELETE all closure rows where ancestor_id = dept OR descendant_id = dept

All closure mutations MUST be wrapped in the same transaction as the entity operation. Tree integrity depends on atomic closure updates.

---

## Pattern 3: Materialized Path (Location and Department Display)

**YAGNI Gate Result:**
- Q1: YES — location and department trees are displayed as breadcrumb paths in the UI
- Q2: YES — needed from first UI interaction with the tree
- Q3: NO — computing the path on read requires walking to the root with N queries; materialized path is a one-time write cost

**Verdict:** RECOMMENDED

```go
type Department struct {
    ID       uuid.UUID
    Name     string
    ParentID *uuid.UUID
    Path     string  // e.g., "/Engineering/Backend/Platform"
    Depth    int     // 0 for root nodes
}
```

Path update on move: use the closure table to find all descendants of the moved node, then update their paths in bulk within the same transaction.

---

## Pattern 4: Guard Clause (Deletion Prevention)

**YAGNI Gate Result:**
- Q1: YES — users are assigned to departments and locations; deleting an assigned node creates dangling references
- Q2: YES — deletion validation is required from the first `DELETE` API endpoint
- Q3: NO — DB-level foreign key is cross-service (User lives in identity-service, not org-service). Guard clause with NATS request-reply is the correct approach.

**Verdict:** RECOMMENDED

```go
// app/department_service.go
func (s *DepartmentService) Delete(ctx context.Context, deptID uuid.UUID) error {
    // Guard 1: no users assigned to this department
    hasUsers, err := s.identityClient.HasUsersInDepartment(ctx, deptID)
    if err != nil {
        return fmt.Errorf("check department users: %w", err)
    }
    if hasUsers {
        return domain.ErrDepartmentHasAssignedUsers
    }
    // Guard 2: no child departments
    children, err := s.repo.GetDirectChildren(ctx, deptID)
    if err != nil {
        return fmt.Errorf("check department children: %w", err)
    }
    if len(children) > 0 {
        return domain.ErrDepartmentHasChildren
    }
    return s.repo.Delete(ctx, deptID) // Also deletes closure entries via ON DELETE CASCADE
}
```

Note: `HasUsersInDepartment` calls `identity-service` via NATS request-reply. If identity-service is unavailable, return an error — do NOT allow deletion when the check cannot be completed.

---

## Pattern 5: Outbox Pattern — DEFERRED

**YAGNI Gate Result:**
- Q1 (subscriber exists?): NO — `org.department.*`, `org.location.*`, `org.user.assignment.changed` are consumed only for audit. access-control-service uses NATS request-reply to query department subtrees directly, not events.
- Q2: NO — losing audit events is acceptable; no business-critical subscriber exists
- Q3: YES — inline NATS publish is sufficient

**Verdict:** DEFERRED — use inline NATS publish (best-effort)

Reconsider when: a downstream service performs a business action in response to org change events (not just audit).

---

## Tree Integrity Invariants (Domain Layer Enforced)

1. A department cannot be its own parent (circular reference detection before any write)
2. A department cannot move to a node in its own subtree (would create a cycle)
3. Root nodes have `ParentID = nil` and `Depth = 0`
4. Path format: `/Name1/Name2/...` — forward slash separated, starting from root

---

## Error Handling

```go
var (
    ErrDepartmentNotFound          = apperr.New(apperr.ErrNotFound, "department not found")
    ErrLocationNotFound            = apperr.New(apperr.ErrNotFound, "location not found")
    ErrDepartmentHasAssignedUsers  = apperr.New(apperr.ErrConflict, "cannot delete: users are assigned to this department")
    ErrDepartmentHasChildren       = apperr.New(apperr.ErrConflict, "cannot delete: department has child departments")
    ErrLocationHasAssignedUsers    = apperr.New(apperr.ErrConflict, "cannot delete: users are assigned to this location")
    ErrLocationHasChildren         = apperr.New(apperr.ErrConflict, "cannot delete: location has child locations")
    ErrCircularParentReference     = apperr.New(apperr.ErrValidation, "circular parent reference detected")
)
```

---

## NATS Integration

**Events published (inline, best-effort):**
- `tenant.{tid}.org.location.created` / `.updated` / `.deleted`
- `tenant.{tid}.org.department.created` / `.updated` / `.deleted`
- `tenant.{tid}.org.user.assignment.changed`

**Request-reply subjects served:**
- `tenant.{tid}.org.department.subtree` — returns all descendant department IDs for a given root dept
- `tenant.{tid}.org.user.context` — returns user's assigned location and department
- `tenant.{tid}.org.location.tree` — full location hierarchy
- `tenant.{tid}.org.department.tree` — full department hierarchy

**Request-reply called (via NATS):**
- `tenant.{tid}.identity.user.get` — validate user exists before org assignment

**Events consumed:**
- `tenant.{tid}.identity.user.deactivated` — freeze org assignment (mark as inactive)
- `tenant.{tid}.tenant.provisioned` — initialize default org structure if needed

---

## Anti-Patterns to Avoid

- Do NOT use recursive CTEs for subtree queries — closure table is O(1) vs O(depth) recursive CTE
- Do NOT mutate the closure table outside a transaction with the entity mutation
- Do NOT allow circular parent references — validate in domain before any DB write
- Do NOT cache subtree results in org-service — access-control-service caches the resolved permission set (which includes dept subtree data). Caching at org level creates a secondary cache invalidation problem.
- Do NOT use gRPC or HTTP for cross-service calls — NATS request-reply only
