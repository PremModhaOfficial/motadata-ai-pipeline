# Epic

## Epic Identification

**Epic ID:** EP-FND-02
**Epic Name:** User Management
**PRD Reference:** PRD-FND (Platform Foundation) v1.1

---

## Purpose

This epic delivers the platform's user entity lifecycle — the ability for Platform Admins to create user accounts with profile details and initial credentials, view and edit profiles, assign and manage roles and group memberships, search and filter a user directory, and deactivate users when they leave the organization. It implements PRD capability C2 (User Management): create, view, edit, and deactivate user accounts with soft-delete, maintain user profile information, track user status lifecycle, assign roles and groups to users, and provide a searchable, filterable user directory.

Without this epic, no user records exist for Authentication to validate against, no agents can be assigned to incidents or groups, no assets can have owners, and no end-users can access the support portal. User Management is the identity foundation that every module and every other Foundation epic depends on.

---

## Scope Boundaries

### In Scope

- User account creation with profile details (name, email, phone, avatar) and an admin-set initial password
- Unique email enforcement across all users regardless of status
- User status lifecycle: Active and Deactivated (two-state, one-way in prototype scope)
- View and edit user profile information for active users
- Deactivation of user accounts (soft-delete) with confirmation and prevention of further management actions on deactivated records
- Direct role assignment and removal on a user (consuming roles defined in EP-FND-03)
- Group membership assignment and removal on a user (consuming groups defined in EP-FND-04)
- View a user's current role and group assignments
- Searchable, filterable user directory with pagination
- Welcome email notification triggered on user creation (delivered via EP-FND-06)
- Display of last login timestamp in user profile (data sourced from EP-FND-01)

---

### Out of Scope

- Location and department assignment — owned by EP-FND-05 (Organizational Structure, FE-FND-05.3)
- Authentication, sign-in, session management — owned by EP-FND-01
- Permission resolution — owned by EP-FND-03 (Role & Permission Management); this epic assigns roles, EP-FND-03 resolves effective permissions
- Role CRUD and permission definition — owned by EP-FND-03
- Group CRUD — owned by EP-FND-04 (Group Management); this epic assigns users to existing groups
- User reactivation — out of PRD scope (deactivation is one-way in prototype)
- Self-registration, invitation flows, or signup pages — PRD constraint (admin-provisioned users only)
- SSO / SAML / OAuth / MFA — PRD out of scope
- User avatar storage approach — HOW decision deferred to implementation

---

## Personas & Actors

- **Platform Admin** (primary) — creates user accounts, views and edits profiles, assigns and removes roles and groups, searches the user directory, deactivates users
- **System** — enforces unique email constraint, enforces deactivated-user restrictions (blocks edits and assignment changes), triggers welcome email on user creation

---

## Key Design Decisions

| Decision | Options Considered | Chosen Approach | Rationale |
|---|---|---|---|
| Initial credential provisioning — how a newly created user gets their first password | A) Admin sets an initial password during creation, communicates out-of-band, user can reset via EP-FND-01.2 if needed; B) System sends a "set your password" email leveraging the password reset token flow | A) Admin sets initial password | Simpler for prototype: admin communicates the password out-of-band. Avoids a hard dependency on EP-FND-06 (Email Infrastructure) for the core user creation path. Users can always use password reset (EP-FND-01.2) to change their password. The welcome email (delivered via EP-FND-06 when available) is a notification, not a credential delivery mechanism. |
| Required fields at creation — which profile fields are mandatory vs optional | A) Only email + name required, everything else optional; B) Email + name + at least one role required; C) Email + name required, role assignment deferred to a separate step | B) Email + name + at least one role required | DLF-FND-01 shows role assignment as part of the creation flow. A user without a role has no effective permissions and cannot do anything on the platform. Requiring at least one role at creation ensures every user is functional from the start. Phone and avatar remain optional profile fields. |
| Deactivation behavior — what actions are blocked for deactivated users | A) Only sign-in blocked (handled by EP-FND-01); B) Sign-in blocked + profile edits and role/group assignment changes also blocked; C) Sign-in blocked + edits blocked except a future reactivation action | B) Sign-in blocked + profile edits and assignment changes blocked | INV-2 preserves the record for referential integrity, not ongoing management. Editing a profile or changing assignments for a user who cannot log in has no effect and creates confusion. Blocking all management actions on deactivated users enforces a clean state. If reactivation is added in a future iteration, this restriction can be selectively relaxed. |
| Email uniqueness scope — how strictly email uniqueness is enforced | A) Unique among active users only, allowing email reuse after deactivation; B) Globally unique across all users including deactivated | B) Globally unique across all users | INV-1 states "each email address maps to exactly one user account" with no active/inactive qualifier. Deactivated records are preserved (INV-2), so allowing email reuse would create ambiguity in audit trails, password reset flows, and referential integrity. One email = one user account, permanently. |
| Directory filter dependencies — how the directory handles location/department filters | A) Include location/department filters from day one, requiring EP-FND-05.3 to be complete; B) Ship with status/role/group filters first, add location/department filters when EP-FND-05.3 is complete | B) Ship with available filters, extend when ready | The directory is a shippable slice. Status, role, and group filters are self-contained within EP-FND-02's dependencies. Location and department data comes from EP-FND-05.3. The directory ships with what's available and extends naturally when org assignment is built. |
| Deactivation confirmation — whether deactivation requires explicit confirmation | A) Deactivate immediately on action; B) Require explicit confirmation before deactivation | B) Require explicit confirmation | Deactivation is one-way in prototype scope (no reactivation). An irreversible action should require the admin to explicitly confirm intent to prevent accidental data loss of user access. |

---

## Feature Overview

| Feature ID | Feature Name | Brief Description |
|---|---|---|
| FE-FND-02.1 | User CRUD & Profile | Create users with profile details and initial password (requiring at least one role), view and edit profiles, enforce email uniqueness, deactivate with confirmation, and block actions on deactivated users |
| FE-FND-02.2 | User Role & Group Assignment | Assign and remove roles directly on a user, assign and remove group memberships, view a user's current role and group assignments |
| FE-FND-02.3 | User Directory | Paginated list of all users, search by name or email, filter by status, role, group, location, or department |

---

## Epic-Level User Journeys

### Journey 1: Platform Admin — Create and Set Up a New Agent

*Admin creates a new agent user with profile details and initial credentials, assigns the Agent role and support group memberships, making the user ready to sign in and work.*

**Path:** Create user with profile and initial password (FE-FND-02.1) → Assign Agent role at creation (FE-FND-02.1/FE-FND-02.2) → Assign user to support group(s) (FE-FND-02.2) → [Separately: assign location and department via EP-FND-05.3] → Welcome email sent (EP-FND-06) → Admin communicates initial password → User signs in (EP-FND-01)

**Actor variants:**
- *Create Agent:* Admin creates user with name, email, initial password → assigns Agent role and support group(s) → communicates password out-of-band → agent signs in → agent can be assigned to incidents and interact with the platform per their resolved permissions
- *Create another Admin:* Admin creates user → assigns Admin role → no group assignment needed (admin has broad access) → communicates password → new admin signs in and can manage the platform
- *Create End-User:* Admin creates user → assigns End-User role → group and org assignment optional → communicates password → end-user accesses the support portal (EP-FND-08)

### Journey 2: Platform Admin — Manage Existing Users

*Admin searches the directory, finds a user, reviews their profile and assignments, and makes changes as needed.*

**Path:** Search or filter directory (FE-FND-02.3) → Select user → View profile and assignments (FE-FND-02.1/FE-FND-02.2) → Edit profile or adjust role/group assignments → Changes take effect immediately

**Actor variants:**
- *Edit profile:* Admin finds user in directory → views profile → updates phone number or name → profile saved
- *Change role assignment:* Admin finds user → views current role assignments → adds a new role or removes an existing one → user's effective permissions change immediately (resolved by EP-FND-03)
- *Add to group:* Admin finds user → assigns user to a new support group → user inherits the group's roles additively
- *Remove from group:* Admin finds user → removes user from a group → user loses the roles inherited from that group (unless those roles are also assigned directly or via another group)

### Journey 3: Platform Admin — Deactivate a User

*Admin deactivates a user who has left the organization, preserving their records but preventing all access and management actions.*

**Path:** Find user in directory (FE-FND-02.3) → View user profile (FE-FND-02.1) → Initiate deactivation → Confirm deactivation (FE-FND-02.1) → [Force logout active sessions via EP-FND-01] → User record preserved but locked

**Actor variants:**
- *Standard offboarding:* Admin deactivates user → confirms the action → active sessions invalidated (admin force-logouts via EP-FND-01) → user cannot sign in → role/group assignments retained but frozen → historical references in incidents and assets remain valid
- *Attempt to manage deactivated user:* Admin finds deactivated user in directory (visible with deactivated status) → views profile (read-only) → edit and assignment actions are blocked → admin sees the user is deactivated and cannot be modified

### Journey 4: System — Enforce Email Uniqueness

*System prevents creation of a user account with an email that already exists in the platform, whether the existing account is active or deactivated.*

**Path:** Admin submits new user form (FE-FND-02.1) → System checks email against all existing users → Duplicate found → Creation rejected with clear error identifying the conflict → Admin corrects the email or locates the existing user in the directory

---

## Success Criteria

- Platform Admins can create users with name, email, initial password, and at least one role assignment
- Each user email is globally unique — no duplicates are permitted regardless of user status (active or deactivated)
- Platform Admins can view and edit profile information for active users
- Platform Admins can assign and remove roles and group memberships for active users
- Deactivated users are preserved in the system but locked — no profile edits, no assignment changes, no sign-in
- Deactivation requires explicit confirmation and is one-way in prototype scope
- The user directory provides paginated browsing, name/email search, and filtering by status, role, and group
- Directory filtering extends to include location and department when org assignment (EP-FND-05.3) is available
- User creation triggers a welcome email notification via the email infrastructure
- User profiles display last login timestamp sourced from authentication data
- All downstream modules (Authentication, Incident, Asset) can resolve user identity from Foundation user records

---

## Dependencies & Constraints

**Dependencies:**

| Dependency | What this epic needs | Blocking |
|---|---|---|
| EP-FND-03 (Role & Permission Management) | Seed roles (Admin, Agent, End-User) must exist so users can be created with at least one role assigned | Yes — user creation requires at least one role |
| EP-FND-04 (Group Management) | Groups must exist before users can be assigned to group memberships | No — user creation does not require group assignment; groups can be assigned after both epics are built |
| EP-FND-06 (Email Infrastructure) | SMTP configuration and template rendering for welcome email notification | No — welcome email is a notification enhancement; user creation succeeds without it |

**Constraints:**

- Admin-provisioned users only — no self-registration, invitation flows, or signup pages (PRD constraint)
- Single-tenant prototype — no multi-tenant user isolation
- Soft-delete only — users are never hard-deleted (INV-2)
- One-way deactivation — no reactivation workflow in prototype scope (PRD out of scope)
- At least one role required at creation — no "roleless" users exist on the platform
- Email uniqueness is global and permanent — deactivated user emails cannot be reused

**Downstream consumers (not blocking this epic, but depend on it):**
- EP-FND-01 (Authentication) — needs user records with credentials to authenticate against
- EP-FND-05 (Organizational Structure, FE-FND-05.3) — assigns location and department to users created here
- EP-FND-08 (Support Portal) — End-User persona accesses the portal
- Incident Management — needs users for incident assignment, requester identification
- Asset Management — needs users for asset ownership

---

## Open Questions (Design Gate)

**Blocking (must resolve before feature elaboration):**
- None. All structural decisions have been resolved.

**Non-blocking (can resolve during feature elaboration):**
- What are the maximum avatar file size and accepted formats? (Detail-level constraint for the upload story in FE-FND-02.1)
- Should the welcome email include the user's assigned role and any next steps? (Template content decision, resolved during FE-FND-02.1 story elaboration in coordination with EP-FND-06 template design)
- Should the user directory default sort order be by name, creation date, or last login? (UX detail for FE-FND-02.3 story elaboration)
- What happens if the welcome email fails to send — should user creation still succeed? (Recommended yes — email is a notification, not a gating dependency; resolve during story elaboration)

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

- **2026-03-01 -- v1.0 -- Product Lead --** Initial epic elaboration. 3 features (User CRUD & Profile, User Role & Group Assignment, User Directory), 13 stories. Key decisions: admin sets initial password at creation (simpler for prototype, avoids email dependency for core creation path), email + name + at least one role required at creation (ensures every user is functional), deactivated users fully locked (no profile edits or assignment changes), globally unique email enforcement regardless of user status (INV-1 + INV-2), directory ships with status/role/group filters and extends to location/department when EP-FND-05.3 is ready, deactivation requires explicit confirmation (one-way action). 4 user journeys (create and set up agent, manage existing users, deactivate a user, enforce email uniqueness). User creation triggers welcome email via EP-FND-06 (non-blocking). User profile displays last login timestamp from EP-FND-01. Dependencies on Role & Permission Management (blocking — seed roles needed), Group Management (non-blocking), and Email Infrastructure (non-blocking). No blocking open questions. 10/10 quality checklist passed.
