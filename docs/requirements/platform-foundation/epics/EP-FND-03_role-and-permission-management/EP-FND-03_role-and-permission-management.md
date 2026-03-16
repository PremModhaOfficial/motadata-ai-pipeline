# Epic

## Epic Identification

**Epic ID:** EP-FND-03
**Epic Name:** Role & Permission Management
**PRD Reference:** PRD-FND (Platform Foundation) v1.1

---

## Purpose

This epic delivers the platform's access control foundation — an ABAC-style permission model with seed roles, custom roles, and runtime permission resolution that every module depends on to enforce visibility, assignment, and action control.

It implements PRD capability C3 (Role & Permission Management): create and manage roles, define permissions as entity-action-scope triplets, seed foundational roles with default permissions at platform initialization, and resolve a user's effective permissions by unioning direct and group-inherited roles with scope evaluation.

Without this epic, no module can enforce who can see, create, edit, or delete records. Incident assignment, asset scoping, and portal visibility all depend on the permission model defined here.

---

## Scope Boundaries

### In Scope

- Seed roles (Admin, Agent, End-User) created automatically on platform initialization with comprehensive default permissions
- Idempotent seed process — safe across restarts, no duplicate roles or permission resets
- Custom role creation, editing, and deactivation by Platform Admin
- Seed role protection — rename and permission modification allowed, deletion prevented, deactivation allowed
- Role listing with status visibility
- Hardcoded entity-action catalog provided by the system (entities and their valid actions for all platform modules)
- Permission definition as entity + action + scope triplets, with Admin selecting from the catalog and choosing scope level
- Permission assignment to roles (add, remove, view)
- Runtime permission resolution: union of directly assigned roles plus group-inherited roles
- Scope evaluation against the four fixed levels (Assigned to Me, Assigned to My Group, Assigned to My Department, All)
- Broadest-scope-wins when the same entity-action appears at multiple scope levels across a user's roles
- Deactivated user fast-path denial — no role or permission evaluation performed

---

### Out of Scope

- Group CRUD and membership management — owned by EP-FND-04 (Group Management)
- User-to-role assignment UI — owned by EP-FND-02 (User Management)
- Deny rules or permission overrides — INV-3 mandates additive-only, no deny
- Role hierarchy or precedence among roles — INV-4 mandates flat roles
- Custom or additional scope levels — INV-6 fixes four levels as platform constants
- Field-level permissions — PRD out of scope for prototype
- Per-user permission overrides — permissions are role-based only
- Audit trail for permission changes — modules own their own audit

---

## Personas & Actors

- **Platform Admin** (primary) — creates custom roles, manages role lifecycle, assigns permissions to roles, views role details and permission assignments
- **System** — seeds initial roles and default permissions on platform initialization, resolves effective permissions at runtime for every access-controlled action across all modules

---

## Key Design Decisions

| Decision | Options Considered | Chosen Approach | Rationale |
|---|---|---|---|
| ABAC entity registration mechanism (PRD deferred decision) | A) Hardcoded entity catalog — system ships fixed entity-action definitions; B) Dynamic entity registry — modules self-register at runtime | A) Hardcoded entity catalog | Prototype has three known modules (Foundation, Incident, Asset) with well-defined entities. Hardcoded catalog is simple, prevents invalid combinations, and avoids runtime registration complexity with no prototype benefit. |
| Permission definition model | A) Freeform — Admin types entity, action, scope; B) Catalog-driven selection — system provides entity-action catalog, Admin selects and sets scope; C) Fully pre-defined — all combinations pre-seeded, Admin toggles on/off | B) Catalog-driven selection | Guided experience prevents invalid combinations. Same entity-action pair can exist on different roles at different scope levels (e.g., Agent gets Incident.View at "My Group", Admin gets Incident.View at "All"). Matches the breakdown's two-step "define" then "assign" model. |
| Seed role default permissions | A) Minimal — only authentication-level access, Admin configures the rest; B) Comprehensive — complete default permission set per persona, Admin can modify | B) Comprehensive defaults | Matches "seed data over admin dependency" principle from the breakdown. Platform is usable immediately: Admin gets All scope on everything, Agent gets typical group/department-scoped access, End-User gets requester-scoped access (own records). Consistent with EP-FND-07's sensible defaults pattern. |
| "My Department" scope interpretation | A) Exact match — only the user's own department; B) Subtree — user's department and all child departments beneath it | B) Subtree | EP-FND-05 defines departments as hierarchical. Subtree scope enables department heads to see their entire org's records without needing "All" scope. Natural fit with hierarchical org structure. |

---

## Feature Overview

| Feature ID | Feature Name | Brief Description |
|---|---|---|
| FE-FND-03.0 | Seed Roles & Default Permissions | Bootstrap Admin, Agent, and End-User roles with comprehensive default permission sets on platform initialization |
| FE-FND-03.1 | Role CRUD | Create, edit, deactivate custom roles; protect seed roles from deletion; list all roles with status |
| FE-FND-03.2 | Permission Definition & Assignment | Define entity-action-scope permissions from the system catalog and assign them to roles |
| FE-FND-03.3 | Permission Resolution | Resolve a user's effective permissions at runtime by unioning direct and group-inherited roles with scope evaluation |

---

## Epic-Level User Journeys

### Journey 1: System — Bootstrap Platform with Seed Roles

*Platform initializes and seeds the role/permission foundation so the system is usable from first launch.*

**Path:** Platform initialization → Seed Roles & Default Permissions (create Admin, Agent, End-User roles with comprehensive permission sets) → Roles available for assignment in User Management (EP-FND-02) and Group Management (EP-FND-04)

**Actor variants:**
- *First deployment:* All three seed roles created with comprehensive default permissions. Platform Admin can immediately create users and assign them meaningful roles.
- *Subsequent restarts:* Seed process detects existing roles and skips creation (idempotent). No duplicate roles, no permission resets. Admin modifications to seed role permissions are preserved.

### Journey 2: Platform Admin — Create and Configure Custom Role

*Admin creates a specialized role with tailored permissions beyond what seed roles provide.*

**Path:** Role CRUD (create custom role with name and description) → Permission Definition & Assignment (select entity-action pairs from catalog, set scope level for each, assign to role) → Role available for assignment to users (EP-FND-02) and groups (EP-FND-04)

**Actor variants:**
- *New specialized role:* Admin creates a role (e.g., "Incident Manager") → assigns permissions with appropriate scope levels → role is immediately available for assignment. Permissions take effect at next access check for users with this role.
- *Modify seed role permissions:* Admin adjusts a seed role's permissions (e.g., broadens Agent's access to assets). Existing users with that role gain the updated permissions at next resolution. Role's name and description are also editable.
- *Deactivate role:* Admin deactivates an unused custom role. Users who had this role lose its permissions at next resolution. Seed roles can be deactivated (but not deleted) — deactivation removes their permissions from resolution.

### Journey 3: System — Resolve Permissions at Access Time

*When any module needs to check "can this user perform this action on this entity?", the permission resolution engine computes the answer.*

**Path:** Access request received → Permission Resolution (check deactivated status → collect directly assigned roles → collect group-inherited roles via EP-FND-04 → union all permissions → evaluate scope against entity context) → Grant or deny access

**Actor variants:**
- *Direct roles only:* User has roles assigned directly. Resolution collects direct roles → unions permissions → evaluates scope against the entity. Straightforward path.
- *Group-inherited roles:* User belongs to groups with assigned roles. Resolution collects both direct and group-inherited roles → unions all permissions → evaluates scope. Group membership broadens access additively.
- *Mixed scope levels:* Same entity-action appears in multiple roles at different scope levels. The broadest scope wins (e.g., "My Group" from one role + "All" from another → effective scope is "All"). Additive model naturally resolves this.
- *Deactivated user:* Resolution short-circuits at identity check — access denied immediately, no role collection or permission evaluation performed.

---

## Success Criteria

- Platform initializes with Admin, Agent, and End-User seed roles, each carrying a meaningful default permission set, making the system usable before any admin configuration
- Platform Admin can create custom roles tailored to organizational needs and assign specific permissions with appropriate scope levels
- Seed roles cannot be deleted, preserving the platform's foundational role definitions regardless of admin actions
- Every access-controlled action across all modules (Incident, Asset, Foundation) resolves through the same permission resolution path — no module-specific permission logic
- Permission resolution correctly unions direct and group-inherited roles, applying the broadest scope when the same entity-action appears at multiple levels
- Deactivated users are denied access immediately without unnecessary permission evaluation
- Downstream modules (Incident, Asset) can consume the permission model to enforce visibility, assignment, and action control without building their own access control

---

## Dependencies & Constraints

**Dependencies:**

| Dependency | What this epic needs | Blocking |
|---|---|---|
| None | This epic has no upstream dependencies — it is in Phase A (bootstrap) | — |

**Constraints:**

- Additive-only permission model — no deny or override mechanism (INV-3)
- Flat roles with no hierarchy or precedence (INV-4)
- Four fixed scope levels are platform constants — not extensible by Admin (INV-6)
- Seed roles cannot be deleted, only deactivated (INV-8)
- Single-tenant prototype — no tenant-scoped role isolation

**Downstream consumers (not blocking this epic, but depend on it):**
- EP-FND-02 (User Management) — assigns roles to users
- EP-FND-04 (Group Management) — assigns roles to groups, group-inherited roles feed permission resolution
- EP-FND-01 (Authentication) — session validation depends on user active status, which ties to permission resolution
- Incident Management module — consumes permission resolution for incident visibility, assignment, and action control
- Asset Management module — consumes permission resolution for asset scoping and ownership

---

## Open Questions (Design Gate)

**Blocking (must resolve before feature elaboration):**
- None. PRD invariants, the breakdown structure, and the design decisions above provide sufficient clarity.

**Non-blocking (can resolve during feature elaboration):**
- What is the exact default permission set for each seed role? Requires enumerating the entity-action catalog first. (FE-FND-03.0)
- When a role is deactivated, should existing user/group assignments be preserved-but-inactive (allowing reactivation to restore access) or removed? (FE-FND-03.1)
- Should the system prevent assigning permissions to a deactivated role? (FE-FND-03.2)
- Should there be a "view effective permissions for user" capability for Admin audit purposes? The breakdown's resolution stories are system-facing only. (FE-FND-03.3)
- How should permissions with overlapping scope levels be presented when Admin views a role's assigned permissions? (FE-FND-03.2 — UX question)

---

## Epic Quality Checklist

- [x] Focuses on capability and outcome, not activities or implementation
- [x] Scope boundaries clearly separate this epic from adjacent epics
- [x] Features are shippable functional slices, not technical components
- [x] Success criteria describe observable outcomes, not pass/fail checks
- [x] Dependencies are at module/system level, not implementation level
- [x] Cross-references follow convention (feature IDs in Feature Overview; descriptive references elsewhere)
- [x] No story-level rules, limits, or acceptance criteria
- [x] Key design decisions documented with rationale and alternatives considered
- [x] User journeys trace all significant actor paths through this epic's scope
- [x] Open questions classified as blocking/non-blocking — no blocking questions remain

---

## Revision History

- **2026-03-02 -- v1.0 -- Product Lead --** Initial epic elaboration. 4 features (Seed Roles & Default Permissions, Role CRUD, Permission Definition & Assignment, Permission Resolution), 15 stories. Key decisions: hardcoded entity-action catalog (prototype scope), catalog-driven permission selection model, comprehensive seed role defaults for immediate platform usability, department scope interpreted as subtree for hierarchical org support. No blocking open questions. Additive-only ABAC model with 4 fixed scope levels per PRD invariants.
