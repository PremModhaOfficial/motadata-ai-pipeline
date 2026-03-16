# Story Title & Metadata

**Story ID:** US-FND-03.0.02
**Epic:** Role & Permission Management (EP-FND-03)
**Feature:** Seed Roles & Default Permissions (FE-FND-03.0)

**Story Type:** System-Automation
**Primary Actor:** System
**Secondary Actors (if any):** None — this runs during platform initialization before any user interaction

---

# User Story

As the **System**,
I want **to assign a comprehensive, persona-appropriate default permission set to each seed role during platform initialization**,
So that **the platform enforces meaningful access control from first launch — Admin has full access, Agent has operational access within their scope, and End-User has requester-only access — without requiring any prior admin configuration**.

**Success Definition:**
When platform initialization completes, the Admin seed role has full access (all entity-action pairs at "All" scope), the Agent seed role has operational access (incidents and assets within group scope, read-only platform context), and the End-User seed role has requester access (own incidents and assigned assets only). On subsequent restarts, admin-modified permission assignments are preserved.

---

# Preconditions

- Seed roles (Admin, Agent, End-User) have been created by the role seeding story
- Entity-action catalog has been populated with all platform entity-action pairs
- Platform initialization lifecycle is executing before any user authentication is available

---

# Out of Scope / Not Covered

- Creating the seed roles or entity-action catalog — handled by the sibling role seeding story; this story assigns permissions to already-existing roles using the already-populated catalog
- Admin-driven permission changes after initialization — handled by the Permission Definition & Assignment feature
- Runtime permission resolution — handled by the Permission Resolution feature
- Permission assignment to custom roles — there are no custom roles at initialization; custom role permission assignment is admin-driven via the Permission Definition & Assignment feature

---

# Functional Description

## Main Flow (Happy Path)

1. Platform initialization reaches the permission assignment step (seed roles and entity-action catalog already exist)
2. System assigns all entity-action pairs from the catalog to the **Admin** seed role, each at **"All"** scope (see Admin Default Permission Matrix)
3. System assigns operational entity-action pairs to the **Agent** seed role at persona-appropriate scope levels (see Agent Default Permission Matrix)
4. System assigns requester-scoped entity-action pairs to the **End-User** seed role (see End-User Default Permission Matrix)
5. System records an operational log entry summarizing the permission assignment (number of permissions per role)
6. Seed permission assignment completes — platform initialization can proceed

**End State:**
- Admin role has 59 permissions covering all entity-action pairs at "All" scope — full platform access
- Agent role has 19 permissions covering operational entities at group/department scope plus read-only platform context
- End-User role has 4 permissions covering requester-only access to own incidents and assigned assets
- All permissions are immediately effective when users are assigned these roles
- Platform access control is functional from first launch

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Subsequent Restart (Permissions Already Assigned)

**Trigger Condition:**
- Platform starts and detects that seed role permissions are already assigned

**Flow:**
1. Platform initialization reaches the permission assignment step
2. System checks each seed role for existing permission assignments
3. For each role, system skips permissions that already exist on the role — does not overwrite or reset
4. System records an operational log entry noting that permissions were already present

**End State:**
- All existing permission assignments are preserved unchanged — including any admin modifications (added, removed, or scope-changed permissions)
- If admin removed a default permission from a seed role, it stays removed — the seed process does not re-add it
- Platform operates with admin-curated permissions

### Alternate Flow B — Catalog Expanded Since Last Initialization

**Trigger Condition:**
- Platform update added new entity-action pairs to the catalog since last initialization. Seed roles do not yet have permissions for the new entries.

**Flow:**
1. Platform initialization reaches the permission assignment step
2. System detects that seed roles exist and have existing permissions
3. System evaluates the current catalog against each role's assigned permissions
4. For the **Admin** role: system assigns any new entity-action pairs at "All" scope (Admin always gets full access)
5. For **Agent** and **End-User** roles: system does NOT automatically assign new entity-action pairs — new permissions require explicit admin assignment
6. System records an operational log entry noting new permissions added to Admin and that Agent/End-User require manual review

**End State:**
- Admin role automatically receives permissions for new catalog entries — maintains full access guarantee
- Agent and End-User roles are unchanged — Admin must explicitly decide which new permissions to grant
- This prevents unintended scope expansion for operational and requester roles when new entities are added

---

## Failure & Recovery Flows

### Failure Scenario — Permission Assignment Fails

**Trigger Condition:**
- System encounters an error while assigning permissions to a seed role (e.g., data store error during the assignment step)

**System Behavior (Functional):**
- Permission assignment halts — partial assignments may exist (some permissions assigned, others not)
- Platform does not become fully operational — initialization does not proceed past the failed step
- Error details are recorded in the operational log

**User Experience (User-Facing):**
- No user is affected directly — assignment occurs before any user can access the platform
- Operations team sees the startup failure in platform logs
- Platform is not accessible until the assignment process succeeds

**Recovery / Retry Behavior:**
- Recovery is a platform restart — the assignment process runs again
- Idempotent design ensures restart is safe: already-assigned permissions are detected and skipped, unassigned permissions are added
- No manual intervention required beyond resolving the underlying issue and restarting

---

## Field Definitions

No user input fields — this story defines system-generated permission assignments. The permission assignment structure is:

### Permission Assignment Structure

Each permission assignment is a triplet:

| Component | Source | Description |
|---|---|---|
| Entity-Action Pair | From the entity-action catalog (seeded by the sibling story) | What entity and what action (e.g., "Incident — View") |
| Scope Level | Determined by the role's persona-appropriate default | At what organizational level the permission applies (Assigned to Me, My Group, My Department, All) |
| Target Role | One of the three seed roles | Which role receives this permission |

**Scope level semantics (from epic design decisions):**

| Scope Level | Meaning |
|---|---|
| Assigned to Me | Access only to records where the requesting user is the assigned individual |
| Assigned to My Group | Access to records where the assigned user or group overlaps with any group the requesting user belongs to |
| Assigned to My Department | Access to records within the requesting user's department subtree (includes child departments) |
| All | Access to all records of this entity type — no organizational filtering |

**Note on "Create" action scope:** "Create" is a binary capability — the actor can or cannot create an entity. Scope levels primarily filter query-based actions (View) and record-level access (Edit, Delete, Assign). For "Create", "All" scope means "allowed to create" — the created entity's ownership is determined by the creation flow, not the permission scope.

### Admin Default Permission Matrix

Admin receives **all 59 entity-action pairs at "All" scope** — full, unrestricted platform access.

**Foundation — Identity & Access**

| Entity | Actions (all at "All" scope) |
|---|---|
| User | View, Create, Edit, Deactivate |
| Role | View, Create, Edit, Deactivate |
| Group | View, Create, Edit, Delete |

**Foundation — Organization**

| Entity | Actions (all at "All" scope) |
|---|---|
| Location | View, Create, Edit, Delete |
| Department | View, Create, Edit, Delete |

**Foundation — Platform Configuration**

| Entity | Actions (all at "All" scope) |
|---|---|
| Account Settings | View, Edit |
| SMTP Configuration | View, Edit |
| Email Template | View, Create, Edit, Delete |

**Foundation — Portal**

| Entity | Actions (all at "All" scope) |
|---|---|
| Portal Announcement | View, Create, Edit, Delete |

**Incident Management**

| Entity | Actions (all at "All" scope) |
|---|---|
| Incident | View, Create, Edit, Assign, Resolve, Close |
| Incident Category | View, Create, Edit, Delete |
| SLA Policy | View, Create, Edit, Delete |

**Asset Management**

| Entity | Actions (all at "All" scope) |
|---|---|
| Asset | View, Create, Edit, Delete, Assign |
| Discovery Agent | View, Create, Edit, Delete |
| Scan Policy | View, Create, Edit, Delete |

**Total: 59 permissions.**

### Agent Default Permission Matrix

Agent receives **19 permissions** covering operational responsibilities with appropriate scope levels.

**Incident Management (core operational)**

| Entity | Action | Scope | Rationale |
|---|---|---|---|
| Incident | View | My Group | See incidents assigned to their groups |
| Incident | Create | All | Any agent can create an incident on behalf of a requester |
| Incident | Edit | My Group | Update incidents within their groups |
| Incident | Assign | My Group | Reassign incidents within their groups |
| Incident | Resolve | My Group | Resolve incidents within their groups |
| Incident | Close | My Group | Close resolved incidents within their groups |
| Incident Category | View | All | Need to see all categories for incident categorization |
| SLA Policy | View | All | Need to see SLA policies for context and compliance |

**Asset Management (operational)**

| Entity | Action | Scope | Rationale |
|---|---|---|---|
| Asset | View | My Group | See assets within their group scope |
| Asset | Edit | My Group | Update asset details within scope |
| Asset | Assign | My Group | Assign assets within scope |
| Discovery Agent | View | All | Read-only visibility into discovery infrastructure |
| Scan Policy | View | All | Read-only visibility into scan configurations |

**Foundation (operational context — read-only)**

| Entity | Action | Scope | Rationale |
|---|---|---|---|
| User | View | All | Need to see users for incident assignment and context |
| Group | View | All | Need to see groups for assignment context |
| Location | View | All | Organizational context for incidents and assets |
| Department | View | All | Organizational context for incidents and assets |
| Role | View | All | See available roles for context (read-only) |
| Account Settings | View | All | Read-only awareness of platform settings |

**Not granted to Agent:** SMTP Configuration (any), Email Template (any), Portal Announcement (any), and all Create/Edit/Delete/Deactivate actions on User, Role, Group, Location, Department, Account Settings. Agents are operational staff, not platform administrators.

**Total: 19 permissions.**

### End-User Default Permission Matrix

End-User receives **4 permissions** — strictly limited to requester operations via the support portal.

| Entity | Action | Scope | Rationale |
|---|---|---|---|
| Incident | View | Assigned to Me | See only own submitted incidents — enforces portal visibility rule (INV-10) |
| Incident | Create | All | Can submit new incidents through the portal |
| Asset | View | Assigned to Me | See only assets assigned to them — enforces portal asset visibility |
| Portal Announcement | View | All | Can see admin-published portal announcements |

**Not granted to End-User:** All other entities and actions. End-Users interact with the platform exclusively through the support portal, which exposes only requester-scoped views governed by these permissions.

**Total: 4 permissions.**

---

## Validation Rules

No validation rules — this story has no user input. All permission assignments are system-defined and internally consistent (every entity-action pair references a valid catalog entry, every scope level is one of the four platform-defined constants).

---

## Limits & Thresholds

| Item | Limit | Scope | System Behavior When Exceeded |
|---|---|---|---|
| Admin default permissions | 59 (all catalog entries) | Per Admin seed role | Not applicable — Admin always receives all catalog entries |
| Agent default permissions | 19 | Per Agent seed role | Not applicable — fixed by the default permission matrix |
| End-User default permissions | 4 | Per End-User seed role | Not applicable — fixed by the default permission matrix |

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| Seed roles exist with no permissions | Seed roles have default permissions assigned | First platform initialization — permission assignment completes | Users assigned these roles experience appropriate access control from first login |
| Seed roles have permissions (restart) | Permissions unchanged | Platform restart — check-and-skip detects existing assignments | No visible change — admin modifications preserved |
| Admin role missing new catalog entries (update) | Admin role gains permissions for new entries at "All" scope | Platform restart after catalog expansion | Admin sees and can manage new entities immediately |

---

## Notifications

No notifications in this story. Permission assignment is an internal platform initialization process that occurs before any user can access the system.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Default permissions assigned to Admin | First initialization — Admin role receives all permissions | Actor (System), target role (Admin), number of permissions assigned, scope (All for all), timestamp | No PII — role names and permission definitions are platform constants |
| Default permissions assigned to Agent | First initialization — Agent role receives operational permissions | Actor (System), target role (Agent), number of permissions assigned, scope summary, timestamp | No PII |
| Default permissions assigned to End-User | First initialization — End-User role receives requester permissions | Actor (System), target role (End-User), number of permissions assigned, scope summary, timestamp | No PII |
| Seed permissions skipped (idempotent) | Platform restart — existing permissions detected | Actor (System), number of existing permissions per role detected, timestamp | No PII |
| New permissions added to Admin (catalog expansion) | Platform restart after catalog update — Admin receives new entries | Actor (System), target role (Admin), number of new permissions added, new entity-action pairs, timestamp | No PII |
| Permission assignment failed | Error during permission assignment step | Actor (System), error context (which role, which step), timestamp | No PII |

---

## Product Analytics Events

No user-facing analytics events — operational metrics defined by engineering. This is a system-automation story with no user interaction.

---

## Data Lifecycle

No PII or sensitive data created by this story. Permission assignments contain only platform-defined entity names, action names, scope levels, and role references. All data is non-sensitive platform configuration.

---

## Edge Cases & Handling

### Edge Case 1 — Admin Removed a Default Permission Before Restart

**Scenario:** Admin removed the "Incident — Close" permission from the Agent role. Platform restarts.

**System Behavior:** Check-and-skip evaluates existing permissions on the Agent role. It finds that "Incident — Close" is not present. However, check-and-skip is designed to not re-add permissions that don't exist — it only skips permissions that DO exist. This raises a design question: should the seed process re-add removed defaults?

**Resolution:** The seed process does NOT re-add removed permissions. The check-and-skip logic treats the current state as authoritative. If a permission was removed, the admin made a deliberate choice. The seed process respects admin agency. Only on FIRST initialization are the full defaults applied.

**User Experience:** Agent role continues without "Incident — Close" after restart, exactly as the admin configured it.

### Edge Case 2 — Admin Changed Scope Level on a Default Permission

**Scenario:** Admin changed the Agent's "Incident — View" permission from "My Group" scope to "My Department" scope. Platform restarts.

**System Behavior:** Check-and-skip detects that the Agent role already has "Incident — View" (regardless of scope). It skips this permission. The admin's scope modification is preserved.

**User Experience:** Agent's "Incident — View" remains at "My Department" scope after restart. Admin's customization is not overwritten.

### Edge Case 3 — All Permissions Removed from a Seed Role

**Scenario:** Admin removes all permissions from the End-User role (effectively making End-Users unable to access anything).

**System Behavior:** Check-and-skip finds no existing permissions on End-User role. On first initialization, this state cannot occur (defaults are assigned). On subsequent restarts, the check-and-skip process sees that no permissions need to be skipped and does not re-add the defaults (admin choice is respected).

**User Experience:** End-Users have no access. This is a deliberate admin decision — perhaps the organization is transitioning roles. Admin can re-add permissions manually via the Permission Definition & Assignment feature.

### Edge Case 4 — Permission Assignment Partially Completes Before Failure

**Scenario:** During first initialization, the system assigns permissions to Admin successfully, partially assigns to Agent (10 of 19), then fails.

**System Behavior:** Platform does not become operational. On restart, the seed process re-runs. It detects Admin's 59 permissions exist (skips all). It detects Agent's 10 permissions exist (skips those), assigns the remaining 9. It assigns all 4 End-User permissions. Process completes.

**User Experience:** After the successful restart, all seed roles have their complete default permission sets. The partial state was resolved by the idempotent restart.

---

## Accessibility Notes

No user-facing interaction — standard platform accessibility guidelines apply. Permission assignment runs during platform initialization before any user interface is available.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- On first platform initialization, the Admin seed role receives all 59 entity-action pairs at "All" scope
- On first platform initialization, the Agent seed role receives exactly 19 permissions at the scope levels defined in the Agent Default Permission Matrix
- On first platform initialization, the End-User seed role receives exactly 4 permissions at the scope levels defined in the End-User Default Permission Matrix
- Agent does not receive any permissions for SMTP Configuration, Email Template, or Portal Announcement entities
- Agent does not receive Create, Edit, Delete, or Deactivate permissions for User, Role, Group, Location, Department, or Account Settings entities
- End-User does not receive any permissions beyond Incident View (Assigned to Me), Incident Create (All), Asset View (Assigned to Me), and Portal Announcement View (All)
- On subsequent platform restarts, existing permission assignments are not overwritten, duplicated, or removed — admin modifications are preserved
- On platform restart after a catalog expansion, the Admin role automatically receives permissions for new entity-action pairs at "All" scope
- On platform restart after a catalog expansion, Agent and End-User roles do NOT automatically receive new permissions — Admin must assign explicitly
- If the permission assignment process fails, the platform does not become operational — the error is logged
- A platform restart after a failed assignment re-executes safely, assigning only missing permissions (idempotent)

## Non-Functional Acceptance Criteria

- Permission assignment completes within the platform startup sequence without perceptible delay
- Permission assignment is resilient to concurrent execution — multiple platform instances do not create duplicate assignments

---

## Test Scenarios

### TS-01: First Initialization — Admin Gets Full Access (Happy Path)

**Precondition:** Seed roles exist with no permissions. Entity-action catalog is populated with 59 entries.

1. Platform initialization reaches the permission assignment step

**Expected Result:** Admin role receives 59 permissions — one for each entity-action pair, all at "All" scope. Operational log confirms 59 permissions assigned to Admin.

### TS-02: First Initialization — Agent Gets Operational Access

**Precondition:** Seed roles exist with no permissions. Entity-action catalog is populated.

1. Platform initialization reaches the permission assignment step

**Expected Result:** Agent role receives exactly 19 permissions at the scopes defined in the Agent Default Permission Matrix. Agent has NO permissions for SMTP Configuration, Email Template, Portal Announcement. Agent has NO write permissions for User, Role, Group, Location, Department, Account Settings.

### TS-03: First Initialization — End-User Gets Requester Access

**Precondition:** Seed roles exist with no permissions. Entity-action catalog is populated.

1. Platform initialization reaches the permission assignment step

**Expected Result:** End-User role receives exactly 4 permissions: Incident View (Assigned to Me), Incident Create (All), Asset View (Assigned to Me), Portal Announcement View (All). No other permissions.

### TS-04: Subsequent Restart — Permissions Preserved (Idempotent)

**Precondition:** All three seed roles have their default permissions from a previous successful initialization. No admin modifications.

1. Platform restarts

**Expected Result:** No permissions added, removed, or modified. Each role retains its exact permission set. Operational log confirms permissions were already present.

### TS-05: Restart After Admin Modified Agent Permissions

**Precondition:** Admin changed Agent's "Incident — View" from "My Group" to "My Department" scope and removed "Incident — Close" entirely.

1. Platform restarts

**Expected Result:** Agent's "Incident — View" remains at "My Department" scope (admin's scope change preserved). "Incident — Close" remains absent (admin's removal preserved). All other Agent permissions unchanged.

### TS-06: Restart After Admin Removed All End-User Permissions

**Precondition:** Admin removed all 4 permissions from the End-User role.

1. Platform restarts

**Expected Result:** End-User role still has zero permissions after restart. Seed process does not re-add removed defaults. Admin's decision is respected.

### TS-07: Catalog Expansion — Admin Gets New Permissions Automatically

**Precondition:** All seed roles have existing permissions. A platform update added a new entity "Change Request" with actions View, Create, Edit, Approve (4 new catalog entries).

1. Updated platform starts

**Expected Result:** Admin role receives 4 new permissions for Change Request (all at "All" scope). Agent and End-User roles are unchanged — they do NOT receive Change Request permissions. Operational log notes new permissions added to Admin and that Agent/End-User require manual review.

### TS-08: Permission Assignment Fails — Platform Does Not Start

**Precondition:** Seed roles exist with no permissions. Data store encounters an error during assignment.

1. Platform initialization reaches the permission assignment step
2. Assignment fails after partially assigning Admin's permissions (30 of 59 assigned)

**Expected Result:** Platform does not become operational. Error logged with context about which step failed. No users can access the platform.

### TS-09: Recovery After Partial Failure — Idempotent Restart

**Precondition:** Previous initialization failed after assigning 30 permissions to Admin, 0 to Agent, 0 to End-User.

1. Infrastructure issue resolved
2. Platform restarts

**Expected Result:** Admin's 30 existing permissions are detected and skipped. Remaining 29 Admin permissions are assigned. Agent receives all 19 permissions. End-User receives all 4 permissions. All three roles have complete default permission sets. Platform starts successfully.

### TS-10: Verify Agent Cannot Access Platform Configuration

**Precondition:** Platform initialized successfully. Agent role has default permissions.

1. Check Agent's permission set for SMTP Configuration, Email Template, and Portal Announcement entities

**Expected Result:** Agent has zero permissions for these three entities. Agent cannot view, create, edit, or delete SMTP settings, email templates, or portal announcements.

### TS-11: Verify End-User Scope Restriction

**Precondition:** Platform initialized successfully. End-User role has default permissions.

1. Check End-User's Incident View permission scope
2. Check End-User's Asset View permission scope

**Expected Result:** Incident View scope is "Assigned to Me" — End-User can only see their own incidents. Asset View scope is "Assigned to Me" — End-User can only see assets assigned to them. No broader scope exists for any End-User permission.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-03.0.01 | Seed roles (Admin, Agent, End-User) must exist with the entity-action catalog populated | Yes — permissions cannot be assigned without roles and catalog entries |
| Platform initialization lifecycle | Permission assignment step must execute after role and catalog seeding, before user access | Yes — ordering within the seed process |

**Constraints:**

- Permission assignments are entity-action-scope triplets — every assignment references a valid catalog entry and one of the four fixed scope levels (INV-6)
- Additive-only model — default permissions add capabilities, never deny (INV-3)
- Admin role always receives all catalog entries at "All" scope — this is a platform guarantee, not just a default
- Agent and End-User defaults are curated — they do not automatically expand when the catalog grows
- Idempotent by design — safe to run on every platform start without overwriting admin modifications

---

# Story Quality Checklist

- [x] Focuses on WHAT the system does, not HOW
- [x] Clear end-user or business value
- [x] Actor can be user/system/agent/job and is stated clearly
- [x] Out of scope listed if needed (scope boundaries only — not decisions or platform invariants)
- [x] Main, alternate, and failure flows defined
- [x] Business rules are explicit and unambiguous (including permissions if applicable)
- [x] User-facing error messages are defined
- [x] Notifications (if included) contain full content + owner
- [x] Acceptance criteria are testable
- [x] Test scenarios validate intent and edge cases
- [x] Cross-references use descriptive language (story IDs only in Dependencies section)
- [x] Audit events defined for all user-facing actions and state changes (business-level, no technical details)
- [x] Product analytics events defined for key user actions and decision points (business signals, not tracking implementation)
- [x] Data lifecycle defined for PII/sensitive data elements (retention, deletion triggers, compliance basis) — or noted as not applicable
- [x] Accessibility notes address focus management, screen reader announcements, and keyboard interaction for this story's flows
- [x] No technical implementation details included

---

# Revision History

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. System-automation story: assigns comprehensive default permissions to each seed role during platform initialization. Three permission matrices: Admin (59 permissions, all entity-action pairs at "All" scope — full platform access), Agent (19 permissions, operational entities at "My Group" scope plus read-only platform context), End-User (4 permissions, requester-scoped incidents and assets at "Assigned to Me" plus portal announcements). Main flow: assign all three matrices during initialization. Alternate flows: idempotent restart (check-and-skip preserves admin modifications), catalog expansion (Admin auto-receives new permissions, Agent/End-User require explicit admin assignment). Failure flow: assignment failure prevents platform startup with idempotent recovery on restart. "Create" scope clarification (binary capability, "All" means allowed to create). 6 audit events (per-role assignment, skip, catalog expansion, failure). No PII. No user-facing analytics. 4 edge cases (removed permission preservation, scope change preservation, all permissions removed, partial failure recovery). 11 test scenarios. 16/16 quality checklist passed.
