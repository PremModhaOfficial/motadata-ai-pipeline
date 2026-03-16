# Story Title & Metadata

**Story ID:** US-FND-03.1.03
**Epic:** Role & Permission Management (EP-FND-03)
**Feature:** Role CRUD (FE-FND-03.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** None

---

# User Story

As a **Platform Admin**,
I want **to deactivate a role when it is no longer needed and reactivate it when it is needed again**,
So that **I can manage role lifecycle without destroying the role or its assignments — deactivation immediately excludes the role's permissions from resolution for all assigned users, and reactivation restores them**.

**Success Definition:**
A deactivated role's permissions are excluded from resolution for all assigned users and groups, its assignments are preserved for future reactivation, and the role is clearly marked as Deactivated across all views. Reactivation restores the role to Active status, and its permissions resume contributing to resolution immediately.

---

# Preconditions

- Actor is authenticated and has Platform Admin role (or equivalent permissions for role management)
- The role to be deactivated or reactivated exists (seed or custom)
- Role management area is accessible

---

# Out of Scope / Not Covered

- How permission resolution handles deactivated roles at runtime — handled by the permission resolution feature; this story sets the status, resolution honors it
- Removing user/group assignments from a deactivated role — handled by User Management and Group Management epics; this story preserves assignments as-is
- Deleting custom roles — handled by the seed role deletion protection story (which also covers custom role deletion rules)

---

# Functional Description

## Main Flow (Happy Path) — Deactivate an Active Role

1. Platform Admin selects an active role from the role list or opens an active role's detail view
2. Admin initiates deactivation
3. System displays a confirmation prompt showing:
   - Role name and type (Seed/Custom)
   - Number of users currently assigned this role
   - Number of groups currently assigned this role
   - Impact statement: "Deactivating this role will exclude its permissions from access checks for all assigned users and groups. Assignments will be preserved and can be restored by reactivating the role."
4. Admin confirms deactivation
5. System sets the role's status to Deactivated
6. System displays a success confirmation: "Role '[role name]' deactivated."
7. System updates the role detail view to show Deactivated status
8. The role's permissions are immediately excluded from resolution for all users and groups assigned this role

**End State:**
- Role status is Deactivated
- All existing user and group assignments are preserved but inactive — they do not contribute to permission resolution
- Role appears in the role list with Deactivated status indicator
- Role is not available for new user or group assignment while deactivated
- Role name, description, type, protected flag, and permission assignments remain unchanged

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Reactivate a Deactivated Role

**Trigger Condition:**
- Admin selects a deactivated role and initiates reactivation

**Flow:**
1. Admin selects a deactivated role from the role list or detail view
2. Admin initiates reactivation
3. System reactivates the role immediately — no confirmation required (reactivation restores the expected active state)
4. System sets the role's status to Active
5. System displays a success confirmation: "Role '[role name]' reactivated."
6. System updates the role detail view to show Active status
7. The role's permissions immediately resume contributing to resolution for all assigned users and groups

**End State:**
- Role status is Active
- All previously preserved assignments are now effective again — they contribute to permission resolution
- Role appears in the role list with Active status indicator
- Role is available for new user and group assignment
- All permissions, assignments, name, description, type, and protected flag are unchanged

### Alternate Flow B — Cancel Deactivation

**Trigger Condition:**
- Admin initiates deactivation but cancels at the confirmation prompt

**Flow:**
1. Admin initiates deactivation of an active role
2. System displays the confirmation prompt
3. Admin cancels
4. System dismisses the prompt — no changes made

**End State:**
- Role remains Active. No state change. No audit event.

### Alternate Flow C — Deactivate a Role with Zero Assignments

**Trigger Condition:**
- Admin deactivates a role that has no current user or group assignments

**Flow:**
1. Admin initiates deactivation
2. System displays the confirmation prompt with zero assignment counts: "This role has no current user or group assignments."
3. Impact statement adjusts to: "Deactivating this role will make it unavailable for new assignments. It can be reactivated at any time."
4. Admin confirms
5. System deactivates the role

**End State:**
- Role is Deactivated. No permission resolution impact (no assignments). Role is unavailable for new assignment until reactivated.

---

## Failure & Recovery Flows

### Failure Scenario — Lockout Prevention (Last Admin-Capable Role)

**Trigger Condition:**
- Admin attempts to deactivate a role that is the only active role providing role management permissions to any user in the system

**System Behavior (Functional):**
- System detects that deactivating this role would leave no user with active role management permissions
- Deactivation is blocked — role remains Active

**User Experience (User-Facing):**
- Message displayed as a form-level banner: "This role cannot be deactivated because it is the only active role providing role management access. Assign role management permissions to another active role before deactivating this one."
- The confirmation prompt is not shown — the block occurs before confirmation

**Recovery / Retry Behavior:**
- Admin creates or identifies another role with role management permissions, ensures it is assigned to at least one active user, and then retries deactivation

### Failure Scenario — System Error During Deactivation

**Trigger Condition:**
- System encounters an unexpected error while changing the role's status to Deactivated

**System Behavior (Functional):**
- Status change fails — role remains Active
- Error is logged for operational troubleshooting

**User Experience (User-Facing):**
- Message displayed as a form-level banner: "Something went wrong. Please try again."

**Recovery / Retry Behavior:**
- Admin retries the deactivation
- If the error persists, admin contacts support

### Failure Scenario — System Error During Reactivation

**Trigger Condition:**
- System encounters an unexpected error while changing the role's status to Active

**System Behavior (Functional):**
- Status change fails — role remains Deactivated
- Error is logged for operational troubleshooting

**User Experience (User-Facing):**
- Message displayed as a form-level banner: "Something went wrong. Please try again."

**Recovery / Retry Behavior:**
- Admin retries the reactivation
- If the error persists, admin contacts support

### Failure Scenario — Concurrent Status Change

**Trigger Condition:**
- Two admins attempt to change the same role's status simultaneously (e.g., both try to deactivate, or one deactivates while the other reactivates)

**System Behavior (Functional):**
- The first request succeeds and changes the role's status
- The second request detects that the role's status has already changed

**User Experience (User-Facing):**
- Message displayed as a form-level banner: "This role's status was changed by another admin. Please refresh to see the current state."

**Recovery / Retry Behavior:**
- Admin refreshes the role to see the current status and decides whether further action is needed

---

## Field Definitions

No editable fields. Deactivation and reactivation are status actions, not form submissions.

**Read-only information displayed in the deactivation confirmation prompt:**

| Field | Value | Purpose |
|---|---|---|
| Role Name | Current role name | Identifies the role being deactivated |
| Role Type | Seed or Custom | Helps admin understand the role's origin |
| Assigned Users | Count of users currently assigned this role | Communicates the scope of impact |
| Assigned Groups | Count of groups currently assigned this role | Communicates the scope of impact |
| Impact Statement | Contextual message based on assignment count | Explains what deactivation means for the role's assigned users and groups |

---

## Validation Rules

No field validation — this story has no editable input fields. The lockout prevention check is a business rule, not a field validation rule.

---

## Limits & Thresholds

No system-level limits apply to role deactivation or reactivation.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| Active | Deactivated | Admin confirms deactivation | Role shows Deactivated status in role list and detail view. Assignments preserved but inactive. Role unavailable for new assignment. |
| Deactivated | Active | Admin initiates reactivation | Role shows Active status. All preserved assignments become effective. Role available for new assignment. |

---

## Notifications

No notifications in this story. Role deactivation and reactivation are admin-only configuration actions. Users affected by the permission change are not individually notified — the change takes effect silently at the next access check, consistent with the platform's permission resolution model.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Role deactivated | Admin successfully deactivates a role | Actor (admin identity), role identity, role name, role type (Seed/Custom), number of affected user assignments, number of affected group assignments, timestamp | No PII — role names and assignment counts are organizational configuration data |
| Role reactivated | Admin successfully reactivates a role | Actor (admin identity), role identity, role name, role type (Seed/Custom), number of restored user assignments, number of restored group assignments, timestamp | No PII |
| Role deactivation blocked — lockout prevention | Admin attempts to deactivate the last role providing role management access | Actor (admin identity), role identity, role name, reason (lockout prevention), timestamp | No PII |
| Role deactivation failed — system error | Unexpected error during deactivation | Actor (admin identity), role identity, error context, timestamp | No PII |
| Role reactivation failed — system error | Unexpected error during reactivation | Actor (admin identity), role identity, error context, timestamp | No PII |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Role deactivated | Admin successfully deactivates a role | Role lifecycle management — admin is managing role availability rather than deleting | Deactivation frequency, deactivated role count, seed vs custom deactivation ratio |
| Role reactivated | Admin successfully reactivates a role | Reversibility usage — admin is leveraging preserved assignments instead of recreating from scratch | Reactivation rate, average time between deactivation and reactivation |
| Role deactivation blocked | Lockout prevention fires | Safety guardrail triggered — admin attempted an action that would remove all role management access | Lockout prevention trigger rate |

---

## Data Lifecycle

No PII or sensitive data created or modified by this story. Role status changes are organizational configuration operations, not personal data.

---

## Edge Cases & Handling

### Edge Case 1 — Deactivate the Last Active Admin Role

**Scenario:** Only one role in the system has role management permissions, and it is the Admin seed role assigned to a single user. Admin attempts to deactivate it.

**System Behavior:** Lockout prevention detects that deactivating this role would leave no user with active role management permissions. Deactivation is blocked.

**User Experience:** Error message: "This role cannot be deactivated because it is the only active role providing role management access. Assign role management permissions to another active role before deactivating this one." Admin must first ensure another role with equivalent permissions exists and is assigned to at least one active user.

### Edge Case 2 — Deactivate a Role While Users Have Active Sessions

**Scenario:** Admin deactivates the "Agent" role while 20 agents are actively working in the system.

**System Behavior:** The role's status changes to Deactivated immediately. The permission resolution engine excludes this role's permissions at the next access check for each user. There is no session invalidation or forced logout.

**User Experience:** Active users may experience permission changes during their session as they navigate to different areas or perform actions that trigger access checks. Users are not notified of the change within their session — the change takes effect transparently through the resolution engine.

### Edge Case 3 — Rapid Deactivate Then Reactivate

**Scenario:** Admin deactivates a role, then immediately reactivates it (e.g., accidental deactivation).

**System Behavior:** Both actions are processed independently. The role transitions Active → Deactivated → Active. During the brief Deactivated window, any access checks that occur would exclude this role's permissions. After reactivation, full permissions are restored.

**User Experience:** Admin sees the deactivation success, then reactivates. Both audit events are recorded. The practical impact depends on whether any access checks occurred during the brief deactivation window.

### Edge Case 4 — Deactivate a Role That Has Only Deactivated User Assignments

**Scenario:** A role is assigned to 5 users, but all 5 users are themselves deactivated (per User Management).

**System Behavior:** The confirmation prompt shows 5 assigned users (assignment count includes deactivated users since assignments are preserved). However, the practical impact is zero — deactivated users already have no access regardless of role status.

**User Experience:** Confirmation prompt shows the full assignment count. Admin may choose to deactivate knowing the practical impact is minimal. The system does not distinguish between active and deactivated user assignments in the count — assignment preservation is symmetric.

---

## Accessibility Notes

- **Focus management:** After successful deactivation, focus returns to the role detail view heading with the updated Deactivated status. After successful reactivation, focus returns to the role detail view heading with the updated Active status. When the lockout prevention error appears, focus moves to the error message. When the confirmation prompt appears, focus moves to the prompt.
- **Screen reader announcements:** Success messages "Role '[role name]' deactivated" and "Role '[role name]' reactivated" are announced. Lockout prevention error is announced as an alert. The confirmation prompt content (role name, assignment counts, impact statement) is announced when the prompt receives focus.
- **Keyboard interaction:** Confirmation prompt supports standard keyboard interaction (Tab between confirm/cancel, Enter to confirm, Escape to cancel). No story-specific keyboard patterns beyond standard.
- **Visual indicators:** Active/Deactivated status uses text labels, not color alone. The confirmation prompt's impact statement uses text, not color-coded severity indicators.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can deactivate any active role — both seed and custom
- Deactivation requires confirmation showing role name, type, assignment counts, and impact statement
- After deactivation, the role's status changes to Deactivated and its permissions are excluded from resolution for all assigned users and groups
- All user and group assignments are preserved in an inactive state — they are not removed
- Deactivated roles are not available for new user or group assignment
- Platform Admin can reactivate any deactivated role — both seed and custom
- Reactivation does not require confirmation — it restores the expected active state
- After reactivation, the role's status changes to Active and its permissions resume contributing to resolution
- All previously preserved assignments become effective again upon reactivation — no reassignment required
- The system prevents deactivation of a role if it is the only active role providing role management permissions (lockout prevention)
- Deactivation and reactivation do not affect the role's name, description, type, protected flag, or permission assignments
- Deactivated roles appear in the role list with a Deactivated status indicator
- Canceling the deactivation confirmation leaves the role unchanged
- Concurrent status change by another admin is detected and the second admin is prompted to refresh

## Non-Functional Acceptance Criteria

- Deactivation and reactivation complete and confirm within 2 seconds (user-perceived)
- Confirmation prompt loads assignment counts within 1 second
- Confirmation prompt and status actions are fully navigable by keyboard
- Status indicators are perceivable without relying on color alone

---

## Test Scenarios

### TS-01: Deactivate a Custom Role with Assignments (Happy Path)

**Precondition:** Active custom role "Incident Manager" is assigned to 3 users and 1 group.

1. Admin selects "Incident Manager" from the role list
2. Admin initiates deactivation
3. System shows confirmation: role name "Incident Manager", type "Custom", 3 users, 1 group, impact statement about permissions being excluded
4. Admin confirms

**Expected Result:** Role "Incident Manager" is Deactivated. Success message: "Role 'Incident Manager' deactivated." Role list shows Deactivated status. All 3 user and 1 group assignments preserved but inactive. Role's permissions excluded from resolution.

### TS-02: Reactivate a Deactivated Role

**Precondition:** Deactivated custom role "Incident Manager" with 3 preserved user assignments and 1 group assignment.

1. Admin selects deactivated "Incident Manager"
2. Admin initiates reactivation

**Expected Result:** Role reactivated immediately (no confirmation prompt). Success message: "Role 'Incident Manager' reactivated." Status is Active. All 3 user and 1 group assignments are effective again. Permissions resume contributing to resolution.

### TS-03: Deactivate a Seed Role

**Precondition:** Seed role "Agent" is active, assigned to 10 users and 2 groups.

1. Admin selects "Agent" seed role
2. Admin initiates deactivation
3. Confirmation shows: role name "Agent", type "Seed", 10 users, 2 groups, impact statement
4. Admin confirms

**Expected Result:** Seed role "Agent" deactivated. Status is Deactivated. Type remains Seed. Protected flag unchanged. All 10 user and 2 group assignments preserved. Permissions excluded from resolution.

### TS-04: Cancel Deactivation

**Precondition:** Active custom role "Reviewer" assigned to 2 users.

1. Admin selects "Reviewer"
2. Admin initiates deactivation
3. Confirmation prompt appears
4. Admin cancels

**Expected Result:** Role remains Active. No status change. No audit event recorded.

### TS-05: Deactivate a Role with Zero Assignments

**Precondition:** Active custom role "Unused Role" with zero user and group assignments.

1. Admin selects "Unused Role"
2. Admin initiates deactivation
3. Confirmation shows zero assignments and adjusted message: "This role has no current user or group assignments. Deactivating this role will make it unavailable for new assignments."
4. Admin confirms

**Expected Result:** Role deactivated. No permission resolution impact. Role unavailable for new assignment.

### TS-06: Lockout Prevention — Last Admin-Capable Role

**Precondition:** Only the "Admin" seed role has role management permissions. It is assigned to 1 user.

1. Admin attempts to deactivate the "Admin" role

**Expected Result:** Deactivation blocked before confirmation prompt. Error: "This role cannot be deactivated because it is the only active role providing role management access. Assign role management permissions to another active role before deactivating this one."

### TS-07: Lockout Prevention Passes After Alternative Exists

**Precondition:** "Admin" seed role and custom role "Super Admin" both have role management permissions. Both are active and assigned to users.

1. Admin deactivates the "Admin" seed role

**Expected Result:** Lockout prevention passes (another role with role management permissions exists and is active). Confirmation prompt shown. Admin can proceed with deactivation.

### TS-08: Deactivated Role Not Available for New Assignment

**Precondition:** Custom role "Reviewer" is deactivated.

1. Admin navigates to user management to assign a role to a user
2. Admin browses available roles

**Expected Result:** "Reviewer" (Deactivated) does not appear in the list of assignable roles. Admin must reactivate the role first.

### TS-09: System Error During Deactivation

**Precondition:** Active custom role "Reviewer". System encounters an error during status change.

1. Admin initiates deactivation and confirms
2. System error occurs

**Expected Result:** Role remains Active. Error banner: "Something went wrong. Please try again." Admin can retry.

### TS-10: System Error During Reactivation

**Precondition:** Deactivated custom role "Reviewer". System encounters an error during status change.

1. Admin initiates reactivation
2. System error occurs

**Expected Result:** Role remains Deactivated. Error banner: "Something went wrong. Please try again." Admin can retry.

### TS-11: Concurrent Deactivation Conflict

**Precondition:** Active custom role "Reviewer". Admin A and Admin B both view it.

1. Admin A deactivates "Reviewer" — succeeds
2. Admin B attempts to deactivate "Reviewer"

**Expected Result:** Admin B sees: "This role's status was changed by another admin. Please refresh to see the current state." Admin B refreshes and sees "Reviewer" is already Deactivated.

### TS-12: Rapid Deactivate Then Reactivate

**Precondition:** Active custom role "Reviewer" assigned to 2 users.

1. Admin deactivates "Reviewer" — succeeds
2. Admin immediately reactivates "Reviewer"

**Expected Result:** Role transitions Active → Deactivated → Active. Both actions succeed. Two audit events recorded (deactivated, then reactivated). Role is Active with all assignments effective.

### TS-13: Deactivation Impact on Active User Sessions

**Precondition:** Active custom role "Agent" assigned to 5 users currently logged in.

1. Admin deactivates "Agent"
2. An active agent user attempts an action that requires Agent role permissions

**Expected Result:** The access check at the time of the action excludes the "Agent" role's permissions. The user's access is determined by their remaining active roles. No session invalidation or forced logout occurs.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-03.1.01 | Custom roles must be creatable (for deactivating custom roles) | Yes — cannot deactivate a custom role that doesn't exist |
| FE-FND-03.0 (Seed Roles) | Seed roles must exist (for deactivating seed roles) | Yes — seed roles are created during initialization |
| FE-FND-03.2 (Permission Assignment) | Lockout prevention needs to evaluate which roles have role management permissions | Yes — must know which permissions are assigned to which roles |

**Constraints:**

- Deactivation is reversible — preserved-but-inactive model (FE-FND-03.1 Decision 1)
- Deactivated roles are not available for new user or group assignment
- Both seed and custom roles can be deactivated
- Deactivation does not modify the role's name, description, type, protected flag, or permission assignments
- Lockout prevention ensures at least one active role with role management permissions is always assigned to an active user
- Flat roles — no cascading deactivation behavior (INV-4)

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

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin deactivates and reactivates roles (both seed and custom). Deactivation uses preserved-but-inactive model — assignments preserved, permissions excluded from resolution, reactivation restores access. Deactivation requires confirmation prompt showing role name, type, assignment counts, and impact statement. Reactivation does not require confirmation. Deactivated roles are not available for new user/group assignment. Lockout prevention blocks deactivation of the last role providing role management access. Main flow: select role → confirm → deactivate → permissions excluded. 3 alternate flows (reactivate, cancel, zero assignments). 4 failure flows (lockout prevention, system error deactivation, system error reactivation, concurrent conflict). 2 state transitions (Active↔Deactivated). 5 audit events (deactivated, reactivated, lockout blocked, system error ×2). 3 analytics events (deactivated, reactivated, lockout triggered). No PII. 4 edge cases (last admin role, active sessions, rapid toggle, deactivated user assignments). 13 test scenarios. 16/16 quality checklist passed.
