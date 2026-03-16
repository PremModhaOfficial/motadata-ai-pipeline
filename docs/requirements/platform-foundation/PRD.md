# PRD: Platform Foundation

**PRD ID:** PRD-FND
**Version:** v1.1
**Owner:** Product Lead
**Status:** Draft
**Last Updated:** 2026-03-16

---

## 1. Executive Summary

Platform Foundation provides the shared identity, access control, organizational structure, and email infrastructure that the multi-tenant ITSM platform depends on. It authenticates users, resolves role-based permissions with attribute-based scoping, maintains hierarchical location and department structures, and delivers templated email notifications on behalf of downstream modules. Multi-tenancy is enforced via database-per-tenant isolation — each tenant receives a dedicated PostgreSQL database, with connection routing handled at the application layer via tenant context from JWT tokens. Without Foundation, each module would need to invent its own identity model, permission scheme, and notification plumbing.

---

## 2. Problem Statement

Every ITSM module — Incident, Asset, Discovery — requires authenticated users, role-based access control, and organizational context (who, where, which team). Without a shared foundation layer, each module would independently build its own identity model, permission logic, and org structure, leading to duplication, inconsistency, and brittle cross-module integration.

Email is a cross-cutting infrastructure need. Password resets, SLA breach notifications, incident status updates, discovery alerts, and watcher notifications all depend on a configured SMTP connection with customizable templates. No module should own email delivery independently.

**Why now:** This is the first module in the prototype. Nothing else can be built or validated — no incident can be assigned, no asset can be scoped, no notification can be sent — until identity, permissions, org structure, and email infrastructure exist.

Beyond infrastructure, end-users (requesters) need a dedicated, simplified interface to raise incidents, track their status, and view assigned assets — without navigating the full agent/admin experience. Without a self-service portal, requesters depend entirely on agents to report issues and check status, increasing agent workload and reducing requester autonomy.

**Who is impacted if unsolved:** Platform Admins cannot configure the system. Agents cannot be assigned to groups or incidents. End-Users have no self-service channel to report issues or view their assets. Incident and Asset modules cannot enforce visibility, assignment, or notifications.

---

## 3. Goals & Success Metrics

**G1: Unblock downstream modules with a complete identity and org foundation**
Every downstream module (Incident, Asset) can authenticate users, resolve permissions, query org structure, and send templated emails without building its own infrastructure.

| Metric | Target | Measurement |
|---|---|---|
| Downstream module integration readiness | 100% of Incident and Asset module interface expectations satisfied | Checklist of interface expectations from Incident and Asset PRDs |

**G2: Validate external service integration via working email pipeline**
The prototype demonstrates end-to-end email delivery — from SMTP configuration through template rendering to actual delivery — proving the platform can integrate with external services.

| Metric | Target | Measurement |
|---|---|---|
| Email delivery success | Templated emails delivered via configured SMTP | Test email + at least one notification scenario sends successfully |

**G3: Establish permission model that scales across modules**
The ABAC-style permission model (entity + action + scope) is defined once in Foundation and consumed by all modules for visibility and action control.

| Metric | Target | Measurement |
|---|---|---|
| Permission model reuse | Incident and Asset modules enforce permissions using Foundation's model without local overrides | No module-specific permission logic outside Foundation's ABAC framework |

**G4: Provide hierarchical org structure for scoping**
Location and Department hierarchies enable scoping in Incident (visibility, assignment) and Asset (ownership, location tracking) without those modules managing org data.

| Metric | Target | Measurement |
|---|---|---|
| Org structure consumption | Both downstream modules use Foundation's location/department hierarchies for scoping | Incident and Asset scoping filters resolve against Foundation org data |

**G5: Provide hard multi-tenant data isolation**
Each tenant operates in complete isolation with a dedicated database. No data leakage between tenants is possible at the database level.

| Metric | Target | Measurement |
|---|---|---|
| Tenant isolation | Zero cross-tenant data access at database level | Tenant A connection cannot access Tenant B database; verified via integration tests |

---

## 4. Scope (In / Out)

### In Scope

- **Password-based authentication** — Email + password sign-in, session management, password reset via email
- **User management** — User CRUD with soft-delete, profiles, role/group assignment, search and filter
- **Role & permission management** — Custom roles, seed roles, ABAC-style permissions with four scope levels
- **Group management** — Flat groups with role inheritance, user membership, exposed as assignment targets
- **Organizational structure** — Hierarchical locations and departments with user assignment
- **Email infrastructure** — SMTP configuration, test email, template CRUD, template rendering, and actual email sending on behalf of downstream modules
- **Account & branding** — Account name, logo, primary color, timezone, date format defaults
- **Multi-tenant operation** — Database-per-tenant isolation. Each tenant gets a separate PostgreSQL database. Connection routing at application layer via tenant context from JWT. No tenant_id columns needed in tables. Tenant provisioning and coordinated migrations across all tenant databases

### Out of Scope

- SSO / SAML / OAuth / MFA — prototype uses password-only authentication
- Role hierarchy or inheritance chain — roles are flat and equal in precedence
- Group hierarchy — groups are flat
- **Support Portal (C8)** — Descoped from Platform Foundation, deferred to module delivery phase
- Invitation flow or self-service user signup — Platform Admin creates all users
- Full theme engine or multi-brand support — basic branding only
- Rich WYSIWYG email editor — templates use simple merge-field placeholder syntax
- General-purpose audit trail service — Foundation tracks user status changes; modules own their own audit (e.g., Incident owns its audit trail)
- User reactivation workflow — deactivation is one-way in prototype scope

---

## 5. Personas & Actors

**Primary Personas**

- **Platform Admin** — Configures account settings, manages users/roles/groups, sets up organizational structure, configures email provider and templates, manages portal announcements
- **Agent (ITSM staff)** — Logs in, belongs to one or more groups, assigned to a location and department, subject to ABAC permission enforcement
- **End-User (Requester)** — Subject to ABAC permission enforcement with End-User role permissions; support portal deferred to module delivery phase

**System Actors**

- **Email Service** — External SMTP provider that receives and delivers outbound emails
- **Session Manager** — Internal actor that issues, validates, and expires authentication sessions

---

## 6. High-Level Capabilities & Responsibilities

**C1: Authentication**

- Authenticate users via email and password credentials
- Issue and validate user sessions upon successful authentication
- Enforce session expiry and support forced logout
- Enable password reset via emailed link (depends on C6)
- Deny access for deactivated users

**C2: User Management**

- Create, view, edit, and deactivate user accounts (soft-delete only)
- Maintain user profile information (name, email, phone, avatar)
- Track user status lifecycle (Active, Deactivated)
- Assign roles directly to a user and assign users to groups
- Provide searchable, filterable user directory

**C3: Role & Permission Management**

- Create, edit, and deactivate custom roles with name and description
- Provide editable seed roles (Admin, Agent, End-User) that cannot be deleted, only deactivated
- Define permissions as entity-action pairs combined with a scope level (Assigned to Me, Assigned to My Group, Assigned to My Department, All)
- Resolve a user's effective permissions as the union of all directly assigned roles plus all roles inherited from group memberships (additive, no deny)
- Expose permission resolution for consumption by downstream modules

**C4: Group Management**

- Create, view, edit, and delete flat groups (no hierarchy)
- Assign roles to groups (members inherit group roles additively)
- Manage user membership in groups (users may belong to multiple groups)
- Expose groups as assignment targets for downstream modules

**C5: Organizational Structure**

- Manage Location as a parent-child hierarchy (CRUD, tree navigation, display)
- Manage Department as a parent-child hierarchy (CRUD, tree navigation, display)
- Assign each user a primary location and a primary department
- Expose location and department data for ABAC scope resolution and downstream module filtering

**C6: Email Infrastructure**

- Configure SMTP / email provider connection (server, port, credentials, sender address)
- Verify email configuration via test email delivery
- Create, view, edit, and delete notification templates with merge-field placeholders
- Categorize templates (account, incident, asset) and enable/disable individually
- Accept notification requests from downstream modules (event type + runtime data), resolve the appropriate template, bind data, render, and send
- Suppress email delivery when the target template is disabled

**C7: Account & Branding**

- Configure account identity (name, logo upload, primary color)
- Set account-wide defaults for timezone and date format
- Expose branding data for email template rendering, portal, and UI consumption

**C8: Support Portal (Requester Experience)** — *DESCOPED from Platform Foundation, deferred to module delivery phase*

---

## 7. Domain Lifecycle Flows (Tier 2)

### DLF-FND-01: User Lifecycle

A user's journey from creation through active participation to eventual deactivation.

**Key Phases:** Creation → Activation → Active Use → Deactivation
**Tier 1 Dependencies:** Every Tier 1 flow depends on an active, authenticated user
**Success Metric:** Contributes to G1 — Incident and Asset require resolved user identity

**Actor Variants:**
- **Platform Admin creates Agent:** Admin creates user → assigns Agent role + group(s) + location + department → user receives password or resets via email → user logs in → active
- **Platform Admin creates End-User:** Admin creates user → assigns End-User role → location + department optional → user receives password or resets via email → user logs in → active
- **Deactivation path:** Admin deactivates user → sessions invalidated → user cannot log in → record preserved → role/group assignments retained but inactive

### DLF-FND-02: Permission Resolution

How the platform resolves a user's effective permissions when an access decision is needed.

**Key Phases:** Request → Identity Resolution → Role Collection → Permission Union → Scope Evaluation → Access Decision
**Tier 1 Dependencies:** Incident assignment/visibility, Asset ownership/scoping — every access-controlled action triggers this flow
**Success Metric:** Contributes to G3 — consistent enforcement across modules

**Actor Variants:**
- **User with direct roles only:** Collect directly assigned roles → union permissions → evaluate scope against requested entity → grant/deny
- **User with group-inherited roles:** Collect direct roles + roles from all groups → union all permissions → evaluate scope → grant/deny
- **Deactivated user:** Identity resolution fails → access denied (no further evaluation)

### DLF-FND-03: Email Delivery

The journey of a notification from trigger event through template rendering to actual delivery.

**Key Phases:** Event Trigger → Template Resolution → Data Binding → Rendering → SMTP Delivery → Delivery Confirmation/Failure
**Tier 1 Dependencies:** Incident SLA breach notifications, escalation notifications, watcher notifications, Asset discovery alerts, password reset
**Success Metric:** Contributes to G2 — proves end-to-end email pipeline with external service

**Actor Variants:**
- **Account event (password reset):** Auth capability triggers → Foundation resolves account-category template → binds user data + reset link → renders → sends
- **Downstream module event (SLA breach):** Incident module provides event type + runtime data → Foundation resolves incident-category template → binds incident + user + SLA data → renders → sends
- **Template disabled:** Event trigger → template resolution → template is disabled → email suppressed (no send, no error)

### DLF-FND-04: Tenant Provisioning

A new tenant's journey from onboarding through database provisioning to active use.

**Key Phases:** Tenant Registration → Database Creation → Schema Migration → Seed Data → Connection Pool Registration → Active
**Tier 1 Dependencies:** All service operations depend on a provisioned tenant database
**Success Metric:** Contributes to G5 — zero cross-tenant data access at database level

**Actor Variants:**
- **New tenant onboarding:** Admin registers tenant → system creates dedicated PostgreSQL database → runs all migrations → seeds default data (roles, permissions) → registers connection in pool → tenant active
- **Migration rollout:** New migration created → applied to ALL tenant databases in coordinated sequence → verified per-tenant → rollback on failure

---

## 8. Product-Level Decisions & Invariants

**INV-1: Single identity per email**
Each email address maps to exactly one user account within the platform. No duplicate email registrations.

**INV-2: Soft-delete only for users**
Users are never hard-deleted. Deactivation removes access but preserves the record for audit trail integrity and referential consistency across Incident and Asset modules.

**INV-3: Additive permission resolution, no deny**
A user's effective permissions are the union of all directly assigned roles plus all roles inherited from every group the user belongs to. There is no deny or override mechanism — permissions only add, never subtract.

**INV-4: Roles and groups are flat**
No hierarchy among roles. No hierarchy among groups. All roles carry equal precedence. A user's group memberships are independent of each other.

**INV-5: Single primary location and department per user**
Each user has exactly one primary location and one primary department. These are used for ABAC scope resolution and downstream module scoping.

**INV-6: Permission scope levels are fixed**
The four ABAC scope levels — Assigned to Me, Assigned to My Group, Assigned to My Department, All — are platform-defined constants. Modules consume these scopes; they do not define new ones.

**INV-7: Email templates use merge-field placeholder syntax**
All notification templates use a simple `{{entity.field}}` placeholder syntax. No conditional logic, loops, or nested templates. Templates are rendered at send time with runtime data.

**INV-8: Seed roles are protected from deletion**
The predefined seed roles (Admin, Agent, End-User) can be renamed and have their permissions modified, but cannot be deleted — only deactivated. This ensures the platform always retains its foundational role definitions.

**INV-9: Foundation owns notification rendering and delivery**
Downstream modules do not send emails directly. They provide an event type and runtime data to Foundation, which resolves the appropriate template, binds data, renders, and delivers. This centralizes email logic and template management.

**INV-10: Database-per-tenant isolation is absolute**
Each tenant has a dedicated PostgreSQL database. No shared tables, no tenant_id columns, no row-level security. Cross-tenant data access is impossible at the database level — connections are routed to the correct tenant database at the application layer via JWT tenant context.

**INV-11: Tenant provisioning is atomic**
Creating a new tenant provisions a complete database with all migrations applied and seed data loaded. If any step fails, the entire provisioning is rolled back. Partial tenant databases must never exist.

---

## 9. Module Interfaces

**Upstream Dependencies (this module relies on):**

None. Core Foundation capabilities (C1–C7) have no upstream dependencies. C8 (Support Portal) has been descoped from Platform Foundation.

**Downstream Consumers (modules that rely on this module):**

| Module | What it needs from this module |
|---|---|
| Incident Management | Authenticated users; ABAC permission resolution for incident assignment and visibility; groups as assignment targets; location and department for scoping; notification sending for SLA breach, escalation, status change, and watcher notifications |
| Asset Management | Authenticated users; user identity for asset ownership; location and department for asset scoping; notification sending for discovery alerts |

---

## 10. Quality Expectations

**Performance**
- Authentication and session validation should feel instantaneous to users during normal operation
- Permission resolution should not introduce perceptible delay when loading incident or asset views
- Support portal pages should load responsively for requesters — incident lists, asset lists, and detail views should not feel sluggish

**Reliability & Availability**
- Authentication and permission resolution must be available whenever any module is in use — these are blocking dependencies
- Email delivery should be reliable but tolerant of transient SMTP failures (queue or retry, do not block the triggering action)

**Security**
- Passwords must be stored securely (never in plaintext)
- Session tokens must be resistant to hijacking and replay
- Password reset links must be time-limited and single-use
- SMTP credentials must be stored securely and never exposed in API responses or logs

**Compliance**
- User deactivation (soft-delete) preserves records for audit trail requirements
- All permission decisions must be deterministic and reproducible given the same role/group state

**Scalability**
- The permission model should support additional entity types as new modules are added without structural changes to the ABAC framework
- Template categories should accommodate new modules (beyond Incident and Asset) without changes to the email infrastructure

---

## 11. Constraints & Assumptions

### Constraints

- **Database-per-tenant multi-tenancy:** Each tenant gets a separate PostgreSQL database. Connection routing at application layer. Coordinated migrations across all tenant databases required.
- **Password-only authentication:** No SSO, SAML, OAuth, or MFA. Authentication is email + password only.
- **Admin-provisioned users only:** No self-registration, invitation flows, or signup pages. Platform Admin creates all user accounts.
- **Simple template syntax:** Email templates use `{{entity.field}}` merge fields only. No conditionals, loops, or nested templates.

### Assumptions (Treat as Risks Until Validated)

- **A1:** An external SMTP service (e.g., SendGrid, AWS SES, or similar) will be available and accessible from the prototype environment for email delivery validation.
- **A2:** The additive-only permission model (no deny) will be sufficient for Incident and Asset module access control needs. If deny rules are needed, the ABAC model requires structural expansion.
- **A3:** Four scope levels (Me, My Group, My Department, All) will cover the scoping needs of downstream modules. If finer-grained scoping is needed (e.g., "My Location"), the scope model requires extension.
- **A4:** A flat group model (no hierarchy) will be sufficient for Incident assignment routing. If group-of-groups is needed, the group model requires restructuring.

---

## 12. Risks & Open Decisions

### Key Risks

| Risk | Impact | Mitigation |
|---|---|---|
| ABAC model insufficient for Incident/Asset needs | Modules build workarounds, undermining unified permission model (G3) | Validate permission scenarios against Incident and Asset PRDs during breakdown |
| SMTP service unavailable in prototype environment | Cannot validate email pipeline (G2) | Identify SMTP provider early; have fallback to log-based email capture for development |
| Seed role modifications cause unintended access gaps | Admin accidentally removes critical permissions from a seed role | Seed roles cannot be deleted (only deactivated); document default permissions clearly |
| Tenant database proliferation overwhelms infrastructure | Too many tenants = too many databases for connection pooling | PgBouncer per-tenant pooling, connection limits, lazy pool initialization |

### Open Decisions

**Structural (must resolve before breakdown):**

No remaining structural decisions — the email trigger model (Option A: Foundation owns rendering and delivery) has been resolved.

**Deferrable (can resolve during epic/feature elaboration):**

| Decision | Options | When to Resolve |
|---|---|---|
| Password reset token expiry duration | 1 hour, 24 hours, configurable by admin | Authentication epic elaboration |
| Session token implementation strategy | JWT with expiry, opaque token with server-side lookup | Authentication epic elaboration (HOW decision) |
| ABAC entity registration mechanism | Hardcoded entity list, dynamic entity registry | Role & Permission epic — affects how Incident/Asset register their permission entities |
| Default merge fields available per template category | Fixed set per category, extensible by admin | Email Infrastructure epic elaboration |
| User avatar storage approach | File upload to local storage, external URL reference | User Management epic elaboration (HOW decision) |
| Portal announcement content model | Plain text only, simple markdown, HTML snippet | Support Portal epic elaboration |
| Portal dashboard layout | Incident-focused (My Incidents prominent), balanced (incidents + assets equal), activity-feed style | Support Portal epic elaboration |

---

## 13. Notes & Context

- Platform Foundation is the first module in the AI pipeline prototype. Its PRD validates the DEFINE phase of the sage-pm pipeline (IDE → PRD → PMG Artifacts → Dev Code → QA).
- The three PRD idea documents (`poc/foundation_idea.md`, `poc/incident_idea.md`, `poc/asset_idea.md`) provide the initial vision for all three prototype modules. Foundation was prioritized first as the base layer.
- Discovery Brief and Flow Validation phases were intentionally skipped for this prototype — the domain is well-understood from the detailed idea document.
- The ABAC permission model defined here is a deliberate simplification. A production system would likely need deny rules, conditional scoping, and field-level permissions. The prototype validates the core pattern.

---

## Governance & Sign-off

| Role | Name | Required? | Approval Criteria |
|---|---|---|---|
| Product Lead | — | Yes | Capabilities, scope, invariants align with platform vision |
| Engineering Lead | — | Yes | Feasibility, interface contracts, technical constraints |

| Role | Name | Date | Status |
|---|---|---|---|
| Product Lead | — | — | Pending |
| Engineering Lead | — | — | Pending |

---

## Revision History

| Date | Version | Author | Summary |
|---|---|---|---|
| 2026-02-28 | v1.0 | Product Lead | Initial PRD — 7 capabilities (Authentication, User Management, Role & Permission Management, Group Management, Organizational Structure, Email Infrastructure, Account & Branding), 4 goals, 9 invariants, 3 domain lifecycle flows. Single-tenant prototype scope. Password-only auth. ABAC permission model with 4 fixed scope levels. Foundation owns email template resolution, rendering, and delivery on behalf of downstream modules. Seed roles protected from deletion. |
| 2026-02-28 | v1.1 | Product Lead | Added C8: Support Portal (Requester Experience) — requester-scoped self-service portal for incident submission, status tracking, asset viewing, and conversation replies. End-User promoted to primary persona. Added G5 (requester self-service), DLF-FND-04 (requester portal journey), INV-10 (portal governed by ABAC), INV-11 (portal is presentation layer, not data owner). Added lateral dependency on Incident and Asset modules for requester-scoped views. Capability count: 8, goals: 5, invariants: 11, domain lifecycle flows: 4. |
| 2026-03-16 | v2.0 | Product Lead | Multi-tenancy in scope: database-per-tenant isolation (NOT RLS). C8 (Support Portal) descoped from Foundation, deferred to module delivery. G5 changed to tenant isolation. DLF-FND-04 changed to Tenant Provisioning. INV-10/11 changed to database-per-tenant invariants. No Istio — Kubernetes NetworkPolicy + cert-manager. Capability count: 7 active (C8 descoped), goals: 5, invariants: 11, domain lifecycle flows: 4. |
