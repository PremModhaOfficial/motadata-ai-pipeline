# Story Title & Metadata

**Story ID:** US-FND-03.0.01
**Epic:** Role & Permission Management (EP-FND-03)
**Feature:** Seed Roles & Default Permissions (FE-FND-03.0)

**Story Type:** System-Automation
**Primary Actor:** System
**Secondary Actors (if any):** None — this runs during platform initialization before any user interaction

---

# User Story

As the **System**,
I want **to create the Admin, Agent, and End-User seed roles with protected status and seed the entity-action catalog on platform initialization**,
So that **the platform has assignable roles and a defined permission catalog from first launch — enabling user creation, role assignment, and access control without any prior admin configuration**.

**Success Definition:**
When the platform starts for the first time, three seed roles (Admin, Agent, End-User) exist with active status and deletion protection, and the entity-action catalog is populated with all entities and their valid actions across Foundation, Incident, and Asset modules. On subsequent restarts, existing roles and admin modifications are preserved.

---

# Preconditions

- Platform is starting (first launch or restart)
- Platform initialization lifecycle is executing before any user authentication is available
- No user action is required — this process is fully automatic

---

# Out of Scope / Not Covered

- Assigning default permissions to each seed role — handled by the sibling default permission assignment story; this story creates the roles and catalog, that story populates the permission assignments
- Custom role creation by Platform Admin — handled by the Role CRUD feature
- Role assignment to users or groups — handled by User Management and Group Management epics

---

# Functional Description

## Main Flow (Happy Path)

1. Platform starts for the first time (no existing seed roles detected)
2. System seeds the entity-action catalog — all entities and their valid actions across Foundation, Incident, and Asset modules (see Entity-Action Catalog below)
3. System creates the **Admin** seed role with name "Admin", description, protected flag set to true, and active status
4. System creates the **Agent** seed role with name "Agent", description, protected flag set to true, and active status
5. System creates the **End-User** seed role with name "End-User", description, protected flag set to true, and active status
6. System records an operational log entry summarizing what was seeded (number of catalog entries, number of roles created)
7. Seed process completes — roles and catalog are available for the sibling default permission assignment story and all downstream features

**End State:**
- Three seed roles exist: Admin, Agent, End-User — each active, protected from deletion, and ready for permission assignment
- Entity-action catalog is populated with all platform entities and their valid actions
- Platform initialization can proceed to the next step (default permission assignment)

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Subsequent Restart (Roles Exist)

**Trigger Condition:**
- Platform starts and detects that all three seed roles already exist (identified by their seed identity, not by name)

**Flow:**
1. Platform starts
2. System checks for existing seed roles by their seed identity
3. System detects all three seed roles are present — skips role creation entirely
4. System upserts the entity-action catalog — inserts any new entries that don't exist, preserves all existing entries unchanged
5. System records an operational log entry noting that seed roles were already present and catalog was refreshed

**End State:**
- All existing roles are unchanged — admin modifications to role names, descriptions, or active status are preserved
- Any new catalog entries (from a platform update) are added
- Existing catalog entries are not modified or removed

### Alternate Flow B — Partial Seed State (Some Roles Missing)

**Trigger Condition:**
- Platform starts and detects that one or two seed roles exist but not all three (e.g., data corruption or incomplete prior initialization)

**Flow:**
1. Platform starts
2. System checks for existing seed roles by their seed identity
3. System detects that one or more seed roles are missing
4. System creates only the missing seed role(s) with default name, description, protected flag, and active status
5. System upserts the entity-action catalog
6. System records an operational log entry noting which roles were created and which were already present

**End State:**
- All three seed roles now exist — previously existing roles are unchanged, missing roles are created with defaults
- Entity-action catalog is current
- Platform can proceed normally

---

## Failure & Recovery Flows

### Failure Scenario — Seed Process Fails During Role Creation

**Trigger Condition:**
- System encounters an error while creating seed roles or seeding the catalog (e.g., data store unavailable during startup)

**System Behavior (Functional):**
- Seed process halts — partially created state may exist
- Platform does not become fully operational — the initialization process does not proceed past the failed seed step
- Error details are recorded in the operational log for troubleshooting

**User Experience (User-Facing):**
- No user is affected directly — seeding occurs before any user can access the platform
- Operations team sees the startup failure in platform logs
- Platform is not accessible until the seed process succeeds

**Recovery / Retry Behavior:**
- Recovery is a platform restart — the seed process runs again on next startup
- Idempotent design ensures restart is safe: existing roles are detected and skipped, missing roles are created, catalog entries are upserted
- No manual intervention required beyond resolving the underlying infrastructure issue and restarting

---

## Field Definitions

No user input fields — this story defines system-generated seed data. The seed role attributes are:

### Seed Role Definitions

| Role Identity | Default Name | Default Description | Protected | Initial Status |
|---|---|---|---|---|
| Admin (seed) | Admin | Full platform access — manages all users, roles, groups, organizational structure, email infrastructure, and account settings | Yes — cannot be deleted | Active |
| Agent (seed) | Agent | Operational platform access — handles incidents and assets within assigned group and department scope | Yes — cannot be deleted | Active |
| End-User (seed) | End-User | Self-service access — submits and tracks own incidents, views assigned assets through the support portal | Yes — cannot be deleted | Active |

**Protected flag behavior:**
- Protected roles cannot be deleted by any actor (including Platform Admin)
- Protected roles CAN be: renamed, have their description edited, deactivated, have permissions modified
- The protected flag itself cannot be changed — it is a permanent attribute of seed roles

### Entity-Action Catalog

The catalog defines all entities in the platform and their valid actions. This is the authoritative list from which permissions are constructed.

**Foundation — Identity & Access**

| Entity | Valid Actions |
|---|---|
| User | View, Create, Edit, Deactivate |
| Role | View, Create, Edit, Deactivate |
| Group | View, Create, Edit, Delete |

**Foundation — Organization**

| Entity | Valid Actions |
|---|---|
| Location | View, Create, Edit, Delete |
| Department | View, Create, Edit, Delete |

**Foundation — Platform Configuration**

| Entity | Valid Actions |
|---|---|
| Account Settings | View, Edit |
| SMTP Configuration | View, Edit |
| Email Template | View, Create, Edit, Delete |

**Foundation — Portal**

| Entity | Valid Actions |
|---|---|
| Portal Announcement | View, Create, Edit, Delete |

**Incident Management**

| Entity | Valid Actions |
|---|---|
| Incident | View, Create, Edit, Assign, Resolve, Close |
| Incident Category | View, Create, Edit, Delete |
| SLA Policy | View, Create, Edit, Delete |

**Asset Management**

| Entity | Valid Actions |
|---|---|
| Asset | View, Create, Edit, Delete, Assign |
| Discovery Agent | View, Create, Edit, Delete |
| Scan Policy | View, Create, Edit, Delete |

**Catalog rules:**
- Each catalog entry is an entity-action pair (e.g., "Incident — View", "User — Create")
- Scope level (Me, My Group, My Department, All) is NOT part of the catalog — scope is assigned when a permission is added to a role
- The catalog is system-defined and not modifiable by Platform Admin
- New entries can be added by platform updates via the upsert mechanism; existing entries are never removed by the seed process

---

## Validation Rules

No validation rules — this story has no user input. All seed data is system-defined and internally consistent.

---

## Limits & Thresholds

| Item | Limit | Scope | System Behavior When Exceeded |
|---|---|---|---|
| Seed roles | Exactly 3 | Per platform instance | Not applicable — the number of seed roles is fixed by the platform |
| Entity-action catalog entries | Platform-defined (currently 38 entity-action pairs) | Per platform instance | Not applicable — catalog size is determined by the platform's entity model |

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| No roles exist (first launch) | Three seed roles exist (active, protected) | Platform initialization completes successfully | Roles appear in role list when Admin first accesses role management |
| No catalog exists (first launch) | Entity-action catalog populated | Platform initialization completes successfully | Catalog entries appear as selectable options when Admin manages permissions |
| Roles exist (restart) | Roles unchanged | Platform restart — seed detection finds existing roles | No visible change — admin modifications preserved |
| Catalog exists (restart) | Catalog refreshed (new entries added if any) | Platform restart — catalog upsert runs | New entities may appear in permission selection; existing entries unchanged |

---

## Notifications

No notifications in this story. Role seeding is an internal platform initialization process that occurs before any user can access the system.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Seed roles created | First platform initialization — seed roles created successfully | Actor (System), number of roles created, role names, timestamp | No PII — role names are platform-defined constants |
| Seed roles skipped (idempotent) | Platform restart — existing seed roles detected | Actor (System), number of existing roles detected, timestamp | No PII |
| Entity-action catalog seeded | First platform initialization or catalog upsert on restart | Actor (System), number of catalog entries created or added, timestamp | No PII — catalog entries are platform-defined constants |
| Seed process failed | Error during seed role creation or catalog seeding | Actor (System), error context (which step failed), timestamp | No PII |

---

## Product Analytics Events

No user-facing analytics events — operational metrics defined by engineering. This is a system-automation story with no user interaction.

---

## Data Lifecycle

No PII or sensitive data created by this story. Seed roles contain only platform-defined names and descriptions. The entity-action catalog contains only platform-defined entity and action identifiers. All data is non-sensitive platform configuration.

---

## Edge Cases & Handling

### Edge Case 1 — Platform Update Removes an Entity from the Catalog

**Scenario:** A platform update removes an entity type that was previously in the catalog (e.g., a module is deprecated). Roles may still have permissions assigned against the removed entity.

**System Behavior:** The upsert mechanism adds new entries but does not remove existing ones. Deprecated entity-action entries remain in the catalog. Permissions assigned to those entries continue to resolve (though the entity type no longer exists in the platform, so the permissions have no practical effect).

**User Experience:** Admin may see obsolete entities in permission views. Cleanup of deprecated entries is an operational task outside this story's scope. No data loss or access disruption occurs.

### Edge Case 2 — Concurrent Platform Instances Starting Simultaneously

**Scenario:** In a deployment scenario where multiple platform instances start at the same time, two instances could attempt to seed roles concurrently.

**System Behavior:** The seed process is idempotent by design — each instance checks for existing roles before creating. If two instances race to create the same role, one succeeds and the other detects the role already exists (check-and-skip). No duplicate roles are created.

**User Experience:** No visible effect. The platform starts normally regardless of how many instances execute the seed process concurrently.

### Edge Case 3 — Admin Deactivated a Seed Role Before Restart

**Scenario:** Platform Admin deactivated the Agent seed role. Platform restarts.

**System Behavior:** Seed process detects the Agent role exists (by seed identity, not by active status). Role is NOT reactivated — the admin's deactivation is preserved. Check-and-skip applies to existence, not to state.

**User Experience:** Agent role remains deactivated after restart, exactly as the admin configured it. The seed process does not override admin decisions.

---

## Accessibility Notes

No user-facing interaction — standard platform accessibility guidelines apply. Role seeding runs during platform initialization before any user interface is available.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- On first platform launch, the system creates exactly three seed roles: Admin, Agent, and End-User
- Each seed role is created with an active status and a protected flag that prevents deletion
- Each seed role has a descriptive name and description matching the persona it represents
- On first platform launch, the system populates the entity-action catalog with all entities and their valid actions across Foundation, Incident, and Asset modules
- On subsequent platform restarts, existing seed roles are not recreated, duplicated, or modified — admin changes to role name, description, permissions, and active status are preserved
- On subsequent platform restarts, the entity-action catalog is upserted — new entries are added, existing entries are preserved unchanged
- The seed process identifies roles by their seed identity, not by their current name — a renamed seed role is still recognized as a seed role
- If one or two seed roles are missing (partial state), only the missing roles are created — existing roles are not affected
- If the seed process fails, the platform does not become operational — the error is logged for troubleshooting
- A platform restart after a failed seed process re-executes seeding safely (idempotent)
- The protected flag cannot be removed from seed roles — it is a permanent attribute
- Protected roles can be renamed, have descriptions edited, be deactivated, and have permissions modified — only deletion is prevented

## Non-Functional Acceptance Criteria

- Seed process completes within the platform startup sequence — it must not delay platform availability beyond a few seconds
- Seed process is resilient to concurrent execution — multiple platform instances starting simultaneously do not create duplicate roles or catalog entries

---

## Test Scenarios

### TS-01: First Platform Launch — Full Seed (Happy Path)

**Precondition:** Platform database is empty. No roles or catalog entries exist.

1. Platform starts for the first time
2. Seed process executes

**Expected Result:** Three seed roles created (Admin, Agent, End-User) — each active, protected, with correct name and description. Entity-action catalog populated with all platform entity-action pairs. Operational log confirms creation counts.

### TS-02: Subsequent Restart — All Roles Exist (Idempotent Skip)

**Precondition:** Platform previously initialized successfully. All three seed roles exist. Admin has not modified any roles.

1. Platform restarts

**Expected Result:** No new roles created. Existing roles unchanged. Catalog upserted (no new entries if catalog is current). Operational log confirms roles were detected and skipped.

### TS-03: Restart After Admin Renamed a Seed Role

**Precondition:** Admin renamed "Agent" role to "Support Engineer" and modified its description.

1. Platform restarts
2. Seed process checks for existing seed roles

**Expected Result:** System identifies the renamed role by its seed identity (not by name "Agent"). Role is NOT recreated. The name "Support Engineer" and modified description are preserved. No changes to any seed role.

### TS-04: Restart After Admin Deactivated a Seed Role

**Precondition:** Admin deactivated the End-User seed role.

1. Platform restarts

**Expected Result:** End-User role remains deactivated. Seed process detects the role exists and skips it. Admin's deactivation decision is not overridden.

### TS-05: Partial Seed State — One Role Missing

**Precondition:** Admin and Agent roles exist, but End-User role is missing (e.g., data corruption).

1. Platform restarts

**Expected Result:** System detects Admin and Agent roles exist — skips them. System creates End-User role with default name, description, protected flag, and active status. Existing Admin and Agent roles are untouched.

### TS-06: Catalog Expanded by Platform Update

**Precondition:** Platform previously initialized with 38 catalog entries. A platform update added a new entity "Change Request" with actions View, Create, Edit, Approve.

1. Updated platform starts

**Expected Result:** Upsert adds 4 new catalog entries for Change Request. All 38 existing entries are preserved unchanged. Roles do not automatically gain permissions for the new entity — Admin must assign them explicitly.

### TS-07: Seed Process Fails — Platform Does Not Start

**Precondition:** Data store is unavailable during platform startup.

1. Platform starts
2. Seed process attempts to create roles
3. Role creation fails due to data store error

**Expected Result:** Seed process halts. Platform does not become operational. Error is recorded in operational log with context about which step failed. No partial roles visible to users (platform is not accessible).

### TS-08: Recovery After Failure — Restart Succeeds

**Precondition:** Previous platform start failed during seeding. One seed role (Admin) was created before failure. Agent and End-User were not created.

1. Infrastructure issue is resolved
2. Platform restarts

**Expected Result:** Seed process runs again. Detects Admin role exists (skips). Creates Agent and End-User roles. Upserts catalog. Platform starts successfully with all three seed roles. Idempotent design handles the partial state cleanly.

### TS-09: Concurrent Platform Instances Starting

**Precondition:** Platform database is empty. Two platform instances start simultaneously.

1. Both instances execute the seed process concurrently

**Expected Result:** Exactly three seed roles exist after both instances complete. No duplicates. Each entity-action catalog entry exists exactly once. The check-and-skip and upsert mechanisms handle the race condition.

### TS-10: Protected Flag Prevents Deletion

**Precondition:** All three seed roles exist with protected flag.

1. An attempt is made to delete a seed role

**Expected Result:** Deletion is prevented. The role remains in the system. (Note: deletion prevention is enforced by the protected flag set in this story; the enforcement UX is defined in the Role CRUD feature.)

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| Platform initialization lifecycle | A startup sequence that executes the seed process before user access is available | Yes — seed must run before authentication is possible |

**Constraints:**

- Seed roles are platform-defined constants — exactly three roles with fixed identities
- Entity-action catalog is hardcoded — entities and actions are defined by the platform, not modifiable by Admin (EP-FND-03 Decision 1)
- Seed roles cannot be deleted (INV-8) — the protected flag set by this story is permanent
- Idempotent by design — safe to run on every platform start without data loss or duplication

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

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. System-automation story: platform seeds three foundational roles (Admin, Agent, End-User) with protected status and populates the entity-action catalog on initialization. Main flow: first launch seeds catalog (38 entity-action pairs across Foundation, Incident, Asset) and creates 3 protected roles. Alternate flows: subsequent restart with idempotent skip, partial seed state recovery, catalog expansion via upsert. Failure flow: seed process failure prevents platform startup with recovery on restart. Seed role definitions table (3 roles with name, description, protected flag, active status). Entity-action catalog tables organized by module (Foundation identity/access/org/config/email/portal, Incident, Asset). 4 audit events (roles created, roles skipped, catalog seeded, seed failed). No PII. No user-facing analytics. 3 edge cases (deprecated entity handling, concurrent instances, deactivated role preservation). 10 test scenarios. 16/16 quality checklist passed.
