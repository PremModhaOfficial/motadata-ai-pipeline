<!-- Generated: 2026-03-10T05:24:00Z | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a -->

# Product Owner Review: Platform Foundation Architecture

**Reviewer:** Simulated Product Owner
**Verdict:** CONDITIONAL APPROVAL -- 2 gaps require resolution before development

---

## 1. Requirements Coverage Matrix

### Capability-to-Service-to-Endpoint Mapping

| Capability | Service(s) | Endpoints | Coverage |
|---|---|---|---|
| **C1: Authentication** | identity-service | POST /auth/login, POST /auth/logout, POST /auth/password-reset/request, POST /auth/password-reset/confirm, POST /auth/sessions/{userId}/invalidate | FULL |
| **C2: User Management** | identity-service | POST /users, GET /users, GET /users/{id}, PUT /users/{id}, POST /users/{id}/deactivate, GET/PUT /users/{id}/roles, GET/PUT /users/{id}/groups | FULL |
| **C3: Role & Permission Mgmt** | access-control-service | POST /roles, GET /roles, GET /roles/{id}, PUT /roles/{id}, POST /roles/{id}/deactivate, GET/PUT /roles/{id}/permissions, GET /entity-actions, GET /users/{id}/effective-permissions | FULL |
| **C4: Group Management** | identity-service | POST /groups, GET /groups, GET /groups/{id}, PUT /groups/{id}, DELETE /groups/{id}, GET/PUT /groups/{id}/roles, GET/PUT /groups/{id}/members | FULL |
| **C5: Org Structure** | org-structure-service | POST/GET /locations, GET/PUT/DELETE /locations/{id}, GET /locations/{id}/children, POST/GET /departments, GET/PUT/DELETE /departments/{id}, GET /departments/{id}/children, GET /departments/{id}/subtree, GET/PUT /users/{id}/org-assignment | FULL |
| **C6: Email Infrastructure** | notification-service | GET/PUT /smtp/config, POST /smtp/test, POST/GET /templates, GET/PUT/DELETE /templates/{id}, POST /templates/{id}/toggle, GET /deliveries | FULL |
| **C7: Account & Branding** | account-service | GET/PUT /account/settings, POST /account/logo, GET /account/branding, GET/PUT /portal/config | FULL |
| **C8: Support Portal** | account-service (config) + identity-service (auth) | GET/PUT /portal/config, GET/PUT /portal/announcements, GET /account/branding (public) | PARTIAL -- see Gap #1 |

### User Story Coverage Detail

| Feature | Stories | Covered by API | Status |
|---|---|---|---|
| FE-FND-01.1: Sign-In & Session | US-01.1.01 to US-01.1.07 | login, logout, session invalidate, 401 on deactivated, JWT expiry | FULL |
| FE-FND-01.2: Password Reset | US-01.2.01 to US-01.2.04 | password-reset/request, password-reset/confirm, async event to notification-service | FULL |
| FE-FND-02.1: User CRUD | US-02.1.01 to US-02.1.06 | createUser (409 on dup email), getUser, updateUser, deactivateUser | FULL |
| FE-FND-02.2: User Role/Group Assign | US-02.2.01 to US-02.2.04 | GET/PUT /users/{id}/roles, GET/PUT /users/{id}/groups | FULL |
| FE-FND-02.3: User Directory | US-02.3.01 to US-02.3.03 | GET /users with search, status, role_id, group_id, location_id, department_id filters, cursor pagination | FULL |
| FE-FND-03.0: Seed Roles | US-03.0.01 to US-03.0.02 | Seed on initialization (bootstrap logic), is_seed flag on Role schema | FULL |
| FE-FND-03.1: Role CRUD | US-03.1.01 to US-03.1.05 | createRole, getRole, updateRole, deactivateRole, listRoles (with status filter). Seed deletion prevented by is_seed check | FULL |
| FE-FND-03.2: Permission Def & Assign | US-03.2.01 to US-03.2.04 | GET/PUT /roles/{id}/permissions (set replaces all), GET /entity-actions catalog | FULL |
| FE-FND-03.3: Permission Resolution | US-03.3.01 to US-03.3.04 | GET /users/{id}/effective-permissions, CheckPermission gRPC, deactivated user denial | FULL |
| FE-FND-04.1: Group CRUD | US-04.1.01 to US-04.1.05 | createGroup, getGroup, updateGroup, deleteGroup, listGroups (member_count included) | FULL |
| FE-FND-04.2: Group Roles & Members | US-04.2.01 to US-04.2.05 | GET/PUT /groups/{id}/roles, GET/PUT /groups/{id}/members | FULL |
| FE-FND-05.1: Location Hierarchy | US-05.1.01 to US-05.1.05 | createLocation (parent_id), updateLocation, deleteLocation (409 if users assigned), listLocations (tree/flat format), getLocationChildren | FULL |
| FE-FND-05.2: Department Hierarchy | US-05.2.01 to US-05.2.05 | createDepartment, updateDepartment, deleteDepartment (409 if users assigned), listDepartments (tree/flat), getDepartmentChildren | FULL |
| FE-FND-05.3: User Org Assignment | US-05.3.01 to US-05.3.03 | GET/PUT /users/{id}/org-assignment | FULL |
| FE-FND-06.1: SMTP Config | US-06.1.01 to US-06.1.04 | PUT /smtp/config (upsert), GET /smtp/config (password_set boolean, never raw password), POST /smtp/test | FULL |
| FE-FND-06.2: Template Mgmt | US-06.2.01 to US-06.2.06 | createTemplate (with category, event_type), updateTemplate, deleteTemplate, toggleTemplate, listTemplates (category + is_enabled filters) | FULL |
| FE-FND-06.3: Email Render & Delivery | US-06.3.01 to US-06.3.05 | SendNotification gRPC, event-driven via NATS (password reset, welcome), delivery records, notification.suppressed event | FULL |
| FE-FND-07.1: Account Identity | US-07.1.01 to US-07.1.04 | updateAccountSettings (name, color), uploadLogo, getAccountSettings | FULL |
| FE-FND-07.2: Account Locale | US-07.2.01 to US-07.2.04 | updateAccountSettings (timezone, date_format), getBranding (includes timezone/date_format) | PARTIAL -- see Gap #2 |
| FE-FND-08.1: Portal Shell | US-08.1.01 to US-08.1.05 | auth/login (same auth), getBranding (public), getPortalConfig, getAnnouncements (public), updatePortalConfig, updateAnnouncements | FULL (config layer) |
| FE-FND-08.2: Requester Incidents | US-08.2.01 to US-08.2.05 | N/A -- lateral dependency on Incident module | EXPECTED GAP |
| FE-FND-08.3: Requester Assets | US-08.3.01 to US-08.3.03 | N/A -- lateral dependency on Asset module | EXPECTED GAP |

---

## 2. Invariant Compliance Check

| Invariant | Status | Evidence |
|---|---|---|
| **INV-1: Single email per identity** | PASS | users table: UNIQUE(tenant_id, email); createUser returns 409 on conflict; email included in all statuses (deactivated users retain email) |
| **INV-2: Soft-delete only** | PASS | POST /users/{id}/deactivate (no DELETE endpoint on users); user_status enum: active/deactivated; schema has no hard-delete path |
| **INV-3: Additive permissions, no deny** | PASS | Permission resolution unions direct + group roles; EffectivePermission schema shows sources; scope evaluator picks broadest scope; no deny concept in schema |
| **INV-4: Flat roles and groups** | PASS | Roles table has no parent_id or hierarchy; groups table is flat (no parent_id); no hierarchy endpoints |
| **INV-5: Single primary location/dept** | PASS | OrgAssignment schema: single location_id + single department_id per user; PUT replaces (not appends) |
| **INV-6: Fixed scope levels** | PASS | permission_scope enum: me, my_group, my_department, all -- hardcoded in DB and API; no dynamic scope creation |
| **INV-7: Merge-field templates** | PASS | Template body uses {{merge.field}} syntax; no conditionals or loops in schema; simple string replacement |
| **INV-8: Seed role protection** | PASS | Role schema has is_seed boolean; deactivateRole endpoint exists but no deleteRole endpoint for individual roles; seed roles cannot be deleted |
| **INV-9: Foundation owns email** | PASS | notification-service owns all email rendering and delivery; downstream modules publish events; no direct SMTP access from other services |
| **INV-10: Portal governed by ABAC** | PASS | Portal login uses same auth flow; portal endpoints check JWT; access-control-service resolves permissions uniformly; no portal-specific permission overrides |
| **INV-11: Portal is presentation layer** | PASS | account-service owns only portal config (announcements, branding); incident and asset data comes from those modules' APIs; portal has no data tables for incidents/assets |

**Result: 11/11 invariants PASS**

---

## 3. Lifecycle Flow Support Check

### DLF-FND-01: User Lifecycle

| Phase | Architecture Support | Status |
|---|---|---|
| Creation | POST /users with role_ids, group_ids, location_id, department_id | PASS |
| Activation | User created with status=active; user.created event triggers welcome email | PASS |
| Active Use | Login (JWT), session management, permission resolution on every access | PASS |
| Deactivation | POST /users/{id}/deactivate; user.deactivated event invalidates permission cache; login rejected for deactivated users | PASS |
| Record Preservation | Soft-delete only; user record retained with all associations | PASS |

**Result: PASS -- All phases covered**

### DLF-FND-02: Permission Resolution

| Phase | Architecture Support | Status |
|---|---|---|
| Request | Any service calls CheckPermission gRPC or REST effective-permissions | PASS |
| Identity Resolution | JWT carries user_id + tenant_id; middleware extracts into context | PASS |
| Role Collection | access-control-service calls identity-service for GetUserRoles + GetUserGroups + GetGroupRoles | PASS |
| Permission Union | Union of all role permissions; broadest scope wins per entity-action pair | PASS |
| Scope Evaluation | Four scope strategies: me, my_group (calls identity for group members), my_department (calls org-structure for subtree), all | PASS |
| Deactivated Denial | User status check fails early; no further evaluation | PASS |
| Caching | Redis cache with event-driven invalidation (user.deactivated, group.role.assigned/removed, permission.changed) | PASS |

**Result: PASS -- Complete flow with caching optimization**

### DLF-FND-03: Email Delivery

| Phase | Architecture Support | Status |
|---|---|---|
| Event Trigger | NATS events: user.password.reset.requested, user.created; future: incident.sla.breached | PASS |
| Template Resolution | notification-service resolves template by event_type | PASS |
| Data Binding | Runtime data from event payload bound to {{merge.field}} placeholders | PASS |
| Rendering | Template + branding (from account-service gRPC) merged | PASS |
| SMTP Delivery | Circuit breaker + retry with exponential backoff; worker pool for concurrency | PASS |
| Suppression | Template is_enabled check; notification.suppressed event published | PASS |
| Tracking | delivery_records table; notification.sent/failed/suppressed events | PASS |

**Result: PASS -- Full pipeline with resilience patterns**

### DLF-FND-04: Requester Portal Journey

| Phase | Architecture Support | Status |
|---|---|---|
| Portal Login | Same auth (POST /auth/login); End-User role permissions govern access | PASS |
| Dashboard | Portal config (GET /portal/config); branding (GET /account/branding, public); announcements (GET /portal/announcements, public) | PASS |
| Submit Incident | Lateral dependency on Incident module -- expected gap | EXPECTED |
| View Incidents | Lateral dependency on Incident module -- expected gap | EXPECTED |
| View Assets | Lateral dependency on Asset module -- expected gap | EXPECTED |
| Conversation Reply | Lateral dependency on Incident module -- expected gap | EXPECTED |
| Logout | POST /auth/logout | PASS |

**Result: PASS -- Foundation-owned phases covered; lateral dependencies explicitly expected**

---

## 4. Gaps Identified

### GAP-1 (MEDIUM): No User Avatar Upload Endpoint

**Requirement:** C2 specifies "Maintain user profile information (name, email, phone, avatar)". The User schema includes `avatar_url` field, but there is no avatar upload endpoint.

**Impact:** Users will have an avatar_url field that is always null because there is no mechanism to set it. The PRD lists avatar as a profile field.

**Recommendation:** Add `POST /users/{userId}/avatar` endpoint to identity-service (multipart/form-data, similar to POST /account/logo on account-service). Alternatively, this is a deferrable "HOW" decision per the PRD's open decisions -- resolve during User Management epic elaboration.

**Severity:** MEDIUM -- does not block downstream modules; cosmetic/UX feature.

### GAP-2 (LOW): Locale Detection Not Explicitly Modeled

**Requirement:** US-FND-07.2.04 specifies "Detect admin's locale and pre-fill timezone and date format as defaults."

**Impact:** The architecture provides GET/PUT /account/settings with timezone and date_format fields, but there is no mechanism for auto-detecting the admin's browser locale and suggesting defaults. This is purely a frontend/UX concern.

**Recommendation:** This is a client-side concern that does not require an API endpoint. The frontend can detect the browser's `Intl.DateTimeFormat().resolvedOptions()` and pre-fill the settings form. No architecture change needed -- document as a frontend implementation note.

**Severity:** LOW -- no architecture change required; frontend handles this.

### Expected Gaps (Not Blockers)

These are explicitly acknowledged in the PRD as lateral dependencies:

- **Portal incident views** (FE-FND-08.2): Requires Incident module to expose requester-scoped APIs. Portal consumes, does not own.
- **Portal asset views** (FE-FND-08.3): Requires Asset module to expose requester-scoped APIs. Portal consumes, does not own.
- **Future notification triggers**: SLA breach, status change, discovery alerts will be added when Incident/Asset modules are built.

---

## 5. Multi-Tenancy UX Assessment

| Concern | Assessment | Status |
|---|---|---|
| Per-tenant branding | account_settings table with logo, color, name per tenant_id | PASS |
| Per-tenant roles/permissions | All role and permission tables scoped by tenant_id with RLS | PASS |
| Per-tenant SMTP | smtp_configurations table with tenant_id; independent SMTP per tenant | PASS |
| Per-tenant templates | email_templates scoped by tenant_id; tenants can customize independently | PASS |
| Per-tenant portal config | portal_configurations scoped by tenant_id; independent announcements | PASS |
| Per-tenant org structure | locations and departments scoped by tenant_id | PASS |
| Cross-tenant isolation | RLS on every table; NATS subjects include tenant segment; JWT carries tenant_id | PASS |

**Result: Architecture fully supports multi-tenancy UX even though the prototype is single-tenant. No rework needed when adding tenants.**

---

## 6. User Experience Assessment

### Latency Concerns

| Flow | Hops | Concern | Mitigation |
|---|---|---|---|
| Permission check | access-control -> identity (gRPC) -> org-structure (gRPC) | 3-service chain on every access check | Redis cache (sub-ms reads); cache populated on login; event-driven invalidation |
| Login | identity -> access-control (optional prefetch) | 1-2 hops | JWT-based; session validation via cache |
| Email delivery | NATS event -> notification -> account (gRPC) -> SMTP | Async, no user-facing latency | Correct -- async by design |
| User directory search | identity-service only | Single service, GIN index on tsvector | Good -- sub-100ms expected |

**Assessment:** The hot path (permission resolution) is properly cached. No user-facing latency concerns identified. The 3-hop permission chain would be a problem without caching, but the Redis cache-aside pattern with event-driven invalidation addresses this well.

### Data Model Alignment

The data model aligns with how ITSM users think about their domain:

- **Users** have roles, belong to groups, sit in a location and department -- mirrors real org structures
- **Permissions** as entity-action-scope triplets map naturally to "Can this user view incidents in their department?"
- **Groups** as flat assignment targets match how support teams are organized
- **Templates** categorized by module (account/incident/asset) match how admins think about notifications
- **Portal** as a presentation shell matches the end-user mental model of a "support website"

---

## 7. Integration Readiness for Downstream Modules

### What Incident Module Needs from Foundation

| Need | Provided By | Status |
|---|---|---|
| Authenticated users | identity-service (JWT, session) | READY |
| Permission resolution (assignment, visibility) | access-control-service (CheckPermission gRPC) | READY |
| Groups as assignment targets | identity-service (GET /groups, GetUsersByGroup gRPC) | READY |
| Location/dept for scoping | org-structure-service (GetDepartmentSubtree, GetUserOrgContext gRPC) | READY |
| Notification sending | notification-service (SendNotification gRPC, NATS events) | READY |
| User lookup (for assignment) | identity-service (GetUser gRPC, GET /users with filters) | READY |

### What Asset Module Needs from Foundation

| Need | Provided By | Status |
|---|---|---|
| Authenticated users | identity-service | READY |
| User identity for ownership | identity-service (GetUser gRPC) | READY |
| Location/dept for asset scoping | org-structure-service gRPC | READY |
| Notification sending | notification-service (SendNotification gRPC) | READY |

**Result: Foundation is fully ready to support both downstream modules.**

---

## 8. MVP Scope Recommendation

### Minimum Shippable Scope (Phase 1 -- "Foundation Core")

Ship these capabilities first to unblock downstream module development:

1. **C3: Role & Permission Management** -- Seed roles + ABAC model (everything else depends on this)
2. **C5: Organizational Structure** -- Location and department hierarchies (needed for ABAC scope)
3. **C2: User Management** -- User CRUD + role/group assignment
4. **C4: Group Management** -- Groups as assignment targets
5. **C1: Authentication** -- Login, session, password reset

**Why this order:** Matches the PRD's recommended build order (Phase A + B + C). Seed roles must exist before users can be created. Org structure must exist before ABAC scope evaluation works.

### Phase 2 -- "Communication & Branding"

6. **C6: Email Infrastructure** -- SMTP config + templates + delivery pipeline
7. **C7: Account & Branding** -- Account settings + branding exposure

### Phase 3 -- "Self-Service Portal"

8. **C8: Support Portal** -- Portal shell + branding + announcements (without incident/asset views until those modules exist)

### MVP Success Criteria

- All 3 seed roles bootstrapped with default permissions
- Admin can create users, assign roles/groups, set org context
- Users can log in, sessions work, password reset works
- Permission resolution returns correct effective permissions
- Email pipeline delivers at least one notification (welcome email or password reset)

---

## 9. Iterative Delivery Plan

```
Week 1-2: Seed roles, org structure, user management (Phase A+B)
  - Deliverable: Admin can create users with roles, groups, locations, departments
  - Validation: Permission resolution returns correct effective permissions

Week 3: Authentication + Email Infrastructure (Phase C)
  - Deliverable: Users can log in, sessions managed, password reset emails sent
  - Validation: End-to-end login + password reset flow works

Week 4: Account & Branding + Portal Shell (Phase D partial)
  - Deliverable: Branded platform, portal with announcements
  - Validation: Portal shows branding, announcements visible

Week 5+: Incident/Asset module development begins using Foundation APIs
  - Portal incident/asset views added as those modules deliver requester-scoped endpoints
```

---

## 10. Decision Log Entries

Decisions appended to `docs/architecture/decisions/decision-log.jsonl`.

---

## 11. Overall Assessment

### Strengths

1. **Complete capability coverage**: 7 of 8 capabilities fully covered; C8 partially covered with expected lateral gaps
2. **All 11 invariants satisfied**: No invariant violations detected in the architecture
3. **All 4 lifecycle flows supported**: Every phase has corresponding APIs, events, and data
4. **Clean service boundaries**: 5 services map well to the 8 bounded contexts with sensible co-location
5. **Downstream module readiness**: Foundation provides everything Incident and Asset modules need
6. **Multi-tenancy baked in**: Even though prototype is single-tenant, the architecture is multi-tenant-ready with no rework needed
7. **Resilient email pipeline**: Async, circuit-breaker-protected, with suppression and delivery tracking

### Concerns

1. **GAP-1 (MEDIUM)**: Avatar upload endpoint missing -- deferrable but should be tracked
2. **GAP-2 (LOW)**: Locale detection is a frontend concern, not an architecture gap
3. **PUT-replaces-all pattern for roles/groups/members**: While idempotent, this could lead to accidental removal of assignments if the client does not first GET the current state. Consider documenting this clearly for frontend developers.

### Verdict

**CONDITIONAL APPROVAL** -- The architecture delivers what customers need for the Platform Foundation. The two identified gaps are both deferrable (one is MEDIUM, one is LOW). No blockers to proceeding with detailed design and implementation.

**Conditions:**
1. Track GAP-1 (avatar upload) as a backlog item to resolve during EP-FND-02 elaboration
2. Document the PUT-replaces-all pattern prominently in API developer documentation to prevent accidental data loss
