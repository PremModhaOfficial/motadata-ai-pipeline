# Story Title & Metadata

**Story ID:** US-FND-02.2.02
**Epic:** User Management (EP-FND-02)
**Feature:** User Role & Group Assignment (FE-FND-02.2)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (validates selections, enforces active-user check, saves memberships, triggers role inheritance update)

---

# User Story

As a **Platform Admin**,
I want **to add an existing user to one or more groups**,
So that **the user inherits the groups' roles additively, expanding their effective permissions to align with their team responsibilities without requiring individual role assignments**.

**Success Definition:**
The admin selects groups from the available active groups, the system saves the memberships, and the user's assignment view immediately reflects the new group memberships along with any roles inherited from those groups — with clear source attribution identifying which group each inherited role comes from.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to manage user assignments
- Target user record exists with Active status (deactivated users are blocked by the deactivated-user prevention story)
- At least one active group exists in the system (groups established via EP-FND-04)

---

# Out of Scope / Not Covered

- Removing a user from a group — handled by the removal story within this feature; this story handles adding group memberships only
- Assigning roles to a group (determining which roles group members inherit) — handled by EP-FND-04 (Group Management); this story consumes groups with their current role assignments
- Direct role assignment to a user — handled by the direct role assignment story within this feature
- Detailed read-only assignment view specification — the assignment view is displayed here for context, but the complete display specification is owned by the view assignments story

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin navigates to the user's assignment management view from the user's profile
2. System displays the user's current assignments for context: directly assigned roles, group memberships (with each group's name), and group-inherited roles with source group attribution (read-only)
3. Admin initiates the group assignment action
4. System presents a multi-select list of available active groups — groups the user is already a member of are excluded; each group entry displays the group name, a brief description (truncated beyond 100 characters with an ellipsis), and the number of roles currently assigned to the group (e.g., "3 roles") or "(no roles)" if the group has no roles assigned; deleted or inactive groups are excluded entirely
5. Admin selects one or more groups from the available list
6. Admin confirms the assignment
7. System validates: target user is still Active, all selected groups are still active, user is not already a member of any selected group
8. All validations pass — system saves the new group memberships
9. System displays a success confirmation indicating which groups the user was added to
10. The assignment view updates: new group memberships appear in the group memberships section; roles inherited from the new groups appear in the group-inherited roles section with source group attribution (e.g., "Tier-1 Support — inherited from Support Group A"); effective permissions are updated on the next permission check

**End State:**
- The user is now a member of the selected groups, in addition to any existing group memberships
- The assignment view reflects the new group memberships and any newly inherited roles with source group attribution
- The user's effective permissions include all roles inherited from the new groups (additive — INV-3)
- The admin sees a success confirmation and can proceed to assign additional groups, assign roles directly, or return to the user's profile

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Group with No Roles Assigned

**Trigger Condition:**
- Admin selects a group that has no roles currently assigned to it

**Flow:**
1. The group appears in the available list with "(no roles)" displayed in place of the role count
2. Admin selects the group (along with any other groups)
3. Flow continues from Main Flow step 6

**End State:**
- The user is now a member of the group. No role inheritance occurs because the group has no roles. The group appears in the group memberships section of the assignment view. The group-inherited roles section shows no roles for this group. When roles are later assigned to the group (via group management), the user will inherit them automatically.

### Alternate Flow B — No Available Groups to Assign

**Trigger Condition:**
- The user is already a member of all active groups in the system

**Flow:**
1. Admin initiates the group assignment action
2. System displays: "This user is already a member of all available groups."
3. Admin cannot select any groups — the confirm action is not available
4. Admin returns to the assignment view

**End State:**
- No change to the user's group memberships. Admin is informed no additional groups are available.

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

### Failure Scenario — Group Deleted or Deactivated Between Selection and Save

**Trigger Condition:**
- Admin selects one or more groups, but between selection and save, another admin deletes or deactivates one or more of those groups

**System Behavior (Functional):**
- System validates at save time that all selected groups are still active
- If any selected group has been deleted or deactivated, the entire submission is rejected — no partial save
- The user's existing group memberships remain unchanged

**User Experience (User-Facing):**
- Message: "One or more selected groups are no longer available. Please update your selection."
- Displayed as a form-level banner above the group selection
- The group selection list is refreshed to show only currently active groups the user is not a member of
- Previous selections are cleared

**Recovery / Retry Behavior:**
- Admin reviews the refreshed list, selects available groups, and resubmits

### Failure Scenario — User Deactivated Between Page Load and Save

**Trigger Condition:**
- Admin loads the assignment view for an Active user, but another admin deactivates the user before the group assignment is saved

**System Behavior (Functional):**
- System validates user status at save time
- If the user has been deactivated, the submission is rejected — no memberships saved

**User Experience (User-Facing):**
- Message: "This user has been deactivated. Assignment changes are no longer permitted."
- Displayed as a form-level banner
- All assignment actions are disabled

**Recovery / Retry Behavior:**
- No recovery — the user has been deactivated. Admin returns to the user's profile or the directory.

### Failure Scenario — System Error During Save

**Trigger Condition:**
- System encounters an unexpected error while saving the group memberships

**System Behavior (Functional):**
- No memberships are saved — the user's existing group memberships remain unchanged

**User Experience (User-Facing):**
- Message: "Unable to save group assignments. Please try again."
- Displayed as a form-level banner above the group selection
- The group selection is preserved so the admin does not need to re-select

**Recovery / Retry Behavior:**
- Admin retries the submission
- If the problem persists, admin contacts system support

### Failure Scenario — User Already a Member (Concurrent Admin)

**Trigger Condition:**
- Another admin adds the user to the same group between page load and save — the user was not a member when the list loaded but is now

**System Behavior (Functional):**
- System detects that the user is already a member of one or more selected groups at save time
- Already-member groups are excluded from the operation — remaining selections are saved normally
- If all selected groups already have the user as a member, no save occurs

**User Experience (User-Facing):**
- If partial save: success confirmation indicates which groups the user was newly added to, with a note: "This user was already a member of some selected groups."
- If all already members: "This user is already a member of all selected groups." displayed as an informational banner — no error, since the intended outcome is achieved
- The assignment view refreshes to reflect the current state

**Recovery / Retry Behavior:**
- No recovery needed — the intended outcome (user is in the groups) is achieved regardless of which admin completed the assignment

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Group(s) | Selection | Yes (min 1) | — | No default selection | — | Multi-select from available active groups where the user is not already a member. Each group entry displays: group name, brief description (truncated beyond 100 characters with ellipsis), and role count (e.g., "3 roles") or "(no roles)" if the group has zero roles. Deleted and inactive groups excluded from the list. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Group(s) | No group selected when admin confirms | Select at least one group to assign. | Inline below group selection |
| V-02 | Group(s) | One or more selected groups are no longer active at save time | One or more selected groups are no longer available. Please update your selection. | Form-level banner |
| V-03 | User status | Target user has been deactivated at save time | This user has been deactivated. Assignment changes are no longer permitted. | Form-level banner |

### Validation Timing

- **On submit:** V-01 (at least one group selected), V-02 (groups still active — server-side), V-03 (user still active — server-side)
- No on-blur validation — group selection is from a defined list, not free-text input

---

## Limits & Thresholds

No system-level limits apply to this story. Group assignment is restricted to authenticated Platform Admins — no public-facing surface. No rate limiting for prototype scope.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| User is a member of N groups | User is a member of N + M groups (M memberships added) | Admin confirms group assignment and system saves successfully | Assignment view shows the new group memberships and any inherited roles with source attribution; success confirmation displayed |

---

## Notifications

No notifications in this story. Group membership changes do not trigger email or in-app notifications.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| User added to groups | Admin confirms and system saves new group memberships (Main Flow step 8) | Actor (admin who assigned), target user, groups added (names), roles inherited from each group (names), timestamp | No PII in group assignment events — user referenced by organizational identity |
| Group assignment failed — group unavailable | Selected group deleted or deactivated between selection and save | Actor (admin), target user, attempted groups, reason (group no longer active), timestamp | No PII |
| Group assignment failed — user deactivated | User deactivated between page load and save | Actor (admin), target user, reason (user deactivated), timestamp | No PII |
| Group assignment failed — system error | System error during save | Actor (admin), target user, error context (system error), timestamp | No PII |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Group assignment initiated | Admin opens the group assignment selection (Main Flow step 3) | Admin engagement with group management — how often admins use groups for permission management vs. direct role assignment | Group management adoption, assignment funnel entry, group vs. direct role usage ratio |
| Group assignment submitted | Admin confirms the group assignment (Main Flow step 6) | Assignment attempt — tracks submission volume vs. completion | Assignment funnel, submission-to-success rate |
| Group assignment succeeded | Memberships saved successfully (Main Flow step 8) | Successful group onboarding — team structure signal | Groups per user, assignment frequency, group membership distribution, average group size growth |
| Group assignment failed | Validation or system error prevents assignment | Assignment friction — identifies common blockers | Assignment failure rate, failure reason breakdown |
| Empty group assigned | Admin adds user to a group with no roles (Alternate Flow A) | Preparatory group assignment — admin structuring team membership before role assignment to the group | Empty group assignment frequency, time-to-first-role on those groups |

---

## Data Lifecycle

No PII or sensitive data created by this story. Group memberships are organizational data (which groups a user belongs to), not personal data. The user's identity is referenced but not created or modified by this story.

---

## Edge Cases & Handling

### Edge Case 1 — Double-Click on Confirm

**Scenario:** Admin clicks the confirm action twice in rapid succession, potentially triggering duplicate membership operations.

**System Behavior:** The confirm action is disabled after the first click to prevent duplicate processing. Only one membership operation is processed.

**User Experience:** The confirm action becomes non-interactive after the first click and shows a processing indicator. If the assignment succeeds, the success confirmation is displayed. If it fails, the confirm action is re-enabled and the error is displayed.

### Edge Case 2 — Group's Roles Changed Between Selection and Save

**Scenario:** Admin views the group selection list showing "Support Group A (3 roles)". Between selection and save, another admin adds or removes roles from Support Group A, changing it to 4 roles or 2 roles.

**System Behavior:** The system saves the group membership based on the group's identity, not the role snapshot shown at selection time. The user inherits whatever roles the group has at the time of the next permission check — which may differ from what was displayed during selection.

**User Experience:** The admin sees the group's role count as it was when the list loaded. After save, the assignment view reflects the group's current roles (which may differ from the selection-time count). No error — this is expected behavior; group role composition is managed separately in group management.

### Edge Case 3 — Concurrent Group Assignment by Two Admins (Different Groups)

**Scenario:** Two admins simultaneously add the same user to different groups. Both validations pass because neither operation conflicts.

**System Behavior:** Both operations succeed independently. Each admin's group selections are saved. The user ends up with memberships from both operations.

**User Experience:** Each admin sees their own success confirmation. The assignment view reflects all group memberships from both operations.

### Edge Case 4 — Browser Navigation Away from Unsaved Selection

**Scenario:** Admin has selected groups in the group assignment list but navigates away before confirming.

**System Behavior:** The system prompts the admin to prevent accidental loss of the selection.

**User Experience:** Browser-standard confirmation: "You have unsaved changes. Are you sure you want to leave?" Admin can stay and continue, or leave and lose the selection. No memberships are saved until confirmed.

---

## Accessibility Notes

- **Focus management:** When the assignment management view loads, focus is placed on the primary action area. After initiating group assignment, focus moves to the group selection list. After successful assignment, focus moves to the success confirmation. After a form-level error (group unavailable, user deactivated, system error), focus moves to the error banner. When "This user is already a member of all available groups" is displayed, focus moves to that message.
- **Screen reader announcements:** Group selection changes are announced (number of groups selected updates dynamically). Each group entry is read with its name, description, and role count (e.g., "Support Group A, Handles tier-1 support tickets, 3 roles" or "Empty Group, No description, no roles"). Success confirmation is announced when displayed. Error messages (form-level banners) are announced when they appear. The processing state after confirm is announced ("Assigning groups..."). The "no available groups" message is announced.
- **Keyboard interaction:** Tab moves through the assignment view, group assignment action, group selection list, and confirm action. Group multi-select supports keyboard navigation (arrow keys to browse groups, space to toggle selection). Enter activates the confirm action. Escape cancels the group selection and returns to the assignment view. Standard form keyboard patterns — no story-specific custom interactions.
- **Visual indicators:** Selected groups in the multi-select are visually distinct without relying on color alone (checkmark or similar indicator). The "(no roles)" indicator uses text, not color. Error states use text and a border or icon change, not color alone. The processing state of the confirm action is visually distinguishable without relying on color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can navigate to the assignment management view from a user's profile and see current group memberships and group-inherited roles with source attribution
- Admin can initiate group assignment and see a multi-select list of available active groups the user is not already a member of
- Each group in the selection list displays its name, brief description (truncated beyond 100 characters), and role count or "(no roles)"
- Deleted and inactive groups are excluded from the available group list
- Admin can select one or more groups and confirm the assignment
- Submitting with no group selected displays "Select at least one group to assign." inline below the group selection
- After successful assignment, the new group memberships appear in the group memberships section of the assignment view immediately
- Roles inherited from the newly assigned groups appear in the group-inherited roles section with source group attribution
- Effective permissions are updated on the next permission check — no delay, no manual refresh
- Adding a user to a group with no roles creates the membership with no role inheritance; when roles are later assigned to the group, the user inherits them automatically
- If the user is already a member of all active groups, the system displays "This user is already a member of all available groups." and the confirm action is not available
- Assignment changes for deactivated users are blocked — all management actions are disabled
- A group deleted or deactivated between selection and save causes the entire submission to be rejected with a clear message and refreshed group list
- A user deactivated between page load and save causes the submission to be rejected with a clear message
- Double-clicking confirm does not create duplicate memberships
- Concurrent addition to the same group by another admin is handled gracefully — no duplicate membership, admin is informed

## Non-Functional Acceptance Criteria

- Assignment management view loads within 1 second
- Group selection list (with name, description, and role count) loads within 1 second
- Group assignment saves and confirms within 2 seconds (user-perceived, from confirm to success confirmation)
- Focus management follows accessibility notes — group selection on initiation, success confirmation after save, error banner after failure
- Screen reader users can complete the entire group assignment flow using keyboard only

---

## Test Scenarios

### TS-01: Assign Single Group (Happy Path)

**Precondition:** Platform Admin is signed in. User "Jane Smith" exists with Active status. Group "Support Group A" exists, is active, and has "Tier-1 Support" role assigned. Jane is not a member of "Support Group A".

1. Admin navigates to Jane Smith's profile
2. Admin opens the assignment management view
3. Admin initiates the group assignment action
4. Admin sees "Support Group A" in the available list with description and "1 role"
5. Admin selects "Support Group A"
6. Admin confirms the assignment

**Expected Result:** Jane Smith is now a member of "Support Group A". Assignment view shows "Support Group A" in group memberships. "Tier-1 Support — inherited from Support Group A" appears in the group-inherited roles section. Success confirmation displayed. Audit event recorded for group assignment with inherited role captured.

### TS-02: Assign Multiple Groups

**Precondition:** Platform Admin is signed in. User "John Doe" has no group memberships. Groups "Support Group A" (2 roles) and "Escalation Team" (1 role) exist and are active.

1. Admin navigates to John Doe's assignment management view
2. Admin initiates group assignment
3. Admin selects both "Support Group A" and "Escalation Team"
4. Admin confirms

**Expected Result:** John Doe is now a member of both groups. Assignment view shows both groups in the group memberships section. Inherited roles from each group appear with their respective source attribution. Success confirmation indicates both groups were assigned.

### TS-03: Assign Group with No Roles

**Precondition:** Group "New Team" exists and is active but has no roles assigned. User "Jane Smith" is not a member.

1. Admin opens Jane Smith's group assignment
2. Admin sees "New Team" in the available list with "(no roles)"
3. Admin selects "New Team"
4. Admin confirms

**Expected Result:** Jane Smith is now a member of "New Team". Assignment view shows "New Team" in group memberships. No inherited roles appear for this group. When roles are later assigned to "New Team", Jane will inherit them automatically.

### TS-04: No Available Groups to Assign

**Precondition:** User "John Doe" is already a member of all active groups in the system.

1. Admin opens John Doe's group assignment
2. System displays "This user is already a member of all available groups."

**Expected Result:** No groups available for selection. Confirm action is not available. Admin returns to the assignment view.

### TS-05: Deactivated User — Assignment Blocked

**Precondition:** User "Former Employee" is in Deactivated status.

1. Admin navigates to the deactivated user's profile
2. Admin opens the assignment management view

**Expected Result:** Assignment view is read-only. All management actions (assign roles, assign groups, remove assignments) are disabled. Current assignments are visible for reference.

### TS-06: No Group Selected (Validation)

**Precondition:** Platform Admin has opened the group assignment for an active user. Groups are available.

1. Admin initiates group assignment
2. Admin does not select any groups
3. Admin attempts to confirm

**Expected Result:** Inline error "Select at least one group to assign." displayed below the group selection. No membership saved.

### TS-07: Group Deleted Between Selection and Save

**Precondition:** Admin opens group assignment. "Temp Team" is active and selected. Another admin deletes "Temp Team" before submission.

1. Admin selects "Temp Team"
2. Admin confirms the assignment

**Expected Result:** Form-level banner: "One or more selected groups are no longer available. Please update your selection." Group list refreshed — "Temp Team" no longer appears. No memberships saved. Previous selections cleared.

### TS-08: User Deactivated Between Page Load and Save

**Precondition:** Admin loads assignment view for active user "Jane Smith". Another admin deactivates Jane Smith before the group assignment is saved.

1. Admin selects a group
2. Admin confirms the assignment

**Expected Result:** Form-level banner: "This user has been deactivated. Assignment changes are no longer permitted." All assignment actions disabled. No memberships saved.

### TS-09: System Error During Save

**Precondition:** Admin has selected valid groups for an active user. System encounters an error during save.

1. Admin selects one or more groups
2. Admin confirms
3. System fails during save

**Expected Result:** Form-level banner: "Unable to save group assignments. Please try again." Group selection preserved. Confirm action re-enabled. No memberships saved. User's existing group memberships unchanged.

### TS-10: Double-Click Prevention

**Precondition:** Admin has selected valid groups for an active user.

1. Admin clicks the confirm action twice rapidly

**Expected Result:** Only one membership operation is processed. User added to selected groups once — no duplicate memberships. Confirm action disabled after first click with processing indicator.

### TS-11: Concurrent Assignment — Same Group by Another Admin

**Precondition:** Two admins (Admin A and Admin B) both open the group assignment view for the same user. Both see "Support Group A" as available.

1. Admin A selects "Support Group A" and confirms — assignment succeeds
2. Admin B selects "Support Group A" and confirms

**Expected Result:** Admin B sees informational message: "This user is already a member of all selected groups." No duplicate membership created.

### TS-12: Group Roles Changed Between Selection and Save

**Precondition:** Admin opens group assignment. "Support Group A" shows "3 roles". Between selection and save, another admin adds a 4th role to "Support Group A".

1. Admin selects "Support Group A" (displayed as "3 roles")
2. Admin confirms

**Expected Result:** Membership saved successfully. Assignment view shows "Support Group A" with 4 inherited roles (current state), not 3. The user inherits whatever roles the group currently has — no error.

### TS-13: Browser Navigation Away from Unsaved Selection

**Precondition:** Admin has selected groups but has not yet confirmed.

1. Admin navigates away (back button, closes tab, or clicks a navigation link)

**Expected Result:** Browser-standard confirmation: "You have unsaved changes. Are you sure you want to leave?" Admin can stay or leave. No memberships saved if admin leaves.

### TS-14: Group Description Truncation

**Precondition:** A group exists with a description longer than 100 characters.

1. Admin opens group assignment
2. Admin views the group in the available list

**Expected Result:** Group description is truncated at 100 characters with an ellipsis. Group name and role count are fully visible.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| EP-FND-04 (Group Management, FE-FND-04.1) | Active groups must exist for selection | Yes — cannot assign users to groups that don't exist |
| US-FND-02.1.01 | User records with Active status must exist | Yes — no users to assign to groups without creation |
| US-FND-02.1.06 | Deactivated-user prevention story blocks assignment changes on deactivated users | No — assignment functions without the prevention gate, but deactivated users should be blocked |
| US-FND-02.2.04 | View assignments story specifies the full assignment display; this story shows assignment context but relies on the view story for complete display specification | No — this story includes contextual display sufficient for the assignment flow |
| EP-FND-04, FE-FND-04.2 (Group Roles & Membership) | Group role assignments must exist for inherited roles to be meaningful | No — group memberships can be created without groups having roles; inheritance occurs when roles are assigned to the group |
| EP-FND-03, FE-FND-03.3 (Permission Resolution) | Effective permission recalculation including group-inherited roles after membership changes | No — memberships are saved regardless; permission resolution operates independently |

**Constraints:**

- Only Platform Admins can assign users to groups
- Membership changes take effect immediately — no approval workflow in prototype scope
- Groups are consumed, not managed — this story does not create, edit, or delete groups, and does not assign roles to groups
- Deactivated users cannot be added to groups (enforced by the deactivated-user prevention story)
- Adding group memberships is always additive — it can only expand effective permissions via role inheritance, never reduce them (INV-3)
- Groups are flat — no hierarchy among groups (INV-4); each membership is independent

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin adds a user to one or more groups to inherit the groups' roles additively. Main flow: admin navigates to assignment management from user profile → sees current assignments (direct roles, group memberships, group-inherited roles with source attribution) → initiates group assignment → selects from available active groups (each showing name, brief description, and role count; excluding groups the user is already a member of) → confirms → system validates user active and groups active → saves memberships → success confirmation and assignment view updated with new groups and inherited roles with source attribution → effective permissions updated on next check. 2 alternate flows (group with no roles creating membership without inheritance; no available groups to assign). 5 failure flows (deactivated user blocked, group deleted/deactivated between selection and save, user deactivated between load and save, system error, concurrent same-group assignment by another admin). 1 field (group multi-select with name, description, role count). 3 validation rules with on-submit timing. 1 state transition. No notifications. 4 audit events (membership succeeded with inherited roles captured, group unavailable, user deactivated, system error). 5 analytics events (initiated, submitted, succeeded, failed, empty group assigned). No PII created. 4 edge cases (double-click, group roles changed between selection and save, concurrent different-group assignment, browser navigation away). 14 test scenarios. 16/16 quality checklist passed.
