# Feature

## Feature Identification

**Feature ID:** FE-FND-02.1
**Feature Name:** User CRUD & Profile
**Epic Reference:** EP-FND-02: User Management
**PRD Reference:** PRD-FND (Platform Foundation) v1.1

---

## Summary

This feature enables Platform Admins to create user accounts with profile details (first name, last name, email, phone, avatar), an admin-set initial password, and at least one role assignment — producing functional users from the moment of creation. It provides the ability to view a comprehensive user profile (including status, last login, and read-only assignment summaries), edit profile information for active users (with email uniqueness re-validation), and deactivate users with explicit confirmation. Deactivation is one-way in prototype scope, automatically invalidates active sessions, and locks the user record against further management actions. The system enforces globally unique email addresses across all users regardless of status and triggers a welcome email notification on creation.

---

## Scope Boundaries

### In Scope

- User account creation with required fields (first name, last name, email, initial password, at least one role) and optional fields (phone, avatar)
- Email uniqueness enforcement at creation and edit time — globally unique across all users including deactivated
- Comprehensive user profile view: profile fields, user status, last login timestamp, and read-only summaries of role/group assignments and org assignment
- Profile editing for active users: name, email (with uniqueness re-validation), phone, avatar
- User deactivation with explicit confirmation — changes status to Deactivated, automatically invalidates all active sessions, and locks the record
- System enforcement preventing profile edits and other management actions on deactivated user records
- Welcome email notification triggered on successful user creation (fire-and-forget — creation succeeds regardless of email delivery outcome)

---

### Out of Scope

- Role and group assignment management after creation — owned by FE-FND-02.2 (User Role & Group Assignment); this feature's creation story includes initial role selection, FE-FND-02.2 handles subsequent changes
- User directory, search, and filtering — owned by FE-FND-02.3 (User Directory)
- Location and department assignment — owned by EP-FND-05 (Organizational Structure, FE-FND-05.3)
- Authentication, session lifecycle, sign-in — owned by EP-FND-01; this feature triggers session invalidation on deactivation but does not manage sessions
- Password change by the user after creation — handled via password reset (FE-FND-01.2)
- Welcome email template content and rendering — owned by EP-FND-06 (Email Infrastructure); this feature triggers the notification, email infrastructure renders and delivers
- Role CRUD and permission definition — owned by EP-FND-03
- Group CRUD — owned by EP-FND-04
- User reactivation — out of PRD scope (deactivation is one-way in prototype)
- Avatar storage approach — HOW decision deferred to implementation

---

## Applicability & Preconditions (Feature-Level)

- Platform is initialized and accessible
- Platform Admin is authenticated with an active session (EP-FND-01)
- Seed roles (Admin, Agent, End-User) exist and are available for selection during user creation (EP-FND-03, FE-FND-03.0)
- Account branding is available for profile display context (EP-FND-07, with defaults if not configured)
- Email infrastructure is available for welcome email delivery (EP-FND-06 — non-blocking; if unavailable, creation succeeds without email)

---

## Key Design Decisions

| Decision | Options Considered | Chosen Approach | Rationale |
|---|---|---|---|
| Name structure — single field or first/last name | A) Single "full name" or "display name" field; B) Separate first name and last name fields | B) Separate first name and last name | Standard for identity systems. Enables proper directory sorting by last name (FE-FND-02.3). Allows personalized greetings in email templates ("Hi {{user.firstName}}" via EP-FND-06). Both fields required at creation. |
| User profile view composition — scope of information displayed | A) Profile fields and status only; B) Profile fields + status + last login + read-only summaries of role/group assignments and org assignment | B) Comprehensive view | The profile view is the admin's single pane of glass for a user. Role/group management actions live in FE-FND-02.2, but the profile view shows current state. Last login (from EP-FND-01) and org assignment (from EP-FND-05.3) are displayed when available; gracefully absent when those features aren't yet built. |
| Deactivation and session invalidation — automatic or manual | A) Deactivation automatically triggers session invalidation; B) Admin must separately force-logout via EP-FND-01 after deactivation | A) Automatic session invalidation on deactivation | Leaving active sessions for a deactivated user is a security gap. EP-FND-01 denies new sign-ins for deactivated users, but existing sessions would persist until expiry without automatic invalidation. Deactivation communicates to the session layer that all sessions should be invalidated — the admin shouldn't need to remember a separate step. |
| Email editability — immutable after creation or editable | A) Email is immutable after creation; B) Email is editable with uniqueness re-validation | B) Email is editable | Admins may need to correct typos or update email after domain changes. Email uniqueness enforcement applies to edits as well as creation. Historical references (audit trails, incident records) use the user ID, not the email address, so email changes don't break referential integrity. |
| Creation flow — initial role selection inline or separate step | A) Role selection is part of the creation form (inline, required); B) Creation creates the user, then admin separately assigns a role via FE-FND-02.2 | A) Role selection inline during creation | Epic decision requires at least one role at creation — a user without a role has no effective permissions. The creation story includes role selection as a required field, consuming roles defined in EP-FND-03. FE-FND-02.2 handles subsequent role additions and removals. |

---

## User Story Mapping

| Story ID | Story Title | Primary Intent |
|---|---|---|
| US-FND-02.1.01 | Create a new user with profile details | Create a functional user account with profile, initial password, and role assignment |
| US-FND-02.1.02 | Enforce unique email address per user account | Prevent duplicate email addresses across all users regardless of status |
| US-FND-02.1.03 | View user profile details | Display comprehensive user profile including status, last login, and assignment summaries |
| US-FND-02.1.04 | Edit user profile information | Modify profile fields for active users with email uniqueness re-validation |
| US-FND-02.1.05 | Deactivate a user account (soft-delete) | Permanently deactivate a user with confirmation, automatic session invalidation, and record preservation |
| US-FND-02.1.06 | Prevent actions on deactivated user accounts | Block profile edits, assignment changes, and other management actions on deactivated users |

---

## End-to-End User Journeys

### Journey 1: Platform Admin — Create a New User

*Admin creates a new user account with profile details, initial password, and role assignment, making the user immediately functional.*

**Path:** Admin provides first name, last name, email, and initial password (required) + phone and avatar (optional) + selects at least one role → System validates email uniqueness across all users → Validation passes → User record created with Active status → Welcome email notification triggered (fire-and-forget) → Admin sees the new user's profile with confirmation of successful creation

**Actor variants:**
- *Email already exists (active user):* Admin enters email → uniqueness check fails → creation rejected with clear error identifying the duplicate → admin corrects the email or locates the existing user in the directory
- *Email exists on deactivated user:* Same behavior — globally unique enforcement means deactivated user emails cannot be reused → admin is informed the email is already in use
- *Welcome email fails to send:* User creation succeeds regardless — email delivery is non-blocking → admin communicates initial password out-of-band as the primary credential delivery mechanism
- *Multiple roles at creation:* Admin selects more than one role (e.g., Agent + a custom role) → all selected roles assigned at creation → user's effective permissions are the union of all assigned roles

### Journey 2: Platform Admin — View and Edit a User Profile

*Admin views a user's comprehensive profile and makes changes to profile information.*

**Path:** Admin navigates to a user's profile → Views comprehensive profile: first name, last name, email, phone, avatar, status (Active), last login timestamp, and read-only summaries of role/group assignments and org assignment → Edits a field (e.g., updates phone number or corrects last name) → System validates changes (email uniqueness if email was changed) → Profile saved → Updated details reflected immediately

**Actor variants:**
- *Edit email:* Admin changes email address → system re-validates uniqueness across all users → if unique, saved successfully → if duplicate, edit rejected with error identifying the conflict
- *View only:* Admin views profile without editing — sees full user context including last login and all current assignments as read-only summaries
- *Deactivated user view:* Admin navigates to a deactivated user's profile → all fields visible (read-only) → edit actions are blocked → clear indication of deactivated status → admin understands no changes can be made
- *Assignments not yet available:* Last login, org assignment, or group data gracefully absent when the providing features aren't built yet — profile view shows available data without error

### Journey 3: Platform Admin — Deactivate a User

*Admin deactivates a departing user, preserving records but permanently locking the account.*

**Path:** Admin views an active user's profile → Initiates deactivation → System presents confirmation indicating this is a one-way action in prototype scope → Admin confirms → User status changed to Deactivated → Active sessions automatically invalidated → Profile becomes read-only → Role and group assignments retained but frozen → Historical references in incidents and assets remain valid

**Actor variants:**
- *Admin cancels confirmation:* Admin initiates deactivation → sees confirmation prompt explaining the action is irreversible → cancels → no changes made, user remains Active
- *User already deactivated:* Admin views a deactivated user → deactivation action is not available (already deactivated) → no duplicate deactivation possible

### Journey 4: System — Block Actions on Deactivated User

*System prevents any management action on a deactivated user record, preserving the frozen state.*

**Path:** Admin navigates to a deactivated user's profile → Profile displays in read-only mode with clear deactivated status indication → Admin attempts to edit profile information → Action blocked → Admin attempts to change role or group assignments (via FE-FND-02.2) → Also blocked → System consistently enforces the frozen state across all management actions

---

## Story Handoff Expectations

| From (Story Behavior) | To (Story Behavior) | What Must Be Established |
|---|---|---|
| Create user with profile details | Enforce unique email | Email address provided during creation is checked for global uniqueness across all users (active and deactivated) before the user record is persisted |
| Create user with profile details | View user profile | A user record exists with profile fields (first name, last name, email, phone, avatar), Active status, and at least one role assignment, ready for profile viewing |
| Create user with profile details | Welcome email (EP-FND-06) | Successful user creation triggers a notification request with user profile data for the welcome email template; creation is not gated on email delivery |
| Seed roles exist (EP-FND-03) | Create user with profile details | At least one role (Admin, Agent, or End-User) is available for selection as a required field during user creation |
| View user profile | Edit user profile | User record is viewable and Active status is confirmed, enabling the admin to initiate profile edits |
| Edit user profile | Enforce unique email | Email changes during profile edit are checked for global uniqueness before saving, using the same enforcement as creation |
| Edit user profile | Prevent actions on deactivated users | System verifies user status is Active before allowing any profile edit to proceed |
| View user profile | Deactivate user | An Active user's profile is viewable and provides the deactivation action; deactivated users do not show the deactivation action |
| Deactivate user | Prevent actions on deactivated users | Deactivation changes user status to Deactivated, which the prevention story checks before allowing any subsequent management action |
| Deactivate user | Session invalidation (EP-FND-01) | Deactivation triggers invalidation of all active sessions for the deactivated user, ensuring no continued access |
| Authentication data (EP-FND-01) | View user profile | Last login timestamp is available for display in the user profile view; gracefully absent if authentication data is not yet available |

---

## Dependencies & Constraints

**Dependencies:**

| Dependency | What this feature needs | Blocking |
|---|---|---|
| EP-FND-03 (Role & Permission Management, FE-FND-03.0) | Seed roles (Admin, Agent, End-User) must exist for role selection during user creation | Yes — user creation requires at least one role |
| EP-FND-01 (Authentication & Session Management) | Session invalidation capability for automatic deactivation cleanup; last login timestamp for profile display | No — deactivation and profile view are functional without these; they degrade gracefully |
| EP-FND-06 (Email Infrastructure) | SMTP configuration and template rendering for welcome email notification | No — welcome email is fire-and-forget; user creation succeeds without it |
| EP-FND-07 (Account & Branding) | Account branding for profile display context | No — profile view is functional without branding; defaults apply |

**Constraints:**

- Admin-provisioned users only — no self-registration, invitation flows, or signup pages (PRD constraint)
- Soft-delete only — users are never hard-deleted; deactivation preserves the record (INV-2)
- One-way deactivation — no reactivation workflow in prototype scope (PRD out of scope)
- At least one role required at creation — no roleless users exist on the platform (epic decision)
- Email uniqueness is global and permanent — deactivated user emails cannot be reused (INV-1 + INV-2)
- Admin sets initial password at creation, communicates out-of-band (epic decision)
- Welcome email is non-blocking — creation succeeds regardless of email delivery outcome (epic decision)

---

## Success Indicators

- Platform Admins can create user accounts with first name, last name, email, initial password, and at least one role, producing immediately functional users
- Email uniqueness is enforced at both creation and edit time across all users regardless of status — no duplicate emails permitted
- User profile view provides a comprehensive single-pane-of-glass view: profile fields, status, last login, and read-only summaries of role/group/org assignments
- Profile edits for active users save successfully with email uniqueness re-validation when the email field is changed
- Deactivation requires explicit confirmation, changes status to Deactivated, automatically invalidates active sessions, and locks the record against further management actions
- Deactivated user profiles remain viewable in read-only mode — historical records preserved for referential integrity
- Welcome email notifications fire on user creation without blocking the creation flow
- Profile view gracefully handles missing cross-feature data (last login, org assignment) when those features aren't yet available

---

## Open Design Questions (Design Gate)

**Blocking (must resolve before story elaboration):**
- None. All structural decisions are resolved.

**Non-blocking (can resolve during story elaboration):**
- What is the minimum and maximum length for the initial password set by admin? (Validation detail for the creation story)
- What are the accepted avatar file formats and maximum file size? (Validation detail for creation and edit stories)
- Should the welcome email include the user's assigned role and a "getting started" message? (Template content, coordinated with EP-FND-06 template design)
- Should profile edits be saved field-by-field or via a single "save all changes" action? (Interaction detail for the edit story)
- What are the maximum lengths for first name, last name, and phone fields? (Validation detail for creation and edit stories)
- Should the deactivation confirmation include a summary of what will happen (sessions invalidated, record locked)? (Recommended yes — improves admin confidence in the action)

---

## Security & Privacy Considerations

| Concern Area | Applicable? | How Addressed |
|---|---|---|
| Authentication & Identity | Yes | User creation establishes identity records (email + password) that the authentication system depends on. Email uniqueness (INV-1) ensures one identity per email. Deactivation triggers session invalidation to prevent continued access. |
| Authorization & Access Control | Yes | All user management actions (create, edit, deactivate) are restricted to Platform Admin. Deactivated user records are locked against management actions. Role assignment at creation determines the user's access scope across the platform. |
| Input Validation & Injection | Yes | Profile fields (first name, last name, email, phone) must be validated for format and content. Email must conform to valid email format. Avatar uploads must be validated for file type and size. All inputs must be sanitized to prevent injection via profile fields. |
| Data Privacy & Compliance | Yes | User profiles contain personal information (name, email, phone). Deactivation preserves records (INV-2) rather than deleting — soft-delete by design. Profile data is accessible only to Platform Admins. |
| Sensitive Data Protection | Yes | Initial passwords set by admin must be stored securely (never in plaintext, never logged, never returned in responses). Password is a creation-time input that must be handled with the same security as authentication credentials. |
| Audit & Accountability | Yes | User creation, profile edits, and deactivation are security-relevant admin actions that should be auditable with actor attribution, timestamp, and what changed. Deactivation is especially critical as an irreversible action affecting user access. |
| Rate Limiting & Abuse Prevention | No | User creation is restricted to Platform Admin (authenticated, authorized). No public-facing surface for abuse. Prototype scope does not require rate limiting on admin actions. |
| Communication Security | Yes | Initial password is transmitted as part of the creation request and must be handled securely in transit. Welcome email contains user information and must be transmitted securely to the email infrastructure. |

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

- **2026-03-01 -- v1.0 -- Product Lead --** Initial feature elaboration. 6 stories covering user creation (with inline role selection), email uniqueness enforcement, comprehensive profile view, profile editing, deactivation with confirmation, and deactivated-user action prevention. Key decisions: separate first name and last name fields (enables sorting and personalized email greetings), comprehensive profile view as single pane of glass (includes status, last login, assignment summaries), automatic session invalidation on deactivation (closes security gap), email is editable with uniqueness re-validation (supports corrections), role selection inline during creation (epic requirement — no roleless users). 4 user journeys (create user, view/edit profile, deactivate user, block deactivated actions). 11 story handoff expectations including cross-feature dependencies on seed roles (EP-FND-03), session invalidation (EP-FND-01), welcome email (EP-FND-06), and last login data (EP-FND-01). Security concerns addressed: authentication identity, authorization, input validation, data privacy, sensitive data (password storage), audit, and communication security. No blocking open questions. 12/12 quality checklist passed.
