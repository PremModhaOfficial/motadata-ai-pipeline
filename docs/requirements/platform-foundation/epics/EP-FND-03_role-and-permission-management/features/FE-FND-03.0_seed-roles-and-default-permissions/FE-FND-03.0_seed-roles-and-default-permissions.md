# Feature

## Feature Identification

**Feature ID:** FE-FND-03.0
**Feature Name:** Seed Roles & Default Permissions
**Epic Reference:** EP-FND-03: Role & Permission Management
**PRD Reference:** PRD-FND (Platform Foundation) v1.1

---

## Summary

This feature bootstraps the platform's role and permission foundation on first initialization — seeding the entity-action catalog, creating the three foundational roles (Admin, Agent, End-User), and assigning each a comprehensive default permission set. The platform is immediately functional from first launch: users can be created, assigned roles, and access-controlled without any prior admin configuration. The seed process is idempotent, preserving admin modifications across platform restarts.

---

## Scope Boundaries

### In Scope

- Seed the entity-action catalog on platform initialization (all entities and their valid actions across Foundation, Incident, and Asset modules)
- Create Admin, Agent, and End-User seed roles with names, descriptions, and active status
- Mark seed roles as protected — deletion prevented, deactivation allowed, name and permission modification allowed
- Assign comprehensive default permissions to each seed role following persona-appropriate scope levels
- Idempotent seed process — roles use check-and-skip (no duplicates, no permission resets), catalog uses upsert (new entries added, existing preserved)

---

### Out of Scope

- Custom role creation by Platform Admin — owned by FE-FND-03.1 (Role CRUD)
- Admin-driven permission selection and assignment — owned by FE-FND-03.2 (Permission Definition & Assignment)
- Runtime permission resolution engine — owned by FE-FND-03.3 (Permission Resolution)
- Group creation and membership — owned by EP-FND-04 (Group Management)
- User creation and role assignment — owned by EP-FND-02 (User Management)
- Seed data for entities outside Role & Permission (e.g., account branding defaults are in EP-FND-07)

---

## Applicability & Preconditions (Feature-Level)

- Platform is starting (first launch or restart)
- No prior admin action is required — this feature runs automatically as part of platform initialization
- The seed process executes before any user can authenticate or perform actions

---

## Key Design Decisions

| Decision | Options Considered | Chosen Approach | Rationale |
|---|---|---|---|
| Entity-action catalog ownership | A) Seed catalog in FE-FND-03.0 alongside roles — bootstrap owns all prerequisites; B) Seed catalog in FE-FND-03.2 — Permission Definition & Assignment owns catalog creation | A) Seed in FE-FND-03.0 | The catalog is a system prerequisite, not an admin-created artifact. FE-FND-03.0 seeds everything needed for first launch. FE-FND-03.2 provides admin UI over the already-seeded catalog. Option B creates a circular dependency — seed roles need permissions from a catalog that hasn't been created yet. |
| Seed role default permission philosophy | Admin: All scope on everything; Agent: My Group scope on operational entities; End-User: Assigned to Me scope on limited entities | Persona-appropriate scope tiers | Admin must have full control from day one. Agents work within their group's assignments and don't manage platform configuration. End-Users see only their own records, matching the portal experience (INV-10). Comprehensive defaults mean the platform is usable immediately — consistent with EP-FND-07's sensible defaults pattern. |
| Idempotency strategy | A) Check-and-skip everything; B) Roles check-and-skip, catalog upsert; C) Re-seed on every start (overwrites admin changes) | B) Roles check-and-skip, catalog upsert | Roles use check-and-skip to preserve admin modifications (renamed roles, adjusted permissions). Catalog uses upsert so platform updates can introduce new entity-action entries without a migration step. Option C destroys admin work. Option A would miss new catalog entries on platform updates. |

---

## User Story Mapping

| Story ID | Story Title | Primary Intent |
|---|---|---|
| US-FND-03.0.01 | Seed Admin, Agent, and End-User roles on platform initialization | Create the three foundational roles with protected status so the platform has assignable roles from first launch |
| US-FND-03.0.02 | Assign default permissions to each seed role | Populate each seed role with a comprehensive, persona-appropriate default permission set so the platform enforces meaningful access control from first launch |

---

## End-to-End User Journeys

### Journey 1: System — First Platform Initialization

*Platform starts for the first time and bootstraps the complete role/permission foundation.*

**Path:** Platform starts → Seed entity-action catalog (all entities and valid actions for Foundation, Incident, Asset) → Create Admin role (protected, active, with name and description) → Create Agent role (protected, active) → Create End-User role (protected, active) → Assign default permissions to each role (Admin at All scope, Agent at My Group scope, End-User at Assigned to Me scope) → Roles ready for user assignment

**Actor variants:**
- *Clean start:* No existing data. Full seed runs — catalog populated, three roles created, all default permissions assigned. Platform is immediately functional.

### Journey 2: System — Subsequent Platform Restart

*Platform restarts and preserves existing state while picking up any catalog additions.*

**Path:** Platform starts → Detect existing seed roles (skip creation) → Upsert entity-action catalog (add new entries if any, preserve existing) → Preserve all existing permission assignments → Platform operational with admin modifications intact

**Actor variants:**
- *No changes since last start:* Seed detection finds all roles and catalog entries present. Nothing created or modified. Platform resumes normally.
- *Admin modified seed roles:* Admin renamed "Agent" to "Support Engineer" and adjusted its permissions between restarts. Restart detects existing role by identity (not name), skips creation, preserves all modifications including renamed label and adjusted permissions.
- *Catalog expanded by platform update:* New entity-action entries added in an update (e.g., new Asset actions). Upsert inserts new catalog entries. Existing permissions unchanged — Admin must explicitly assign new permissions to roles via the permission assignment feature.

---

## Story Handoff Expectations

| From (Story Behavior) | To (Story Behavior) | What Must Be Established |
|---|---|---|
| Seed roles on initialization | Role CRUD (FE-FND-03.1) — list, edit, deactivate roles | Three roles exist with name, description, active status, and protected flag. Protected flag prevents deletion but allows all other modifications including deactivation. |
| Seed roles on initialization | User role assignment (EP-FND-02) | Roles exist and are assignable to users from platform first launch. No admin setup required before user creation. |
| Seed roles on initialization | Group role assignment (EP-FND-04) | Roles exist and are assignable to groups from platform first launch. |
| Assign default permissions to seed roles | Permission assignment view (FE-FND-03.2) | Default permissions are assigned and visible when Admin views a seed role's permission set. Admin can modify these assignments. |
| Seed entity-action catalog (established during both stories) | Permission definition & assignment (FE-FND-03.2) | Entity-action catalog is populated and available for Admin to select from when assigning permissions to any role. |
| Assign default permissions to seed roles | Permission resolution (FE-FND-03.3) | Seed role permissions are available for resolution. When a user with a seed role makes an access request, the resolution engine can collect and evaluate the role's permissions. |

---

## Dependencies & Constraints

**Dependencies:**

| Dependency | What this feature needs | Blocking |
|---|---|---|
| Platform initialization infrastructure | A platform startup lifecycle that invokes the seed process before user access is possible | Yes — seed must run before authentication is available |

**Constraints:**

- Entity-action catalog is hardcoded — entities and actions are defined by the platform, not by Admin (epic Decision 1)
- Seed roles cannot be deleted, only deactivated (INV-8)
- Four fixed scope levels only — Me, My Group, My Department, All (INV-6)
- Additive-only permissions — seed role defaults follow the same additive model as all permissions (INV-3)
- Single-tenant prototype — one set of seed roles, no tenant isolation

---

## Success Indicators

- Platform starts with three usable roles (Admin, Agent, End-User) and a meaningful default permission set — no admin configuration needed before creating users
- Subsequent platform restarts preserve all admin modifications to seed roles and their permissions
- Entity-action catalog is available from first launch, enabling the permission assignment feature to function immediately
- Seed roles are protected from accidental deletion, preserving the platform's foundational access control structure
- Downstream features (Role CRUD, Permission Assignment, Permission Resolution) can operate against seed data without any prerequisite admin actions

---

## Open Design Questions (Design Gate)

**Blocking (must resolve before story elaboration):**
- None.

**Non-blocking (can resolve during story elaboration):**
- What is the exact entity-action catalog? Requires enumerating all entities (User, Role, Group, Location, Department, Account, Email Template, Incident, Asset, etc.) and their valid actions (View, Create, Edit, Delete, Assign, etc.). (US-FND-03.0.02)
- What are the exact default permissions per seed role? Follows the persona-appropriate scope philosophy but needs specific entity-action-scope mappings for each role. (US-FND-03.0.02)
- Should the seed process produce operational log entries (e.g., "Created Admin role", "Seeded 42 catalog entries") for first-launch visibility? (US-FND-03.0.01)

---

## Security & Privacy Considerations

| Concern Area | Applicable? | How Addressed |
|---|---|---|
| Authentication & Identity | No | Seed runs during platform initialization before any user authentication is possible |
| Authorization & Access Control | Yes | Seed roles define the initial access control posture for the entire platform. Admin role receives full access (All scope). The default permission set must be reviewed to ensure no unintended privilege gaps or over-grants for Agent and End-User roles. |
| Input Validation & Injection | No | No user input involved — all seed data is system-defined |
| Data Privacy & Compliance | No | Role names, descriptions, and permission definitions are non-sensitive platform configuration data |
| Sensitive Data Protection | No | No sensitive data involved in role or permission seeding |
| Audit & Accountability | Yes | Seed events should be attributable to "System" actor for operational auditability. Distinguishes system-seeded state from admin-configured state. |
| Rate Limiting & Abuse Prevention | No | One-time initialization process with no external input. No abuse vector. |
| Communication Security | No | Seed process is internal to platform startup. No external communication involved. |

---

## Feature Quality Checklist

- [x] Focuses on functional capability, not UI or interaction details
- [x] Scope boundaries clearly separate this feature from adjacent features
- [x] All user stories are mapped with clear primary intent
- [x] Success indicators describe observable outcomes, not delivery checklists
- [x] Dependencies are at capability/module level, not implementation level
- [x] Cross-references follow convention (story IDs in User Story Mapping; descriptive references elsewhere)
- [x] No detailed business rules, acceptance criteria, or implementation details
- [x] Security & Privacy Considerations reviewed against checklist — applicable concerns documented
- [x] Key design decisions documented with rationale and alternatives considered
- [x] User journeys trace all significant actor paths through this feature's stories
- [x] Story handoff expectations define clear prerequisites between stories
- [x] Open design questions classified as blocking/non-blocking — no blocking questions remain

---

## Revision History

- **2026-03-02 -- v1.0 -- Product Lead --** Initial feature elaboration. 2 stories (seed roles on initialization, assign default permissions). Key decisions: entity-action catalog seeded in this feature (bootstrap owns all prerequisites), persona-appropriate scope tiers for seed role defaults (Admin=All, Agent=My Group, End-User=Me), hybrid idempotency (roles check-and-skip, catalog upsert). Security considerations: authorization (seed defines initial access posture), audit (system actor attribution). No blocking open questions.
