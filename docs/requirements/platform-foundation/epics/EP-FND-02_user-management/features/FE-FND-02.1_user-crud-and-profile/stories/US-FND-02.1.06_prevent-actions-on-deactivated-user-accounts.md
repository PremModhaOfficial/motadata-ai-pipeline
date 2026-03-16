# Story Title & Metadata

**Story ID:** US-FND-02.1.06
**Epic:** User Management (EP-FND-02)
**Feature:** User CRUD & Profile (FE-FND-02.1)

**Story Type:** System-Automation
**Primary Actor:** System
**Secondary Actors (if any):** None (Platform Admin is the indirect actor who triggers management operations that invoke this enforcement)

---

# User Story

As the **system**,
I want **to block any management action that would modify a deactivated user's record — including profile edits, role changes, and group assignment changes — rejecting the operation before any modification is persisted**,
So that **deactivated user records remain frozen as reliable historical references for audit trails, incident assignments, asset ownership, and compliance — preserving the integrity of the one-way deactivation guarantee**.

**Success Definition:**
No management action can modify a deactivated user's record. Every operation that would change a deactivated user's profile, role assignments, or group memberships is rejected with a clear indication that the user is deactivated, regardless of how the operation was initiated.

---

# Preconditions

- A management action has been initiated by a Platform Admin that targets a user record
- The target user record exists in the system
- The management action is one that would modify the user's record (profile edit, role assignment, role removal, group assignment, group removal, location assignment, department assignment)

---

# Out of Scope / Not Covered

- Sign-in denial for deactivated users — owned by the authentication layer (EP-FND-01); this story blocks management actions, not authentication
- The deactivation action itself — owned by the deactivation story; this story enforces the consequences after deactivation
- Visual presentation of deactivated users (muted styling, disabled actions) — owned by the view profile story; this story provides the authoritative enforcement those visual cues represent
- The decision of which user-facing form to display or how to present the block — owned by each calling story; this story defines the enforcement rule they consume

---

# Functional Description

## Main Flow (Happy Path)

1. A management action is initiated that targets a user record (e.g., profile edit submission, role assignment, group assignment change)
2. Before the action modifies the user record, the system checks the target user's current status
3. The user's status is Active
4. The status check passes — the management action is permitted to proceed (the calling story handles the rest of its flow)

**End State:**
- The management action proceeds normally — this story's enforcement is transparent when the user is Active
- No user-facing indication of the status check — it is a silent precondition gate

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Profile Edit Blocked

**Trigger Condition:**
- Platform Admin submits a profile edit (name, email, phone, or avatar change) for a user whose status is Deactivated

**Flow:**
1. The edit profile operation submits changes for the target user
2. System checks the target user's status
3. Status is Deactivated — the edit is blocked
4. The system returns a deactivated-user indication to the calling operation
5. The edit profile story displays: "This user has been deactivated and can no longer be edited." (as defined in the edit profile story's failure flow)

**End State:**
- No changes to the user record. The profile remains in its deactivated state. The admin sees the rejection message and the profile refreshes to show the deactivated state.

### Alternate Flow B — Role Assignment or Removal Blocked

**Trigger Condition:**
- Platform Admin attempts to assign a role to or remove a role from a user whose status is Deactivated (via the role and group assignment feature)

**Flow:**
1. The role assignment operation targets the deactivated user
2. System checks the target user's status
3. Status is Deactivated — the operation is blocked
4. The system returns a deactivated-user indication to the calling operation
5. The calling story displays: "This user has been deactivated. Role assignments cannot be changed."

**End State:**
- No changes to the user's role assignments. The admin sees the rejection message.

### Alternate Flow C — Group Assignment or Removal Blocked

**Trigger Condition:**
- Platform Admin attempts to add a user to a group or remove a user from a group, and the target user's status is Deactivated

**Flow:**
1. The group assignment operation targets the deactivated user
2. System checks the target user's status
3. Status is Deactivated — the operation is blocked
4. The system returns a deactivated-user indication to the calling operation
5. The calling story displays: "This user has been deactivated. Group memberships cannot be changed."

**End State:**
- No changes to the user's group memberships. The admin sees the rejection message.

### Alternate Flow D — Location or Department Assignment Blocked

**Trigger Condition:**
- Platform Admin attempts to assign or change a primary location or department for a user whose status is Deactivated (via organizational structure)

**Flow:**
1. The org assignment operation targets the deactivated user
2. System checks the target user's status
3. Status is Deactivated — the operation is blocked
4. The system returns a deactivated-user indication to the calling operation
5. The calling story displays: "This user has been deactivated. Organizational assignments cannot be changed."

**End State:**
- No changes to the user's location or department. The admin sees the rejection message.

---

## Failure & Recovery Flows

### Failure Scenario — System Error During Status Check

**Trigger Condition:**
- The system encounters an unexpected error while checking the target user's status (e.g., user record cannot be retrieved)

**System Behavior (Functional):**
- The status check cannot complete — the system cannot verify whether the user is Active or Deactivated
- The calling operation is blocked — the system does not allow a management action to proceed without a successful status verification (fail-closed)
- No modification is applied to the user record

**User Experience (User-Facing):**
- The calling story displays its own system error message (e.g., "Unable to save changes. Please try again." for profile edits, or the equivalent for assignment operations)
- The admin can retry the operation

**Recovery / Retry Behavior:**
- Admin retries the management action — the status check runs again on the next attempt
- If the problem persists, admin should contact system support

---

## Field Definitions

This story does not introduce fields. It operates on the user status field (Active / Deactivated) established by the creation story (initial status: Active) and the deactivation story (transition to Deactivated).

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | User record (cross-action) | Target user's status is Deactivated at the time of the management action | Action-specific message (see Alternate Flows for each action type) | As rendered by the calling story (form-level banner or dismissible message) |

### Validation Timing

- **On action initiation (advisory):** The view profile story disables or hides management actions for deactivated users — this is the first layer of prevention, handled at display time
- **On submit (authoritative):** V-01 executes as a server-side gate before any modification is persisted — this catches race conditions where the user was deactivated after the page loaded

Note: The advisory layer (disabled actions in the profile view) prevents most interactions. The authoritative layer (this story's enforcement at submission time) is the guarantee. Both layers use the same status check. The authoritative check is the single source of truth.

---

## Limits & Thresholds

No system-level limits apply to this story. The status check executes once per management action — no rate limiting concern.

---

### State Transitions (If Applicable)

This story does not introduce state transitions. It is a validation gate that blocks transitions initiated by other stories when the target user is in the Deactivated state. The status values (Active, Deactivated) and the transition between them are defined in the creation story and the deactivation story.

---

## Notifications

No notifications in this story. The enforcement is a synchronous validation — no asynchronous notification is triggered by a blocked action or a successful status check.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Management action blocked — user deactivated | A management action is rejected because the target user is Deactivated (V-01 fails on submit) | Action type (profile edit, role assignment, role removal, group assignment, group removal, location assignment, department assignment), actor (admin who attempted the action), target user identity, reason (user deactivated), timestamp | Target email protected (organizational identity). Action type captured for security monitoring — repeated attempts may indicate confusion or a workflow issue. |

Note: Successful status checks (user is Active, action proceeds) are not individually audited by this story — the successful management action in the calling story captures the audit event for the completed operation. The advisory layer (disabled actions in the profile view) is not audited — only the authoritative submission-time check produces audit events when it blocks an action.

---

## Product Analytics Events

No user-facing analytics events — operational metrics defined by engineering. This is a system-automation story; the calling stories (profile edit, role assignment, group assignment) capture the user-facing analytics events for their respective flows. The block events from this story feed into operational monitoring (how often deactivated-user actions are attempted), which is an engineering concern.

---

## Data Lifecycle

No PII or sensitive data created by this story. This story reads the user status field (non-PII operational field) and blocks or permits operations. It does not create, modify, or store any data elements. PII data lifecycle is defined in the creation story for the profile fields this story protects.

---

## Edge Cases & Handling

### Edge Case 1 — User Deactivated Between Page Load and Action Submission

**Scenario:** Admin loads a user's profile while the user is Active. Before the admin submits a management action (e.g., profile edit), another admin deactivates the user.

**System Behavior:** The advisory layer (view profile) showed the user as Active with actions enabled. The authoritative layer (this story) checks status at submission time and finds the user Deactivated. The action is blocked.

**User Experience:** The admin receives the appropriate action-specific error message (e.g., "This user has been deactivated and can no longer be edited."). The profile view refreshes to show the deactivated state. This is consistent with the race condition handling already defined in the edit profile story and the deactivation story.

### Edge Case 2 — Multiple Management Actions Attempted in Rapid Succession

**Scenario:** Admin opens a deactivated user's profile in a state where the advisory layer has failed to disable actions (stale page, cached view). Admin attempts multiple actions: edit profile, then assign a role, then assign a group.

**System Behavior:** Each action is independently checked at submission time. Each is independently blocked. The enforcement is stateless — each check is a fresh read of the user's current status.

**User Experience:** Each action receives its own rejection message. The admin understands the user is deactivated after the first blocked action. The profile view refreshes to the deactivated state on the first rejection, preventing further attempts through the advisory layer.

### Edge Case 3 — Enforcement Across Feature Boundaries

**Scenario:** The profile edit (FE-FND-02.1), role assignment (FE-FND-02.2), and org assignment (EP-FND-05) features all invoke this enforcement independently. A deactivated user must be consistently blocked across all features.

**System Behavior:** Each calling story invokes the same status check before modifying the user record. The enforcement is identical regardless of which feature or action type triggers it. The status check is a shared enforcement rule, not a feature-specific behavior.

**User Experience:** The admin receives a consistent experience: deactivated users cannot be modified through any management path. The error messages are action-specific but the root cause ("user is deactivated") is always clear.

### Edge Case 4 — Viewing vs. Modifying — Boundary Clarification

**Scenario:** Admin navigates to a deactivated user's profile and views their role assignments, group memberships, location, and department. No modifications are attempted.

**System Behavior:** This story's enforcement does not apply to read operations. Viewing a deactivated user's profile, assignments, and history is always permitted. Only operations that would modify the user record trigger the status check.

**User Experience:** The admin sees the full deactivated user profile with all data visible (per the view profile story). No errors, no blocks. The profile is read-only with management actions disabled by the advisory layer.

---

## Accessibility Notes

No user-facing interaction — standard platform accessibility guidelines apply. This is a system-automation story; the user-facing presentation of blocked actions (error messages, disabled states, focus management) is handled by the calling stories (profile edit, role/group assignment, view profile), which define their own accessibility behavior. The advisory layer (disabled actions in the view profile story) follows the accessibility notes defined in that story.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- System blocks profile edits (name, email, phone, avatar changes) on deactivated users with "This user has been deactivated and can no longer be edited."
- System blocks role assignment and removal on deactivated users with "This user has been deactivated. Role assignments cannot be changed."
- System blocks group assignment and removal on deactivated users with "This user has been deactivated. Group memberships cannot be changed."
- System blocks location and department assignment changes on deactivated users with "This user has been deactivated. Organizational assignments cannot be changed."
- Viewing a deactivated user's profile and current assignments is always permitted — only modifications are blocked
- Enforcement operates at submission time as an authoritative gate — the check cannot be bypassed by stale page state
- The advisory layer (disabled actions in the view profile story) prevents most user interactions, but the authoritative layer (this story) is the guarantee
- If the user's status changes from Active to Deactivated between page load and action submission, the action is blocked at submission time
- If the status check cannot complete due to a system error, the management action is blocked (fail-closed) — no modification without verified Active status
- The enforcement is consistent across all features that modify user records (profile edit, role/group assignment, org assignment)
- Enforcement applies to all users regardless of their roles — an admin user who has been deactivated is blocked the same as any other deactivated user

## Non-Functional Acceptance Criteria

- Status check does not add perceptible delay to the management action (included in the overall operation time)
- Enforcement is transparent when the user is Active — no user-facing indication of the status check for permitted operations

---

## Test Scenarios

### TS-01: Active User — Management Action Permitted (Happy Path)

**Precondition:** Active user "Jane Smith" exists. Admin is signed in with permission to edit users.

1. Admin submits a profile edit for Jane Smith
2. System checks Jane's status — Active

**Expected Result:** Status check passes. Profile edit proceeds (per the edit profile story's flow). No block message.

### TS-02: Deactivated User — Profile Edit Blocked

**Precondition:** Deactivated user "Jane Smith" exists. Admin has the edit form open (loaded before deactivation, or accessed via stale state).

1. Admin submits profile edit changes for Jane
2. System checks Jane's status — Deactivated

**Expected Result:** Edit blocked. "This user has been deactivated and can no longer be edited." displayed. No changes to Jane's record. Audit event recorded for blocked action.

### TS-03: Deactivated User — Role Assignment Blocked

**Precondition:** Deactivated user "Jane Smith" exists. Admin attempts to assign a new role to Jane via the role assignment feature.

1. Admin submits role assignment for Jane
2. System checks Jane's status — Deactivated

**Expected Result:** Assignment blocked. "This user has been deactivated. Role assignments cannot be changed." displayed. No changes to Jane's role assignments.

### TS-04: Deactivated User — Role Removal Blocked

**Precondition:** Deactivated user "Jane Smith" exists with Agent role assigned. Admin attempts to remove the Agent role.

1. Admin submits role removal for Jane
2. System checks Jane's status — Deactivated

**Expected Result:** Removal blocked. Same message as role assignment: "This user has been deactivated. Role assignments cannot be changed." No changes to Jane's roles.

### TS-05: Deactivated User — Group Assignment Blocked

**Precondition:** Deactivated user "Jane Smith" exists. Admin attempts to add Jane to a group.

1. Admin submits group assignment for Jane
2. System checks Jane's status — Deactivated

**Expected Result:** Assignment blocked. "This user has been deactivated. Group memberships cannot be changed." No changes to Jane's group memberships.

### TS-06: Deactivated User — Group Removal Blocked

**Precondition:** Deactivated user "Jane Smith" exists, member of "Support Team" group. Admin attempts to remove Jane from the group.

1. Admin submits group removal for Jane
2. System checks Jane's status — Deactivated

**Expected Result:** Removal blocked. Same message as group assignment. Jane remains a member of "Support Team" (frozen state).

### TS-07: Deactivated User — Location Assignment Blocked

**Precondition:** Deactivated user "Jane Smith" exists. Admin attempts to assign a primary location.

1. Admin submits location assignment for Jane
2. System checks Jane's status — Deactivated

**Expected Result:** Assignment blocked. "This user has been deactivated. Organizational assignments cannot be changed." No changes to Jane's location.

### TS-08: Deactivated User — Department Assignment Blocked

**Precondition:** Deactivated user "Jane Smith" exists. Admin attempts to assign a primary department.

1. Admin submits department assignment for Jane
2. System checks Jane's status — Deactivated

**Expected Result:** Assignment blocked. Same message as location assignment. No changes to Jane's department.

### TS-09: Deactivated User — Profile View Permitted

**Precondition:** Deactivated user "Jane Smith" exists with profile data, roles, groups, location, and department.

1. Admin navigates to Jane's profile

**Expected Result:** Profile displays completely — all data visible in read-only mode. No block message. Viewing is not a management action. The advisory layer disables modification actions.

### TS-10: Race Condition — Deactivated Between Load and Submit

**Precondition:** Admin loads the edit form for active user "Jane Smith". Another admin deactivates Jane before the first admin submits.

1. Admin submits profile edit changes for Jane
2. System checks Jane's status at submission time — Deactivated (changed since page load)

**Expected Result:** Edit blocked with "This user has been deactivated and can no longer be edited." Profile view refreshes to deactivated state. No changes saved.

### TS-11: System Error During Status Check — Fail Closed

**Precondition:** System encounters an error retrieving user status during a profile edit submission.

1. Admin submits profile edit
2. System attempts status check — error occurs

**Expected Result:** Management action blocked. Calling story displays its system error message. No changes to user record. No modification without verified Active status.

### TS-12: Multiple Actions Attempted on Deactivated User

**Precondition:** Deactivated user exists. Admin accesses profile via stale cached page showing actions as enabled.

1. Admin attempts to edit profile — blocked with profile edit message
2. Profile refreshes to deactivated state (actions now disabled by advisory layer)

**Expected Result:** First action blocked with appropriate message. Profile refreshes to deactivated state. Advisory layer now prevents further action attempts. Each blocked action is independently audited.

### TS-13: Deactivated Admin User — Same Enforcement

**Precondition:** Deactivated user "Bob" who previously had the Admin role. Another admin attempts to modify Bob's profile.

1. Admin submits profile edit for deactivated Bob
2. System checks Bob's status — Deactivated

**Expected Result:** Edit blocked. Same enforcement as any other deactivated user. Bob's Admin role does not exempt him from the enforcement. Message: "This user has been deactivated and can no longer be edited."

### TS-14: Cross-Feature Consistency

**Precondition:** Deactivated user "Jane Smith" exists.

1. Admin attempts profile edit via FE-FND-02.1 — blocked
2. Admin attempts role assignment via FE-FND-02.2 — blocked
3. Admin attempts location assignment via EP-FND-05 — blocked

**Expected Result:** All three actions blocked with their respective action-specific messages. Enforcement is consistent across feature boundaries. All three produce audit events.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-02.1.01 | User records with status field (Active / Deactivated) must exist | Yes — no user records to check without creation |
| US-FND-02.1.05 | Deactivation story creates the Deactivated status that this story checks | No — this story defines the enforcement; the deactivation story creates the condition |
| US-FND-02.1.04 | Edit profile story consumes this enforcement for its "user deactivated" failure flow | No — this story defines the enforcement; the edit story consumes it |
| US-FND-02.1.03 | View profile story provides the advisory layer (disabled actions for deactivated users) | No — the advisory layer is a convenience; this story's authoritative check is the guarantee |

**Constraints:**

- INV-2: Soft-delete only — deactivated user records are preserved, not deleted (PRD invariant)
- One-way deactivation — no reactivation in prototype; once Deactivated, the status does not revert (PRD constraint)
- Fail-closed: if the status check cannot complete, the management action is blocked — no modification without verification (story decision)
- Enforcement applies uniformly — no exceptions based on the target user's role, the acting admin's role, or the action type (story decision)
- Two-layer enforcement — advisory (view profile disables actions) + authoritative (this story blocks at submission) — neither alone is sufficient (story decision)
- Viewing is always permitted — only modifications are blocked (story decision)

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. System-automation story: system enforces a frozen state on deactivated user records by blocking all management actions that would modify the record. Main flow: management action initiated → system checks target user status → Active → action proceeds (transparent gate). 4 alternate flows covering blocked action types: profile edit blocked ("can no longer be edited"), role assignment/removal blocked ("role assignments cannot be changed"), group assignment/removal blocked ("group memberships cannot be changed"), location/department assignment blocked ("organizational assignments cannot be changed"). 1 failure flow: system error during status check — fail-closed (no modification without verified Active status). No input fields. 1 validation rule (V-01: user status is Deactivated → block action) with two enforcement layers: advisory (disabled actions in view profile) and authoritative (submission-time server-side gate). No notifications. 1 audit event (management action blocked — captures action type, actor, target, reason). No user-facing analytics (system-automation — calling stories capture user-facing events). No PII created (reads status field only). 4 edge cases (race condition between load and submit, multiple rapid actions, cross-feature consistency, viewing vs. modifying boundary). 14 test scenarios covering all blocked action types, permitted viewing, race conditions, fail-closed behavior, cross-feature consistency, and deactivated admin enforcement. Key decisions: all record-modifying actions blocked (viewing permitted), two-layer enforcement (advisory + authoritative), action-specific error messages, fail-closed on system error, uniform enforcement regardless of role. 16/16 quality checklist passed.
