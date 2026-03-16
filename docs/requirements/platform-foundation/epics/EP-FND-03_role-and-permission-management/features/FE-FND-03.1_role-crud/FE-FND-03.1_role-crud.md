# Feature

## Feature Identification

**Feature ID:** FE-FND-03.1
**Feature Name:** Role CRUD
**Epic Reference:** EP-FND-03: Role & Permission Management
**PRD Reference:** PRD-FND (Platform Foundation) v1.1

---

## Summary

This feature enables Platform Admin to create custom roles, edit any role (seed or custom), manage role lifecycle through deactivation and reactivation, and browse the complete role directory. It enforces seed role deletion protection — the three foundational roles (Admin, Agent, End-User) can never be deleted, only deactivated. Custom roles can be deleted when they have no active assignments. Together with the seed roles established by the bootstrap feature, this provides the complete role management capability that permission assignment, user management, and group management depend on.

---

## Scope Boundaries

### In Scope

- Create custom roles with name and description
- Edit any role's name and description (seed and custom alike)
- Deactivate any role (seed and custom) — reversible, assignments preserved-but-inactive
- Reactivate previously deactivated roles — restores assignments to active state
- Enforce seed role deletion protection — system prevents deletion of protected roles
- Delete custom roles — permitted only when the role has zero active user/group assignments
- List all roles with status (Active/Deactivated), type (Seed/Custom), and assignment count
- Role name uniqueness enforcement across all roles (active and deactivated)

---

### Out of Scope

- Permission assignment to roles — owned by FE-FND-03.2 (Permission Definition & Assignment)
- Role assignment to users — owned by EP-FND-02 (User Management)
- Role assignment to groups — owned by EP-FND-04 (Group Management)
- Permission resolution behavior for deactivated roles — owned by FE-FND-03.3 (Permission Resolution)
- Seed role creation — owned by FE-FND-03.0 (Seed Roles & Default Permissions)
- Role hierarchy or precedence — INV-4 mandates flat roles

---

## Applicability & Preconditions (Feature-Level)

- Platform is initialized and seed roles exist (FE-FND-03.0 completed successfully)
- Actor has Platform Admin role (or equivalent permissions for role management)
- Entity-action catalog exists (seeded by FE-FND-03.0) — roles created here will receive permissions via FE-FND-03.2

---

## Key Design Decisions

| Decision | Options Considered | Chosen Approach | Rationale |
|---|---|---|---|
| Deactivation behavior for existing assignments (resolving epic open question) | A) Preserved-but-inactive — assignments remain, permissions excluded from resolution, reactivation restores access; B) Removed — assignments deleted, reactivation doesn't restore | A) Preserved-but-inactive | Reversible and safe. Matches user deactivation pattern (INV-2 soft-delete preserves records). Resolution engine skips deactivated roles. Admin can explicitly remove assignments via EP-FND-02/EP-FND-04 if cleanup is desired. |
| Role name uniqueness | A) Unique names required across all roles (active and deactivated); B) Duplicate names allowed | A) Unique names required | Prevents confusion during role assignment. If admin wants to reuse a name from a deactivated role, they reactivate it or rename it first. Clear identity for every role. |
| Custom role deletion with existing assignments | A) Prevent deletion if assigned — admin must unassign first; B) Cascade removal — delete role and remove all assignments; C) Soft-delete only — no hard-delete, only deactivation | A) Prevent deletion if assigned | Protects against accidental access revocation. Admin must consciously unassign users/groups before deleting. Roles with zero assignments can be deleted freely. Balances cleanup with safety. |
| Seed role visual distinction | A) Type indicator (Seed/Custom) in role list and detail view; B) No visual distinction | A) Type indicator | Helps admin distinguish platform-provided from admin-created roles. Sets expectations about deletion protection. Prevents confusion when admin encounters deletion prevention for seed roles. |

---

## User Story Mapping

| Story ID | Story Title | Primary Intent |
|---|---|---|
| US-FND-03.1.01 | Create a custom role with name and description | Enable admin to define new roles tailored to organizational needs |
| US-FND-03.1.02 | Edit a role's name and description | Enable admin to update role identity for both seed and custom roles |
| US-FND-03.1.03 | Deactivate a role | Enable admin to disable a role without destroying it — permissions excluded from resolution, assignments preserved |
| US-FND-03.1.04 | Prevent deletion of seed roles (allow deactivation only) | Protect the platform's foundational role definitions from accidental or intentional removal |
| US-FND-03.1.05 | List all roles with status | Provide admin with a browsable directory of all roles showing type, status, and assignment context |

---

## End-to-End User Journeys

### Journey 1: Platform Admin — Create and Manage Custom Role

*Admin creates a specialized role to match organizational needs, manages it over time.*

**Path:** Browse role list (see seed roles and any existing custom roles) → Create new custom role with name and description → Role appears in list as "Custom, Active" → Admin assigns permissions to the role via the permission assignment feature → Admin later edits the role's description to clarify its purpose → Admin eventually deactivates the role when it's no longer needed → Assignments preserved, permissions excluded from resolution

**Actor variants:**
- *First custom role:* Admin sees only the 3 seed roles in the list. Creates a new role. Role list grows to 4. Role is immediately available for permission assignment and user/group assignment.
- *Edit seed role:* Admin renames "Agent" to "Support Engineer" to match organizational terminology. Name and description update. Role retains its seed type and protected flag. All users assigned this role see the new name.
- *Deactivate then reactivate:* Admin deactivates a custom role. Later decides to restore it. Reactivates the role — all previous user/group assignments become effective again, permissions resume contributing to resolution.

### Journey 2: Platform Admin — Handle Seed Role Deletion Attempt

*Admin tries to delete a seed role — system prevents it and guides toward deactivation.*

**Path:** Browse role list → Select a seed role → Attempt to delete → System prevents deletion with explanation (protected seed role) → Admin understands the constraint → Admin deactivates the role instead → Role deactivated, assignments preserved, permissions excluded from resolution

**Actor variants:**
- *Admin accepts guidance:* Admin reads the prevention message, understands seed roles can be deactivated but not deleted, proceeds with deactivation.
- *Admin needs the role gone permanently:* Admin wants the role completely removed. System explains this is not possible for seed roles. Admin deactivates instead, which achieves the practical effect (permissions excluded from resolution) without destroying the role definition.

### Journey 3: Platform Admin — Clean Up Unused Custom Role

*Admin deletes a custom role that is no longer needed and has no assignments.*

**Path:** Browse role list → Identify an unused custom role (zero assignments shown) → Delete → System confirms deletion → Role permanently removed from the list

**Actor variant — role has assignments:**
- Admin selects a custom role with active user or group assignments → Attempts to delete → System prevents deletion with explanation (role has active assignments, showing count) → Admin navigates to user/group management to remove assignments → Returns to role management and deletes the now-unassigned role

---

## Story Handoff Expectations

| From (Story Behavior) | To (Story Behavior) | What Must Be Established |
|---|---|---|
| Create custom role | Edit role | Role exists with name, description, Active status, and Custom type. Editable fields: name and description. |
| Create custom role | Permission assignment (FE-FND-03.2) | Role exists and is available as a target for permission assignment. Role has no permissions initially (admin must assign). |
| Create custom role | User/group role assignment (EP-FND-02, EP-FND-04) | Role exists and appears in role selection when assigning roles to users or groups. |
| Create custom role | List roles | New role appears in the role list with Custom type, Active status, and zero assignment count. |
| Edit role | List roles | Updated name and description are reflected in the role list and anywhere the role is referenced. |
| Deactivate role | Permission resolution (FE-FND-03.3) | Role's status is Deactivated. Resolution engine must exclude this role's permissions from any user's effective permission set. |
| Deactivate role | List roles | Deactivated role appears in the list with Deactivated status indicator. |
| Deactivate role | User/group assignment views (EP-FND-02, EP-FND-04) | Deactivated role remains listed in user/group assignments but marked as inactive. Assignment is preserved but non-effective. |
| Prevent seed role deletion | All role management stories | Seed roles are always present in the system. Admin can edit, deactivate, and reactivate them, but never delete. |
| List roles | All other role stories | Role list is the primary entry point for all role management actions — create, edit, deactivate, reactivate, delete. |

---

## Dependencies & Constraints

**Dependencies:**

| Dependency | What this feature needs | Blocking |
|---|---|---|
| FE-FND-03.0 (Seed Roles & Default Permissions) | Seed roles (Admin, Agent, End-User) must exist with protected flag. Entity-action catalog must be populated. | Yes — this feature manages roles that include the seed roles |

**Constraints:**

- Flat roles — no hierarchy or precedence among roles (INV-4)
- Seed roles cannot be deleted, only deactivated (INV-8)
- Role names must be unique across all roles (active and deactivated)
- Custom role deletion blocked when active user/group assignments exist
- Single-tenant prototype — one set of roles for the entire platform

---

## Success Indicators

- Platform Admin can create custom roles tailored to the organization's structure and immediately assign them to users and groups
- Admin can rename seed roles to match organizational terminology without affecting the roles' protected status or permission assignments
- Deactivation is safely reversible — reactivation restores a role's contribution to permission resolution without requiring re-assignment
- Seed roles cannot be accidentally or intentionally deleted, preserving the platform's foundational access control definitions
- The role list provides clear visibility into each role's type (seed/custom), status (active/deactivated), and assignment count, enabling informed management decisions
- Custom roles that are no longer needed can be permanently removed after clearing their assignments

---

## Open Design Questions (Design Gate)

**Blocking (must resolve before story elaboration):**
- None.

**Non-blocking (can resolve during story elaboration):**
- Should the role list support pagination, or is the expected role count small enough for a single scrollable list? (Prototype likely has <50 roles — a simple list may suffice)
- Should there be a confirmation dialog before deactivation, or only before deletion? (Deactivation is reversible; deletion is not)
- Should the role detail view show which users/groups are currently assigned as a quick reference, or is that information only available in EP-FND-02/EP-FND-04?

---

## Security & Privacy Considerations

| Concern Area | Applicable? | How Addressed |
|---|---|---|
| Authentication & Identity | No | Role management does not affect authentication flows |
| Authorization & Access Control | Yes | Only Platform Admin can create, edit, deactivate, reactivate, or delete roles. Role management actions directly affect the platform's access control posture — changes to roles cascade to all users/groups assigned those roles via permission resolution. |
| Input Validation & Injection | Yes | Role name and description are free-text fields — input validation must prevent injection. Name has length and character constraints. Description has length constraints. |
| Data Privacy & Compliance | No | Role names and descriptions are non-sensitive organizational configuration data, not personal data |
| Sensitive Data Protection | No | No sensitive data involved in role management |
| Audit & Accountability | Yes | All role lifecycle actions (create, edit, deactivate, reactivate, delete) must be auditable with actor attribution. Role changes affect platform access control and are compliance-relevant. |
| Rate Limiting & Abuse Prevention | No | Admin-only operations with low frequency. No abuse vector. |
| Communication Security | No | Role data is non-sensitive. Standard transport security (HTTPS) is sufficient. |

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

- **2026-03-02 -- v1.0 -- Product Lead --** Initial feature elaboration. 5 stories (create custom role, edit role, deactivate role, prevent seed role deletion, list roles). Key decisions: deactivation preserves assignments (resolved epic open question — preserved-but-inactive for safe reversibility), role name uniqueness across all roles, custom role deletion blocked when assignments exist (admin must unassign first), seed/custom type indicator in role list. Security considerations: authorization (admin-only, changes cascade to access control), input validation (free-text name/description), audit (all lifecycle actions). No blocking open questions.
