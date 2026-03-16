# Elaboration Tracker — Platform Foundation

**Last Updated:** 2026-03-02

## Summary

| Level | Total | Elaborated | Reviewed | Progress |
|-------|-------|------------|----------|----------|
| PRD | 1 | 1 | 0 | 100% |
| Epics | 8 | 4 | 0 | 50% |
| Features | 22 | 9 | 0 | 41% |
| Stories | 98 | 39 | 0 | 40% |

## Epic Progress

| Epic | Features | Stories (Elab/Total) | Progress |
|------|----------|---------------------|----------|
| EP-FND-01: Authentication & Session Management | 2/2 | 11/11 | 100% |
| EP-FND-02: User Management | 3/3 | 13/13 | 100% |
| EP-FND-03: Role & Permission Management | 2/4 | 7/15 | 47% |
| EP-FND-04: Group Management | 0/2 | 0/10 | 0% |
| EP-FND-05: Organizational Structure | 0/3 | 0/13 | 0% |
| EP-FND-06: Email Infrastructure | 0/3 | 0/15 | 0% |
| EP-FND-07: Account & Branding | 2/2 | 8/8 | 100% |
| EP-FND-08: Support Portal | 0/3 | 0/13 | 0% |

## Artifact Log

### PRD

| Artifact ID | Title | Type | Version | Status | Updated |
|-------------|-------|------|---------|--------|---------|
| PRD-FND | Platform Foundation | PRD | v1.1 | Elaborated | 2026-02-28 |

### EP-FND-01: Authentication & Session Management

| Artifact ID | Title | Type | Version | Status | Updated |
|-------------|-------|------|---------|--------|---------|
| EP-FND-01 | Authentication & Session Management | Epic | v1.0 | Elaborated | 2026-03-01 |
| FE-FND-01.1 | Sign-In & Session Management | Feature | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.1.01 | Sign in with email and password | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.1.02 | Reject sign-in for invalid credentials | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.1.03 | Reject sign-in for deactivated user account | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.1.04 | Maintain authenticated session across requests | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.1.05 | Expire session after inactivity timeout | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.1.06 | Sign out and invalidate current session | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.1.07 | Force logout of a user's active sessions | Story | v1.0 | Elaborated | 2026-03-01 |
| FE-FND-01.2 | Password Reset | Feature | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.2.01 | Request password reset link via email | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.2.02 | Validate reset token and set new password | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.2.03 | Reject expired or already-used reset token | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-01.2.04 | Send password reset email via email infrastructure | Story | v1.0 | Elaborated | 2026-03-01 |

### EP-FND-02: User Management

| Artifact ID | Title | Type | Version | Status | Updated |
|-------------|-------|------|---------|--------|---------|
| EP-FND-02 | User Management | Epic | v1.0 | Elaborated | 2026-03-01 |
| FE-FND-02.1 | User CRUD & Profile | Feature | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.1.01 | Create a new user with profile details | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.1.02 | Enforce unique email address per user account | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.1.03 | View user profile details | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.1.04 | Edit user profile information | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.1.05 | Deactivate a user account (soft-delete) | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.1.06 | Prevent actions on deactivated user accounts | Story | v1.0 | Elaborated | 2026-03-01 |
| FE-FND-02.2 | User Role & Group Assignment | Feature | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.2.01 | Assign roles directly to a user | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.2.02 | Assign a user to one or more groups | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.2.03 | Remove role or group assignment from a user | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-02.2.04 | View a user's current role and group assignments | Story | v1.0 | Elaborated | 2026-03-01 |
| FE-FND-02.3 | User Directory | Feature | v1.0 | Elaborated | 2026-03-02 |
| US-FND-02.3.01 | List all users with pagination | Story | v1.0 | Elaborated | 2026-03-02 |
| US-FND-02.3.02 | Search users by name or email | Story | v1.0 | Elaborated | 2026-03-02 |
| US-FND-02.3.03 | Filter users by status, role, group, location, or department | Story | v1.0 | Elaborated | 2026-03-02 |

### EP-FND-03: Role & Permission Management

| Artifact ID | Title | Type | Version | Status | Updated |
|-------------|-------|------|---------|--------|---------|
| EP-FND-03 | Role & Permission Management | Epic | v1.0 | Elaborated | 2026-03-02 |
| FE-FND-03.0 | Seed Roles & Default Permissions | Feature | v1.0 | Elaborated | 2026-03-02 |
| US-FND-03.0.01 | Seed Admin, Agent, and End-User roles on platform initialization | Story | v1.0 | Elaborated | 2026-03-02 |
| US-FND-03.0.02 | Assign default permissions to each seed role | Story | v1.0 | Elaborated | 2026-03-02 |
| FE-FND-03.1 | Role CRUD | Feature | v1.0 | Elaborated | 2026-03-02 |
| US-FND-03.1.01 | Create a custom role with name and description | Story | v1.0 | Elaborated | 2026-03-02 |
| US-FND-03.1.02 | Edit a role's name and description | Story | v1.0 | Elaborated | 2026-03-02 |
| US-FND-03.1.03 | Deactivate a role | Story | v1.0 | Elaborated | 2026-03-02 |
| US-FND-03.1.04 | Prevent deletion of seed roles (allow deactivation only) | Story | v1.0 | Elaborated | 2026-03-02 |
| US-FND-03.1.05 | List all roles with status | Story | v1.0 | Elaborated | 2026-03-02 |
| FE-FND-03.2 | Permission Definition & Assignment | Feature | — | Pending | — |
| US-FND-03.2.01 | Define permissions as entity-action pairs with scope level | Story | — | Pending | — |
| US-FND-03.2.02 | Assign permissions to a role | Story | — | Pending | — |
| US-FND-03.2.03 | Remove permissions from a role | Story | — | Pending | — |
| US-FND-03.2.04 | View a role's assigned permissions | Story | — | Pending | — |
| FE-FND-03.3 | Permission Resolution | Feature | — | Pending | — |
| US-FND-03.3.01 | Resolve effective permissions from a user's directly assigned roles | Story | — | Pending | — |
| US-FND-03.3.02 | Include group-inherited roles in permission resolution | Story | — | Pending | — |
| US-FND-03.3.03 | Evaluate scope level against requested entity and user context | Story | — | Pending | — |
| US-FND-03.3.04 | Deny all access for deactivated users without further evaluation | Story | — | Pending | — |

### EP-FND-04: Group Management

| Artifact ID | Title | Type | Version | Status | Updated |
|-------------|-------|------|---------|--------|---------|
| EP-FND-04 | Group Management | Epic | — | Pending | — |
| FE-FND-04.1 | Group CRUD | Feature | — | Pending | — |
| US-FND-04.1.01 | Create a new group with name and description | Story | — | Pending | — |
| US-FND-04.1.02 | View group details | Story | — | Pending | — |
| US-FND-04.1.03 | Edit group name and description | Story | — | Pending | — |
| US-FND-04.1.04 | Delete a group | Story | — | Pending | — |
| US-FND-04.1.05 | List all groups with member count | Story | — | Pending | — |
| FE-FND-04.2 | Group Roles & Membership | Feature | — | Pending | — |
| US-FND-04.2.01 | Assign roles to a group | Story | — | Pending | — |
| US-FND-04.2.02 | Remove roles from a group | Story | — | Pending | — |
| US-FND-04.2.03 | Add users to a group | Story | — | Pending | — |
| US-FND-04.2.04 | Remove users from a group | Story | — | Pending | — |
| US-FND-04.2.05 | View a group's assigned roles and members | Story | — | Pending | — |

### EP-FND-05: Organizational Structure

| Artifact ID | Title | Type | Version | Status | Updated |
|-------------|-------|------|---------|--------|---------|
| EP-FND-05 | Organizational Structure | Epic | — | Pending | — |
| FE-FND-05.1 | Location Hierarchy | Feature | — | Pending | — |
| US-FND-05.1.01 | Create a location with optional parent | Story | — | Pending | — |
| US-FND-05.1.02 | Edit a location's name or parent | Story | — | Pending | — |
| US-FND-05.1.03 | Delete a location (prevent if users are assigned) | Story | — | Pending | — |
| US-FND-05.1.04 | View location hierarchy as a tree | Story | — | Pending | — |
| US-FND-05.1.05 | List locations with parent path | Story | — | Pending | — |
| FE-FND-05.2 | Department Hierarchy | Feature | — | Pending | — |
| US-FND-05.2.01 | Create a department with optional parent | Story | — | Pending | — |
| US-FND-05.2.02 | Edit a department's name or parent | Story | — | Pending | — |
| US-FND-05.2.03 | Delete a department (prevent if users are assigned) | Story | — | Pending | — |
| US-FND-05.2.04 | View department hierarchy as a tree | Story | — | Pending | — |
| US-FND-05.2.05 | List departments with parent path | Story | — | Pending | — |
| FE-FND-05.3 | User Org Assignment | Feature | — | Pending | — |
| US-FND-05.3.01 | Assign a primary location to a user | Story | — | Pending | — |
| US-FND-05.3.02 | Assign a primary department to a user | Story | — | Pending | — |
| US-FND-05.3.03 | Change a user's primary location or department | Story | — | Pending | — |

### EP-FND-06: Email Infrastructure

| Artifact ID | Title | Type | Version | Status | Updated |
|-------------|-------|------|---------|--------|---------|
| EP-FND-06 | Email Infrastructure | Epic | — | Pending | — |
| FE-FND-06.1 | SMTP Configuration | Feature | — | Pending | — |
| US-FND-06.1.01 | Configure SMTP connection settings (server, port, credentials, sender) | Story | — | Pending | — |
| US-FND-06.1.02 | Send test email to verify SMTP configuration | Story | — | Pending | — |
| US-FND-06.1.03 | Update SMTP configuration | Story | — | Pending | — |
| US-FND-06.1.04 | Mask SMTP credentials in configuration view | Story | — | Pending | — |
| FE-FND-06.2 | Email Template Management | Feature | — | Pending | — |
| US-FND-06.2.01 | Create a notification template with subject, body, and merge-field placeholders | Story | — | Pending | — |
| US-FND-06.2.02 | Edit an existing notification template | Story | — | Pending | — |
| US-FND-06.2.03 | Delete a notification template | Story | — | Pending | — |
| US-FND-06.2.04 | Categorize templates by type (account, incident, asset) | Story | — | Pending | — |
| US-FND-06.2.05 | Enable or disable an individual template | Story | — | Pending | — |
| US-FND-06.2.06 | List and filter templates by category and status | Story | — | Pending | — |
| FE-FND-06.3 | Email Rendering & Delivery | Feature | — | Pending | — |
| US-FND-06.3.01 | Accept notification request with event type and runtime data | Story | — | Pending | — |
| US-FND-06.3.02 | Resolve the appropriate template for a given event type | Story | — | Pending | — |
| US-FND-06.3.03 | Bind runtime data to template merge-field placeholders | Story | — | Pending | — |
| US-FND-06.3.04 | Render and send email via configured SMTP | Story | — | Pending | — |
| US-FND-06.3.05 | Suppress email delivery when target template is disabled | Story | — | Pending | — |

### EP-FND-07: Account & Branding

| Artifact ID | Title | Type | Version | Status | Updated |
|-------------|-------|------|---------|--------|---------|
| EP-FND-07 | Account & Branding | Epic | v1.0 | Elaborated | 2026-03-01 |
| FE-FND-07.1 | Account Identity & Branding | Feature | v1.0 | Elaborated | 2026-03-01 |
| US-FND-07.1.01 | Configure account name | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-07.1.02 | Upload account logo | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-07.1.03 | Set primary brand color | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-07.1.04 | View current account branding settings | Story | v1.0 | Elaborated | 2026-03-01 |
| FE-FND-07.2 | Account Locale & Defaults | Feature | v1.0 | Elaborated | 2026-03-01 |
| US-FND-07.2.01 | Set account-wide timezone | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-07.2.02 | Set account-wide date format | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-07.2.03 | Apply locale defaults across platform displays | Story | v1.0 | Elaborated | 2026-03-01 |
| US-FND-07.2.04 | Detect admin's locale and pre-fill timezone and date format as defaults | Story | v1.0 | Elaborated | 2026-03-01 |

### EP-FND-08: Support Portal

| Artifact ID | Title | Type | Version | Status | Updated |
|-------------|-------|------|---------|--------|---------|
| EP-FND-08 | Support Portal | Epic | — | Pending | — |
| FE-FND-08.1 | Portal Shell & Branding | Feature | — | Pending | — |
| US-FND-08.1.01 | Access portal with requester-scoped login | Story | — | Pending | — |
| US-FND-08.1.02 | Display branded portal layout with account logo and colors | Story | — | Pending | — |
| US-FND-08.1.03 | Navigate between portal views (dashboard, my incidents, my assets) | Story | — | Pending | — |
| US-FND-08.1.04 | View admin-configured announcement banner | Story | — | Pending | — |
| US-FND-08.1.05 | Configure portal announcement content | Story | — | Pending | — |
| FE-FND-08.2 | Requester Incident Experience | Feature | — | Pending | — |
| US-FND-08.2.01 | Submit a new incident via simplified form | Story | — | Pending | — |
| US-FND-08.2.02 | View list of own incidents with status filter and search | Story | — | Pending | — |
| US-FND-08.2.03 | View incident detail with limited fields (status, SLA info, conversation) | Story | — | Pending | — |
| US-FND-08.2.04 | Add a public reply to an incident conversation | Story | — | Pending | — |
| US-FND-08.2.05 | Restrict incident visibility to requester's own incidents only | Story | — | Pending | — |
| FE-FND-08.3 | Requester Asset Experience | Feature | — | Pending | — |
| US-FND-08.3.01 | View list of assets assigned to me | Story | — | Pending | — |
| US-FND-08.3.02 | View asset detail with limited fields (specs, linked incidents) | Story | — | Pending | — |
| US-FND-08.3.03 | Restrict asset visibility to assets assigned to the requester only | Story | — | Pending | — |
