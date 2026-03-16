# Story Title & Metadata

**Story ID:** US-FND-02.2.01
**Epic:** User Management (EP-FND-02)
**Feature:** User Role & Group Assignment (FE-FND-02.2)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (validates selections, enforces active-user check, saves assignments, updates effective permissions)

---

# User Story

As a **Platform Admin**,
I want **to assign one or more roles directly to an existing user**,
So that **the user's effective permissions are expanded immediately to match their current responsibilities on the platform**.

**Success Definition:**
The admin selects roles from the available active roles, the system saves the direct assignments, and the updated roles are reflected immediately in the user's assignment view — confirming the user now has the additional permissions.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to manage user assignments
- Target user record exists with Active status (deactivated users are blocked by the deactivated-user prevention story)
- At least one active role exists in the system (seed roles — Admin, Agent, End-User — established via EP-FND-03)
- The user already has at least one directly assigned role (from creation)

---

# Out of Scope / Not Covered

- Initial role selection at user creation — handled by the user creation story; this story handles all subsequent direct role additions
- Removing a directly assigned role from a user — handled by the removal story within this feature
- Adding a user to groups (group membership assignment) — handled by the group assignment story within this feature
- Detailed read-only assignment view specification (full display of direct roles, group memberships, and inherited roles with source attribution) — the assignment view is displayed here for context, but the complete display specification is owned by the view assignments story

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin navigates to the user's assignment management view from the user's profile
2. System displays the user's current assignments for context: directly assigned roles and group-inherited roles with source group attribution (read-only)
3. Admin initiates the role assignment action
4. System presents a multi-select list of available active roles — roles already directly assigned to this user are excluded; roles inherited from a group but not directly assigned are included with an "(inherited from [Group Name])" indicator; deactivated roles are excluded entirely
5. Admin selects one or more roles from the available list
6. Admin confirms the assignment
7. System validates: target user is still Active, all selected roles are still active, none of the selected roles have been directly assigned since the list was loaded
8. All validations pass — system saves the new direct role assignments
9. System displays a success confirmation indicating which roles were assigned
10. The assignment view updates to show the newly assigned roles in the directly assigned section; effective permissions are updated on the next permission check

**End State:**
- The selected roles are now directly assigned to the user, in addition to any previously assigned roles
- The assignment view reflects the updated directly assigned roles
- If any newly assigned role was also inherited from a group, both sources are now reflected — the role will persist even if the user is later removed from that group
- The admin sees a success confirmation and can proceed to assign additional roles, assign groups, or return to the user's profile

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Role Already Inherited from a Group

**Trigger Condition:**
- Admin selects a role that the user already inherits from a group membership

**Flow:**
1. The role appears in the available list with "(inherited from [Group Name])" indicator
2. Admin selects the role (along with any other roles)
3. Flow continues from Main Flow step 6

**End State:**
- The role now has two sources: direct assignment and group inheritance. Removing the user from the group later will not revoke this role since the direct assignment remains. The assignment view reflects both sources.

### Alternate Flow B — No Available Roles to Assign

**Trigger Condition:**
- All active roles in the system are already directly assigned to the user

**Flow:**
1. Admin initiates the role assignment action
2. System displays: "All available roles are already assigned to this user."
3. Admin cannot select any roles — the confirm action is not available
4. Admin returns to the assignment view

**End State:**
- No change to the user's assignments. Admin is informed no additional roles are available.

---

## Failure & Recovery Flows

### Failure Scenario — Deactivated User

**Trigger Condition:**
- Target user is in Deactivated status when the admin navigates to the assignment management view

**System Behavior (Functional):**
- Assignment actions are blocked before any modification — enforced by the deactivated-user prevention story
- The assignment management view is displayed in read-only mode

**User Experience (User-Facing):**
- All management actions (assign roles, assign groups, remove assignments) are disabled
- The admin sees the user's current assignments for reference but cannot modify them

**Recovery / Retry Behavior:**
- No recovery — the user must be in Active status for assignment changes. Reactivation is out of prototype scope.

### Failure Scenario — Role Deactivated Between Selection and Save

**Trigger Condition:**
- Admin selects one or more roles, but between selection and save, another admin deactivates one or more of those roles

**System Behavior (Functional):**
- System validates at save time that all selected roles are active
- If any selected role has been deactivated, the entire submission is rejected — no partial save
- The user's existing role assignments remain unchanged

**User Experience (User-Facing):**
- Message: "One or more selected roles are no longer available. Please update your selection."
- Displayed as a form-level banner above the role selection
- The role selection list is refreshed to show only currently active and unassigned roles
- Previous selections are cleared

**Recovery / Retry Behavior:**
- Admin reviews the refreshed list, selects available roles, and resubmits

### Failure Scenario — User Deactivated Between Page Load and Save

**Trigger Condition:**
- Admin loads the assignment view for an Active user, but another admin deactivates the user before the role assignment is saved

**System Behavior (Functional):**
- System validates user status at save time
- If the user has been deactivated, the submission is rejected — no assignments saved

**User Experience (User-Facing):**
- Message: "This user has been deactivated. Assignment changes are no longer permitted."
- Displayed as a form-level banner
- All assignment actions are disabled

**Recovery / Retry Behavior:**
- No recovery — the user has been deactivated. Admin returns to the user's profile or the directory.

### Failure Scenario — System Error During Save

**Trigger Condition:**
- System encounters an unexpected error while saving the role assignments

**System Behavior (Functional):**
- No assignments are saved — the user's existing roles remain unchanged

**User Experience (User-Facing):**
- Message: "Unable to save role assignments. Please try again."
- Displayed as a form-level banner above the role selection
- The role selection is preserved so the admin does not need to re-select

**Recovery / Retry Behavior:**
- Admin retries the submission
- If the problem persists, admin contacts system support

### Failure Scenario — Role Already Directly Assigned (Concurrent Admin)

**Trigger Condition:**
- Another admin assigns the same role to the same user between page load and save — the role was unassigned when the list loaded but is now directly assigned

**System Behavior (Functional):**
- System detects that one or more selected roles are already directly assigned at save time
- Already-assigned roles are excluded from the operation — remaining selections are saved normally
- If all selected roles are already assigned, no save occurs

**User Experience (User-Facing):**
- If partial save: success confirmation indicates which roles were newly assigned, with a note: "Some selected roles were already assigned to this user."
- If all already assigned: "All selected roles are already assigned to this user." displayed as an informational banner — no error, since the intended outcome is achieved
- The assignment view refreshes to reflect the current state

**Recovery / Retry Behavior:**
- No recovery needed — the intended outcome (user has the roles) is achieved regardless of which admin completed the assignment

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Role(s) | Selection | Yes (min 1) | — | No default selection | — | Multi-select from available active roles not already directly assigned to this user. Roles inherited from groups but not directly assigned appear with "(inherited from [Group Name])" indicator. Deactivated roles excluded from the list. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Role(s) | No role selected when admin confirms | Select at least one role to assign. | Inline below role selection |
| V-02 | Role(s) | One or more selected roles are no longer active at save time | One or more selected roles are no longer available. Please update your selection. | Form-level banner |
| V-03 | User status | Target user has been deactivated at save time | This user has been deactivated. Assignment changes are no longer permitted. | Form-level banner |

### Validation Timing

- **On submit:** V-01 (at least one role selected), V-02 (roles still active — server-side), V-03 (user still active — server-side)
- No on-blur validation — role selection is from a defined list, not free-text input

---

## Limits & Thresholds

No system-level limits apply to this story. Role assignment is restricted to authenticated Platform Admins — no public-facing surface. No rate limiting for prototype scope.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| User has N directly assigned roles | User has N + M directly assigned roles (M roles added) | Admin confirms role assignment and system saves successfully | Assignment view shows the newly assigned roles in the directly assigned section; success confirmation displayed |

---

## Notifications

No notifications in this story. Role assignment changes do not trigger email or in-app notifications.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Roles assigned to user | Admin confirms and system saves new direct role assignments (Main Flow step 8) | Actor (admin who assigned), target user, roles assigned (names), assignment type (direct), timestamp | No PII in role assignment events — user referenced by organizational identity |
| Role assignment failed — role unavailable | Selected role deactivated between selection and save | Actor (admin), target user, attempted roles, reason (role no longer active), timestamp | No PII |
| Role assignment failed — user deactivated | User deactivated between page load and save | Actor (admin), target user, reason (user deactivated), timestamp | No PII |
| Role assignment failed — system error | System error during save | Actor (admin), target user, error context (system error), timestamp | No PII |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Role assignment initiated | Admin opens the role assignment selection (Main Flow step 3) | Admin engagement with role management — how often admins expand user permissions post-creation | Role management adoption, assignment funnel entry |
| Role assignment submitted | Admin confirms the role assignment (Main Flow step 6) | Assignment attempt — tracks submission volume vs. completion | Assignment funnel, submission-to-success rate |
| Role assignment succeeded | Roles saved successfully (Main Flow step 8) | Successful permission expansion — platform governance signal | Roles assigned per user, assignment frequency, role distribution across users |
| Role assignment failed | Validation or system error prevents assignment | Assignment friction — identifies common blockers (deactivated roles, concurrent edits) | Assignment failure rate, failure reason breakdown |
| Group-inherited role directly assigned | Admin directly assigns a role already inherited from a group (Alternate Flow A) | Dual-source assignment pattern — admins proactively securing role persistence independent of group membership | Dual-source assignment frequency, governance patterns |

---

## Data Lifecycle

No PII or sensitive data created by this story. Role assignments are organizational data (which roles a user holds), not personal data. The user's identity is referenced but not created or modified by this story.

---

## Edge Cases & Handling

### Edge Case 1 — Double-Click on Confirm

**Scenario:** Admin clicks the confirm action twice in rapid succession, potentially triggering duplicate assignment operations.

**System Behavior:** The confirm action is disabled after the first click to prevent duplicate processing. Only one assignment operation is processed.

**User Experience:** The confirm action becomes non-interactive after the first click and shows a processing indicator. If the assignment succeeds, the success confirmation is displayed. If it fails, the confirm action is re-enabled and the error is displayed.

### Edge Case 2 — Concurrent Role Assignment by Two Admins (Different Roles)

**Scenario:** Two admins simultaneously assign different roles to the same user. Both validations pass because neither operation conflicts.

**System Behavior:** Both operations succeed independently. Each admin's role selections are saved. The user ends up with roles from both operations.

**User Experience:** Each admin sees their own success confirmation. The assignment view reflects all assigned roles from both operations.

### Edge Case 3 — Browser Navigation Away from Unsaved Selection

**Scenario:** Admin has selected roles in the role assignment list but navigates away before confirming.

**System Behavior:** The system prompts the admin to prevent accidental loss of the selection.

**User Experience:** Browser-standard confirmation: "You have unsaved changes. Are you sure you want to leave?" Admin can stay and continue, or leave and lose the selection. No assignments are saved until confirmed.

---

## Accessibility Notes

- **Focus management:** When the assignment management view loads, focus is placed on the primary action area. After initiating role assignment, focus moves to the role selection list. After successful assignment, focus moves to the success confirmation. After a form-level error (role unavailable, user deactivated, system error), focus moves to the error banner. When "All available roles are already assigned" is displayed, focus moves to that message.
- **Screen reader announcements:** Role selection changes are announced (number of roles selected updates dynamically). The "(inherited from [Group Name])" indicator is read as part of the role label for applicable roles. Success confirmation is announced when displayed. Error messages (form-level banners) are announced when they appear. The processing state after confirm is announced ("Assigning roles..."). The "no available roles" message is announced.
- **Keyboard interaction:** Tab moves through the assignment view, role assignment action, role selection list, and confirm action. Role multi-select supports keyboard navigation (arrow keys to browse roles, space to toggle selection). Enter activates the confirm action. Escape cancels the role selection and returns to the assignment view. Standard form keyboard patterns — no story-specific custom interactions.
- **Visual indicators:** Selected roles in the multi-select are visually distinct without relying on color alone (checkmark or similar indicator). The "(inherited from [Group Name])" indicator uses text, not color. Error states use text and a border or icon change, not color alone. The processing state of the confirm action is visually distinguishable without relying on color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can navigate to the assignment management view from a user's profile and see current directly assigned roles and group-inherited roles with source attribution
- Admin can initiate role assignment and see a multi-select list of available active roles not already directly assigned to the user
- Roles inherited from a group but not directly assigned appear in the list with "(inherited from [Group Name])" indicator
- Deactivated roles are excluded from the available role list
- Admin can select one or more roles and confirm the assignment
- Submitting with no role selected displays "Select at least one role to assign." inline below the role selection
- After successful assignment, the new roles appear in the directly assigned section of the assignment view immediately
- Effective permissions are updated on the next permission check — no delay, no manual refresh
- Directly assigning a role already inherited from a group creates a dual-source assignment — both sources are reflected in the assignment view
- If all active roles are already directly assigned, the system displays "All available roles are already assigned to this user." and the confirm action is not available
- Assignment changes for deactivated users are blocked — all management actions are disabled
- A role deactivated between selection and save causes the submission to be rejected with a clear message and refreshed role list
- A user deactivated between page load and save causes the submission to be rejected with a clear message
- Double-clicking confirm does not create duplicate assignments
- Concurrent assignment of the same role by another admin is handled gracefully — the role is not duplicated, and the admin is informed

## Non-Functional Acceptance Criteria

- Assignment management view loads within 1 second
- Role selection list loads within 1 second
- Role assignment saves and confirms within 2 seconds (user-perceived, from confirm to success confirmation)
- Focus management follows accessibility notes — role selection on initiation, success confirmation after save, error banner after failure
- Screen reader users can complete the entire role assignment flow using keyboard only

---

## Test Scenarios

### TS-01: Assign Single Role (Happy Path)

**Precondition:** Platform Admin is signed in. User "Jane Smith" exists with Active status and "Agent" role directly assigned. Role "End-User" exists and is active.

1. Admin navigates to Jane Smith's profile
2. Admin opens the assignment management view
3. Admin sees "Agent" listed as a directly assigned role
4. Admin initiates the role assignment action
5. Admin sees "End-User" in the available role list (and any other active roles not directly assigned)
6. Admin selects "End-User"
7. Admin confirms the assignment

**Expected Result:** "End-User" is now directly assigned to Jane Smith. Assignment view shows both "Agent" and "End-User" as directly assigned roles. Success confirmation displayed. Audit event recorded for role assignment.

### TS-02: Assign Multiple Roles

**Precondition:** Platform Admin is signed in. User "John Doe" has "End-User" role. Roles "Agent" and "Senior Agent" (custom) exist and are active.

1. Admin navigates to John Doe's assignment management view
2. Admin initiates role assignment
3. Admin selects both "Agent" and "Senior Agent"
4. Admin confirms

**Expected Result:** Both "Agent" and "Senior Agent" added as directly assigned roles. Assignment view shows all three roles. Success confirmation indicates both roles were assigned.

### TS-03: Assign Role Already Inherited from Group

**Precondition:** User "Jane Smith" has "Agent" role directly assigned. Jane is a member of "Support Group A" which has "Tier-1 Support" role assigned to it. "Tier-1 Support" appears as a group-inherited role.

1. Admin opens Jane Smith's role assignment
2. Admin sees "Tier-1 Support" in the available list with "(inherited from Support Group A)" indicator
3. Admin selects "Tier-1 Support"
4. Admin confirms

**Expected Result:** "Tier-1 Support" is now both directly assigned and inherited from "Support Group A". Assignment view shows the role in both sections. If Jane is later removed from "Support Group A", the direct assignment ensures "Tier-1 Support" is retained.

### TS-04: No Available Roles to Assign

**Precondition:** User "John Doe" already has all active roles in the system directly assigned.

1. Admin opens John Doe's role assignment
2. System displays "All available roles are already assigned to this user."

**Expected Result:** No roles available for selection. Confirm action is not available. Admin returns to the assignment view.

### TS-05: Deactivated User — Assignment Blocked

**Precondition:** User "Former Employee" is in Deactivated status.

1. Admin navigates to the deactivated user's profile
2. Admin opens the assignment management view

**Expected Result:** Assignment view is read-only. All management actions (assign roles, assign groups, remove assignments) are disabled. Current assignments are visible for reference.

### TS-06: No Role Selected (Validation)

**Precondition:** Platform Admin has opened the role assignment for an active user. Roles are available.

1. Admin initiates role assignment
2. Admin does not select any roles
3. Admin attempts to confirm

**Expected Result:** Inline error "Select at least one role to assign." displayed below the role selection. No assignment saved.

### TS-07: Role Deactivated Between Selection and Save

**Precondition:** Admin opens role assignment. "Custom Role" is active and selected. Another admin deactivates "Custom Role" before submission.

1. Admin selects "Custom Role"
2. Admin confirms the assignment

**Expected Result:** Form-level banner: "One or more selected roles are no longer available. Please update your selection." Role list refreshed — "Custom Role" no longer appears. No assignments saved. Previous selections cleared.

### TS-08: User Deactivated Between Page Load and Save

**Precondition:** Admin loads assignment view for active user "Jane Smith". Another admin deactivates Jane Smith before the role assignment is saved.

1. Admin selects a role
2. Admin confirms the assignment

**Expected Result:** Form-level banner: "This user has been deactivated. Assignment changes are no longer permitted." All assignment actions disabled. No assignments saved.

### TS-09: System Error During Save

**Precondition:** Admin has selected valid roles for an active user. System encounters an error during save.

1. Admin selects one or more roles
2. Admin confirms
3. System fails during save

**Expected Result:** Form-level banner: "Unable to save role assignments. Please try again." Role selection preserved. Confirm action re-enabled. No assignments saved. User's existing roles unchanged.

### TS-10: Double-Click Prevention

**Precondition:** Admin has selected valid roles for an active user.

1. Admin clicks the confirm action twice rapidly

**Expected Result:** Only one assignment operation is processed. Roles assigned once — no duplicates. Confirm action disabled after first click with processing indicator.

### TS-11: Concurrent Assignment — Same Role by Another Admin

**Precondition:** Two admins (Admin A and Admin B) both open the role assignment view for the same user. Both see "Reviewer" as available.

1. Admin A selects "Reviewer" and confirms — assignment succeeds
2. Admin B selects "Reviewer" and confirms

**Expected Result:** Admin B sees informational message: "All selected roles are already assigned to this user." No duplicate assignment created. The user has "Reviewer" assigned once.

### TS-12: Browser Navigation Away from Unsaved Selection

**Precondition:** Admin has selected roles but has not yet confirmed.

1. Admin navigates away (back button, closes tab, or clicks a navigation link)

**Expected Result:** Browser-standard confirmation: "You have unsaved changes. Are you sure you want to leave?" Admin can stay or leave. No assignments saved if admin leaves.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| EP-FND-03 (Role & Permission Management, FE-FND-03.0) | Active roles (at minimum seed roles: Admin, Agent, End-User) must exist for selection | Yes — cannot assign roles that don't exist |
| US-FND-02.1.01 | User records with Active status and at least one directly assigned role must exist | Yes — no users to assign roles to without creation |
| US-FND-02.1.06 | Deactivated-user prevention story blocks assignment changes on deactivated users | No — assignment functions without the prevention gate, but deactivated users should be blocked |
| US-FND-02.2.04 | View assignments story specifies the full assignment display; this story shows assignment context but relies on the view story for complete display specification | No — this story includes contextual display sufficient for the assignment flow |
| EP-FND-03, FE-FND-03.3 (Permission Resolution) | Effective permission recalculation after role changes | No — assignments are saved regardless; permission resolution operates independently |

**Constraints:**

- Only Platform Admins can assign roles to users
- Assignment changes take effect immediately — no approval workflow in prototype scope
- Roles are consumed, not managed — this story does not create, edit, or deactivate roles
- Deactivated users cannot have roles assigned (enforced by the deactivated-user prevention story)
- Adding roles is always additive — it expands effective permissions, never reduces them (INV-3)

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin assigns one or more roles directly to an existing user to expand their effective permissions. Main flow: admin navigates to assignment management from user profile → sees current assignments (direct and group-inherited) → initiates role assignment → selects from available active roles (excluding already directly assigned; group-inherited roles shown with source indicator) → confirms → system validates user active and roles active → saves → success confirmation and assignment view updated → effective permissions updated on next check. 2 alternate flows (role already inherited from group creating dual-source assignment; no available roles to assign). 5 failure flows (deactivated user blocked, role deactivated between selection and save, user deactivated between load and save, system error, concurrent same-role assignment by another admin). 1 field (role multi-select). 3 validation rules with on-submit timing. 1 state transition. No notifications. 4 audit events (assignment succeeded, role unavailable, user deactivated, system error). 5 analytics events (initiated, submitted, succeeded, failed, dual-source assignment). No PII created. 3 edge cases (double-click, concurrent different-role assignment, browser navigation away). 12 test scenarios. 16/16 quality checklist passed.
