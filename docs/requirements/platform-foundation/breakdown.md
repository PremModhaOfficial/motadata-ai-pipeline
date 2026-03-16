# Epic → Feature → User Story Breakdown

**Parent PRD:** PRD-FND (Platform Foundation)
**Purpose:** Validate the full decomposition hierarchy before creating individual documents.
**Status:** Draft — Pending Review

---

## Capability-to-Epic Mapping

| PRD Capability | Epic(s) | Rationale |
|---|---|---|
| C1: Authentication | EP-FND-01: Authentication & Session Management | Single epic — same actors (all users), tightly coupled behaviors (login, sessions, password reset), one lifecycle |
| C2: User Management | EP-FND-02: User Management | Single epic — Admin is primary actor, User entity lifecycle, CRUD + profile + assignments |
| C3: Role & Permission Management | EP-FND-03: Role & Permission Management | Single epic — seed roles, custom roles, ABAC permissions, permission resolution all tightly coupled |
| C4: Group Management | EP-FND-04: Group Management | Single epic — flat groups, role assignment, user membership, exposed as assignment targets |
| C5: Organizational Structure | EP-FND-05: Organizational Structure | Single epic — Location + Department hierarchies follow same pattern, same actor, used together for ABAC scoping |
| C6: Email Infrastructure | EP-FND-06: Email Infrastructure | Single epic — SMTP config, template CRUD, rendering, sending. Admin configures, system executes |
| C7: Account & Branding | EP-FND-07: Account & Branding | Single epic — small scope but distinct capability consumed by email templates and portal |
| C8: Support Portal | EP-FND-08: Support Portal | Single epic — End-User is primary actor, distinct from admin-facing epics, presentation layer over Incident/Asset data |

**Design principles applied:**
- Capability-based epics only — each epic maps to a PRD capability, not a UI surface or component
- Message trigger ownership — password reset email lives in EP-FND-01 (owns the triggering event); notification sending infrastructure lives in EP-FND-06
- Seed data over admin dependency — seed roles (Admin, Agent, End-User) in EP-FND-03 remove hard dependency on role CRUD before users can be created
- Cross-cutting security/compliance — security behaviors (password hashing, session protection, SMTP credential storage) embedded within each relevant epic, no standalone security epic

---

## EP-FND-01: Authentication & Session Management

**PRD Capability:** C1 (Authentication)
**Outcome:** All users can securely sign in, maintain sessions, and reset passwords.

### FE-FND-01.1: Sign-In & Session Management

*Core authentication flow — login, session validation, expiry, logout, and deactivated user denial.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-01.1.01 | Sign in with email and password | All Users |
| US-FND-01.1.02 | Reject sign-in for invalid credentials | System |
| US-FND-01.1.03 | Reject sign-in for deactivated user account | System |
| US-FND-01.1.04 | Maintain authenticated session across requests | System |
| US-FND-01.1.05 | Expire session after inactivity timeout | System |
| US-FND-01.1.06 | Sign out and invalidate current session | All Users |
| US-FND-01.1.07 | Force logout of a user's active sessions | Platform Admin |

### FE-FND-01.2: Password Reset

*Email-based password reset flow — request link, validate token, set new password.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-01.2.01 | Request password reset link via email | All Users |
| US-FND-01.2.02 | Validate reset token and set new password | All Users |
| US-FND-01.2.03 | Reject expired or already-used reset token | System |
| US-FND-01.2.04 | Send password reset email via email infrastructure | System |

---

## EP-FND-02: User Management

**PRD Capability:** C2 (User Management)
**Outcome:** Platform Admin can create, manage, and deactivate users with profile details and role/group assignments.

### FE-FND-02.1: User CRUD & Profile

*Create, view, edit, and deactivate user accounts with profile information.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-02.1.01 | Create a new user with profile details | Platform Admin |
| US-FND-02.1.02 | Enforce unique email address per user account | System |
| US-FND-02.1.03 | View user profile details | Platform Admin |
| US-FND-02.1.04 | Edit user profile information | Platform Admin |
| US-FND-02.1.05 | Deactivate a user account (soft-delete) | Platform Admin |
| US-FND-02.1.06 | Prevent actions on deactivated user accounts | System |

### FE-FND-02.2: User Role & Group Assignment

*Assign and manage roles and group memberships for a user.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-02.2.01 | Assign roles directly to a user | Platform Admin |
| US-FND-02.2.02 | Assign a user to one or more groups | Platform Admin |
| US-FND-02.2.03 | Remove role or group assignment from a user | Platform Admin |
| US-FND-02.2.04 | View a user's current role and group assignments | Platform Admin |

### FE-FND-02.3: User Directory

*Searchable, filterable list of all users.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-02.3.01 | List all users with pagination | Platform Admin |
| US-FND-02.3.02 | Search users by name or email | Platform Admin |
| US-FND-02.3.03 | Filter users by status, role, group, location, or department | Platform Admin |

---

## EP-FND-03: Role & Permission Management

**PRD Capability:** C3 (Role & Permission Management)
**Outcome:** ABAC permission model with seed roles, custom roles, and effective permission resolution across direct and group-inherited roles.

### FE-FND-03.0: Seed Roles & Default Permissions

*Bootstrap — seed Admin, Agent, End-User roles with initial permission sets on platform initialization.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-03.0.01 | Seed Admin, Agent, and End-User roles on platform initialization | System |
| US-FND-03.0.02 | Assign default permissions to each seed role | System |

### FE-FND-03.1: Role CRUD

*Create, edit, deactivate custom roles; protect seed roles from deletion.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-03.1.01 | Create a custom role with name and description | Platform Admin |
| US-FND-03.1.02 | Edit a role's name and description | Platform Admin |
| US-FND-03.1.03 | Deactivate a role | Platform Admin |
| US-FND-03.1.04 | Prevent deletion of seed roles (allow deactivation only) | System |
| US-FND-03.1.05 | List all roles with status | Platform Admin |

### FE-FND-03.2: Permission Definition & Assignment

*Define entity-action-scope permissions and assign them to roles.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-03.2.01 | Define permissions as entity-action pairs with scope level | Platform Admin |
| US-FND-03.2.02 | Assign permissions to a role | Platform Admin |
| US-FND-03.2.03 | Remove permissions from a role | Platform Admin |
| US-FND-03.2.04 | View a role's assigned permissions | Platform Admin |

### FE-FND-03.3: Permission Resolution

*Resolve a user's effective permissions by unioning direct roles and group-inherited roles with scope evaluation.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-03.3.01 | Resolve effective permissions from a user's directly assigned roles | System |
| US-FND-03.3.02 | Include group-inherited roles in permission resolution | System |
| US-FND-03.3.03 | Evaluate scope level against requested entity and user context | System |
| US-FND-03.3.04 | Deny all access for deactivated users without further evaluation | System |

---

## EP-FND-04: Group Management

**PRD Capability:** C4 (Group Management)
**Outcome:** Flat groups with role inheritance and user membership, exposed as assignment targets for downstream modules.

### FE-FND-04.1: Group CRUD

*Create, view, edit, delete flat groups.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-04.1.01 | Create a new group with name and description | Platform Admin |
| US-FND-04.1.02 | View group details | Platform Admin |
| US-FND-04.1.03 | Edit group name and description | Platform Admin |
| US-FND-04.1.04 | Delete a group | Platform Admin |
| US-FND-04.1.05 | List all groups with member count | Platform Admin |

### FE-FND-04.2: Group Roles & Membership

*Assign roles to groups and manage user membership.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-04.2.01 | Assign roles to a group | Platform Admin |
| US-FND-04.2.02 | Remove roles from a group | Platform Admin |
| US-FND-04.2.03 | Add users to a group | Platform Admin |
| US-FND-04.2.04 | Remove users from a group | Platform Admin |
| US-FND-04.2.05 | View a group's assigned roles and members | Platform Admin |

---

## EP-FND-05: Organizational Structure

**PRD Capability:** C5 (Organizational Structure)
**Outcome:** Hierarchical location and department trees with user assignment, exposed for ABAC scoping and downstream module filtering.

### FE-FND-05.1: Location Hierarchy

*CRUD for locations with parent-child tree structure and navigation.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-05.1.01 | Create a location with optional parent | Platform Admin |
| US-FND-05.1.02 | Edit a location's name or parent | Platform Admin |
| US-FND-05.1.03 | Delete a location (prevent if users are assigned) | Platform Admin |
| US-FND-05.1.04 | View location hierarchy as a tree | Platform Admin |
| US-FND-05.1.05 | List locations with parent path | Platform Admin |

### FE-FND-05.2: Department Hierarchy

*CRUD for departments with parent-child tree structure and navigation.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-05.2.01 | Create a department with optional parent | Platform Admin |
| US-FND-05.2.02 | Edit a department's name or parent | Platform Admin |
| US-FND-05.2.03 | Delete a department (prevent if users are assigned) | Platform Admin |
| US-FND-05.2.04 | View department hierarchy as a tree | Platform Admin |
| US-FND-05.2.05 | List departments with parent path | Platform Admin |

### FE-FND-05.3: User Org Assignment

*Assign primary location and department to a user.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-05.3.01 | Assign a primary location to a user | Platform Admin |
| US-FND-05.3.02 | Assign a primary department to a user | Platform Admin |
| US-FND-05.3.03 | Change a user's primary location or department | Platform Admin |

---

## EP-FND-06: Email Infrastructure

**PRD Capability:** C6 (Email Infrastructure)
**Outcome:** Working SMTP configuration, template management with merge fields, and notification rendering/delivery on behalf of downstream modules.

### FE-FND-06.1: SMTP Configuration

*Configure and verify SMTP email provider connection.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-06.1.01 | Configure SMTP connection settings (server, port, credentials, sender) | Platform Admin |
| US-FND-06.1.02 | Send test email to verify SMTP configuration | Platform Admin |
| US-FND-06.1.03 | Update SMTP configuration | Platform Admin |
| US-FND-06.1.04 | Mask SMTP credentials in configuration view | System |

### FE-FND-06.2: Email Template Management

*CRUD for notification templates with categories, merge fields, and enable/disable.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-06.2.01 | Create a notification template with subject, body, and merge-field placeholders | Platform Admin |
| US-FND-06.2.02 | Edit an existing notification template | Platform Admin |
| US-FND-06.2.03 | Delete a notification template | Platform Admin |
| US-FND-06.2.04 | Categorize templates by type (account, incident, asset) | Platform Admin |
| US-FND-06.2.05 | Enable or disable an individual template | Platform Admin |
| US-FND-06.2.06 | List and filter templates by category and status | Platform Admin |

### FE-FND-06.3: Email Rendering & Delivery

*Accept notification requests, resolve templates, bind data, render, and send via SMTP.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-06.3.01 | Accept notification request with event type and runtime data | System |
| US-FND-06.3.02 | Resolve the appropriate template for a given event type | System |
| US-FND-06.3.03 | Bind runtime data to template merge-field placeholders | System |
| US-FND-06.3.04 | Render and send email via configured SMTP | System |
| US-FND-06.3.05 | Suppress email delivery when target template is disabled | System |

---

## EP-FND-07: Account & Branding

**PRD Capability:** C7 (Account & Branding)
**Outcome:** Account identity, branding, and locale defaults configured and exposed for email templates, portal, and UI consumption.

### FE-FND-07.1: Account Identity & Branding

*Configure account name, logo, and primary brand color.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-07.1.01 | Configure account name | Platform Admin |
| US-FND-07.1.02 | Upload account logo | Platform Admin |
| US-FND-07.1.03 | Set primary brand color | Platform Admin |
| US-FND-07.1.04 | View current account branding settings | Platform Admin |

### FE-FND-07.2: Account Locale & Defaults

*Set account-wide timezone and date format preferences.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-07.2.01 | Set account-wide timezone | Platform Admin |
| US-FND-07.2.02 | Set account-wide date format | Platform Admin |
| US-FND-07.2.03 | Apply locale defaults across platform displays | System |
| US-FND-07.2.04 | Detect admin's locale and pre-fill timezone and date format as defaults | System |

---

## EP-FND-08: Support Portal

**PRD Capability:** C8 (Support Portal — Requester Experience)
**Outcome:** End-users have a dedicated, branded self-service portal to submit incidents, track status, view assets, and interact with agents.

### FE-FND-08.1: Portal Shell & Branding

*Requester login, branded layout, navigation between portal views, and admin-configurable announcements.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-08.1.01 | Access portal with requester-scoped login | End-User |
| US-FND-08.1.02 | Display branded portal layout with account logo and colors | System |
| US-FND-08.1.03 | Navigate between portal views (dashboard, my incidents, my assets) | End-User |
| US-FND-08.1.04 | View admin-configured announcement banner | End-User |
| US-FND-08.1.05 | Configure portal announcement content | Platform Admin |

### FE-FND-08.2: Requester Incident Experience

*Submit incidents, view own incidents, view incident detail with limited fields, and add public replies.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-08.2.01 | Submit a new incident via simplified form | End-User |
| US-FND-08.2.02 | View list of own incidents with status filter and search | End-User |
| US-FND-08.2.03 | View incident detail with limited fields (status, SLA info, conversation) | End-User |
| US-FND-08.2.04 | Add a public reply to an incident conversation | End-User |
| US-FND-08.2.05 | Restrict incident visibility to requester's own incidents only | System |

### FE-FND-08.3: Requester Asset Experience

*View assigned assets and asset detail with limited fields.*

| Story ID | User Story | Actor |
|---|---|---|
| US-FND-08.3.01 | View list of assets assigned to me | End-User |
| US-FND-08.3.02 | View asset detail with limited fields (specs, linked incidents) | End-User |
| US-FND-08.3.03 | Restrict asset visibility to assets assigned to the requester only | System |

---

## Dependency Graph

```
EP-FND-07 (Account & Branding) ─────────────────────────────────────┐
EP-FND-03 (Role & Permission) ──┬──→ EP-FND-04 (Group Mgmt) ──┐    │
EP-FND-05 (Org Structure) ──────┤                              │    │
                                 └──→ EP-FND-02 (User Mgmt) ←──┘    │
                                           │                        │
                                           ↓                        │
                                 EP-FND-01 (Authentication)         │
                                           │                        │
                                           ↓                        │
                                 EP-FND-06 (Email Infra) ←──────────┘
                                           │
                                           ↓
                                 EP-FND-08 (Support Portal)
                                           │
                                           ↓
                                 Incident & Asset modules (lateral)
```

## Recommended Build Order

**Phase A — Bootstrap (no dependencies, parallel):**
1. EP-FND-07: Account & Branding
2. EP-FND-03: Role & Permission Management (FE-FND-03.0 seed first)
3. EP-FND-05: Organizational Structure (FE-FND-05.1 + FE-FND-05.2)

**Phase B — Core Identity (depends on Phase A):**
4. EP-FND-04: Group Management
5. EP-FND-02: User Management
6. EP-FND-05: Org Structure (FE-FND-05.3 user org assignment)

**Phase C — Auth & Email (depends on Phase B):**
7. EP-FND-06: Email Infrastructure
8. EP-FND-01: Authentication & Session Management

**Phase D — Portal (depends on Phase C + downstream modules):**
9. EP-FND-08: Support Portal
