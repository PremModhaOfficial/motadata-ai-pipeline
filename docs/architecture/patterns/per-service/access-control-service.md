<!-- Generated: 2026-03-16T10:35:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- RERUN — prev run recommended Strategy Pattern (wrong: scopes are INV-6 constants), CQRS (unjustified), Outbox (no critical subscribers). All three deferred. gRPC refs removed. NATS KV replaces Redis. -->

# Pattern Recommendations — access-control-service

[traces-to: access-control-service]

## Service Profile

- **Bounded Context:** BC-2 (Access Control)
- **Entities:** Role, Permission, EntityActionCatalog (hardcoded)
- **Scale:** 2 replicas; HOT PATH — called on every access-controlled operation
- **Communication:** NATS request-reply (server + client), NATS pub/sub (event consumer for cache invalidation)

---

## Pattern 1: Hexagonal Architecture (Ports & Adapters)

**YAGNI Gate Result:**
- Q1: YES — PostgreSQL, NATS KV, and NATS clients must be swappable for tests
- Q2: YES — testability needed from day 1; resolution logic must be unit-testable without network calls
- Q3: NO

**Verdict:** RECOMMENDED

**Package layout:**
```
internal/accesscontrol/
  domain/
    role.go               # Role aggregate root; seed role protection (INV-8)
    permission.go         # Permission entity (entity, action, scope triplet)
    catalog.go            # Hardcoded entity-action catalog (compile-time constants)
    resolution.go         # Permission resolution algorithm (pure function)
    errors.go
  port/
    role_repository.go
    identity_client.go    # Port for NATS request-reply to identity-service
    org_client.go         # Port for NATS request-reply to org-structure-service
    permission_cache.go   # PermissionCache port (backed by NATS KV)
    event_publisher.go    # Best-effort inline publish
  app/
    role_service.go       # Role CRUD; seed bootstrap (idempotent)
    permission_service.go # Permission assignment to roles
    resolution_service.go # Permission resolution + check (hot path)
  adapter/
    postgres/             # Role and Permission repositories
    nats/                 # NATSKVCache, NATSRequestClient, NATSEventPublisher
  cmd/
    main.go               # DI wiring; subscribe to cache invalidation events
```

---

## Pattern 2: NATS KV Cache (Permission Resolution)

**YAGNI Gate Result:**
- Q1: YES — permission resolution is called on every access-controlled API operation; caching is essential for latency
- Q2: YES — without caching, every check requires 3+ NATS round-trips to identity-service and org-service
- Q3: NO — an in-process `sync.Map` cannot survive pod restart; NATS KV provides persistence without adding Redis

**Verdict:** RECOMMENDED (using NATS JetStream KV, not Redis — avoids extra dependency)

```go
// port/permission_cache.go
type PermissionCache interface {
    Get(ctx context.Context, userID uuid.UUID) (PermissionSet, bool, error)
    Set(ctx context.Context, userID uuid.UUID, perms PermissionSet) error
    Invalidate(ctx context.Context, userID uuid.UUID) error
}
```

NATS KV bucket name: `permissions-{tenant_id}`. Key: `user:{user_id}`. TTL: 5 minutes (bucket-level MaxAge).

Cache invalidation triggers (via NATS events consumed by access-control-service):
- `identity.user.deactivated` → delete `user:{user_id}`
- `identity.user.role.assigned/removed` → delete `user:{user_id}`
- `identity.group.role.assigned/removed` → fan-out: query all group members, delete each user's cache entry

TTL serves as a safety net for any missed invalidation event.

---

## Pattern 3: Strategy Pattern for Scope Evaluation — DEFERRED

**YAGNI Gate Result:**
- Q1: Not applicable (internal resolution logic, not a published output)
- Q2: YES — scope evaluation is needed
- Q3: YES — INV-6 declares exactly 4 scope levels as **platform-defined constants** that are not extensible. A `switch` statement is the correct implementation. A Strategy interface adds an indirection layer for a problem that will never have new strategies.

**Verdict:** DEFERRED — use `switch scope` statement

```go
// domain/resolution.go — correct implementation
func broadestScope(a, b Scope) Scope {
    rank := map[Scope]int{
        ScopeMe:           1,
        ScopeMyGroup:      2,
        ScopeMyDepartment: 3,
        ScopeAll:          4,
    }
    if rank[a] >= rank[b] {
        return a
    }
    return b
}

// In resolution algorithm: no interface needed
// "my_department" evaluation: call org-service NATS request-reply directly
// "my_group" evaluation: check user.GroupIDs contains resource.AssignedGroupID
// "me" evaluation: check resource.AssignedUserID == user.ID
// "all": always permit
```

Simpler alternative to use now: direct `switch` on the `Scope` string constant. If new scope levels are needed in the future (they are explicitly not extensible per INV-6), refactor at that point.

---

## Pattern 4: Lightweight CQRS — DEFERRED

**YAGNI Gate Result:**
- Q1: Not applicable (architectural concern)
- Q2: NO — permissions table is < 10k rows per tenant at current scale. Write model and read model are the same PostgreSQL tables.
- Q3: YES — the hot read path is already served by the NATS KV cache (Pattern 2). There is no need for a separate read model.

**Verdict:** DEFERRED

Simpler alternative to use now: single PostgreSQL schema for both Role/Permission writes and reads. The cache layer (Pattern 2) handles read performance. Reconsider CQRS when: permission resolution latency exceeds 50ms p99 AND read:write ratio exceeds 1000:1.

---

## Pattern 5: Outbox Pattern — DEFERRED

**YAGNI Gate Result:**
- Q1 (subscriber exists?): NO — `access.role.created`, `access.permission.changed` are consumed only by audit (no service performs a business action on them)
- Q2: NO — losing these events is an audit gap, not a correctness failure
- Q3: YES — inline NATS publish is sufficient; audit consumers use durable consumers and will catch most events

**Verdict:** DEFERRED — use inline NATS publish

```go
// app/role_service.go — inline publish (best-effort)
func (s *RoleService) Create(ctx context.Context, r domain.Role) (domain.Role, error) {
    created, err := s.repo.Create(ctx, r)
    if err != nil {
        return domain.Role{}, fmt.Errorf("CreateRole: %w", err)
    }
    // Best-effort publish — audit only; tolerate NATS unavailability
    _ = s.publisher.Publish(ctx, subject, payload)
    return created, nil
}
```

Reconsider outbox for access-control-service when: another service subscribes to permission change events for business logic (not just audit).

---

## Pattern 6: Seed Role Bootstrap (Idempotent Initialization)

**YAGNI Gate Result:**
- Q1: YES — tenant.provisioned event triggers seed; must be idempotent for retry safety
- Q2: YES — every new tenant needs Admin, Agent, End-User roles
- Q3: NO — initializing on every start without idempotency check would duplicate roles

**Verdict:** RECOMMENDED

```go
// app/role_service.go
func (s *RoleService) SeedRoles(ctx context.Context) error {
    for _, def := range domain.SeedRoleDefinitions {
        if _, err := s.repo.FindByName(ctx, def.Name); err == nil {
            continue // Already seeded — idempotent
        }
        role := domain.NewSeedRole(def)
        if err := s.repo.Create(ctx, role); err != nil {
            return fmt.Errorf("seed role %s: %w", def.Name, err)
        }
    }
    return nil
}
```

Seed roles are marked `is_seed = true`. Delete is rejected if `is_seed == true` (INV-8). Deactivation is allowed.

---

## Permission Resolution Algorithm

The resolution algorithm is a pure function in `domain/resolution.go` — no network calls, fully testable:

```
Input: userID, directRoleIDs (from identity-svc), groupRoleIDs (from identity-svc),
       deptSubtreeIDs (from org-svc, only if "my_department" scope requested)

1. allRoleIDs = union(directRoleIDs, flatten(groupRoleIDs))
2. allPermissions = repo.GetPermissionsForRoles(allRoleIDs)  [single DB query with IN clause]
3. effectiveMap = map[entity+action]Scope{}
   for each perm:
       if key not in map: effectiveMap[entity+action] = perm.scope
       else: effectiveMap[entity+action] = broadestScope(existing, perm.scope)
4. return PermissionSet(effectiveMap)
```

Network calls to identity-service and org-service happen in `resolution_service.go` (app layer), not in the domain.

---

## Error Handling

```go
var (
    ErrRoleNotFound         = apperr.New(apperr.ErrNotFound, "role not found")
    ErrSeedRoleDeleteDenied = apperr.New(apperr.ErrForbidden, "seed roles cannot be deleted")
    ErrDuplicatePermission  = apperr.New(apperr.ErrConflict, "permission already assigned to role")
    ErrInvalidEntity        = apperr.New(apperr.ErrValidation, "entity not in catalog")
    ErrInvalidAction        = apperr.New(apperr.ErrValidation, "action not valid for entity")
    ErrInvalidScope         = apperr.New(apperr.ErrValidation, "scope must be one of: me, my_group, my_department, all")
)
```

---

## Anti-Patterns to Avoid

- Do NOT implement deny rules — permission model is additive only (INV-3)
- Do NOT implement role hierarchy — roles are flat (INV-4)
- Do NOT allow runtime entity-action registration — catalog is hardcoded (prototype constraint)
- Do NOT add a Strategy interface for scope evaluation — `switch` is correct for fixed enum (INV-6)
- Do NOT skip TTL on the permission cache — TTL is the safety net for missed invalidation events
- Do NOT use gRPC or HTTP for calls to identity/org services — use NATS request-reply only
