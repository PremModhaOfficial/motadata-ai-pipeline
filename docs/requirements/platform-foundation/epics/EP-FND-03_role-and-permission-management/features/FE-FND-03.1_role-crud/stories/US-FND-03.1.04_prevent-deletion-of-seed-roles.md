# Story Title & Metadata

**Story ID:** US-FND-03.1.04
**Epic:** Role & Permission Management (EP-FND-03)
**Feature:** Role CRUD (FE-FND-03.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** None

---

# User Story

As a **Platform Admin**,
I want **the system to prevent deletion of seed roles while allowing me to delete custom roles that have no assignments**,
So that **the platform's foundational role definitions (Admin, Agent, End-User) are always preserved, while unused custom roles can be permanently removed to keep the role directory clean**.

**Success Definition:**
Seed roles cannot be deleted under any circumstance — the system blocks the action and guides the admin toward deactivation. Custom roles with zero assignments can be permanently deleted. Custom roles with active assignments are protected from deletion until all assignments are removed.

---

# Preconditions

- Actor is authenticated and has Platform Admin role (or equivalent permissions for role management)
- The role to be deleted exists (seed or custom, active or deactivated)
- Role management area is accessible

---

# Out of Scope / Not Covered

- Removing user or group assignments from a role — handled by User Management and Group Management epics; this story checks assignment count but does not provide unassignment capability
- Deactivating a role as an alternative to deletion — handled by the deactivate role story; this story references deactivation as guidance when deletion is blocked

---

# Functional Description

## Main Flow (Happy Path) — Delete a Custom Role with Zero Assignments

1. Platform Admin selects a custom role from the role list or detail view
2. The role has zero active user assignments and zero active group assignments
3. System makes the delete action available for this role
4. Admin initiates deletion
5. System displays a confirmation prompt: "Permanently delete role '[role name]'? This action cannot be undone. All permission assignments on this role will also be removed."
6. Admin confirms deletion
7. System permanently deletes the role and all its permission assignments
8. System displays a success confirmation: "Role '[role name]' deleted."
9. System navigates to the role list — the deleted role no longer appears

**End State:**
- Custom role is permanently removed from the system
- The role no longer appears in the role list, role selection menus, or any other view
- All permission assignments that were on this role are removed
- The role's name becomes available for reuse by new roles
- Deletion is irreversible — the role cannot be recovered

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Seed Role Deletion Blocked

**Trigger Condition:**
- Admin views a seed role (Admin, Agent, or End-User) and considers deletion

**Flow:**
1. Admin selects a seed role from the role list or detail view
2. System displays the role with the delete action disabled
3. A tooltip or inline explanation indicates: "Seed roles cannot be deleted. They are foundational to the platform's access control."
4. If admin triggers the delete action through any means, system blocks it and displays: "Seed roles cannot be deleted. You can deactivate this role instead — deactivation excludes its permissions from access checks while preserving assignments for future reactivation."

**End State:**
- Seed role remains in the system, unchanged. No deletion occurs. Admin is guided toward deactivation as the alternative.

### Alternate Flow B — Custom Role Deletion Blocked (Has Assignments)

**Trigger Condition:**
- Admin selects a custom role that has one or more existing user or group assignments (regardless of whether those users or groups are active or deactivated)

**Flow:**
1. Admin selects a custom role with active assignments
2. System displays the role with the delete action disabled
3. A tooltip or inline explanation indicates the assignment count: "Remove all assignments to enable deletion ([X] users, [Y] groups assigned)."
4. If admin triggers the delete action through any means, system blocks it and displays: "This role cannot be deleted because it has active assignments ([X] users, [Y] groups). Remove all user and group assignments before deleting this role."

**End State:**
- Role remains in the system, unchanged. Admin must navigate to User Management or Group Management to remove assignments, then return to delete.

### Alternate Flow C — Delete a Deactivated Custom Role with Zero Assignments

**Trigger Condition:**
- Admin selects a deactivated custom role that has zero user and group assignments

**Flow:**
1. Admin selects a deactivated custom role with zero assignments
2. System makes the delete action available (deactivated status does not prevent deletion)
3. Admin initiates deletion
4. Confirmation prompt shown: "Permanently delete role '[role name]'? This action cannot be undone. All permission assignments on this role will also be removed."
5. Admin confirms
6. System permanently deletes the role

**End State:**
- Deactivated custom role permanently removed. Same end state as main flow. No need to reactivate before deleting.

### Alternate Flow D — Cancel Deletion

**Trigger Condition:**
- Admin initiates deletion of a custom role but cancels at the confirmation prompt

**Flow:**
1. Admin initiates deletion of an eligible custom role
2. Confirmation prompt appears
3. Admin cancels

**End State:**
- Role remains in the system, unchanged. No deletion occurs. No audit event.

### Alternate Flow E — Deactivated Seed Role Deletion Blocked

**Trigger Condition:**
- Admin views a seed role that has been deactivated and considers deletion

**Flow:**
1. Admin selects a deactivated seed role
2. System displays the role with the delete action disabled — same protection as active seed roles
3. Seed role protection applies regardless of the role's current status

**End State:**
- Deactivated seed role remains in the system. Seed protection is permanent and status-independent.

---

## Failure & Recovery Flows

### Failure Scenario — System Error During Deletion

**Trigger Condition:**
- System encounters an unexpected error while deleting the custom role

**System Behavior (Functional):**
- Deletion fails — role remains in the system
- Error is logged for operational troubleshooting

**User Experience (User-Facing):**
- Message displayed as a form-level banner: "Something went wrong. Please try again."

**Recovery / Retry Behavior:**
- Admin retries the deletion
- If the error persists, admin contacts support

### Failure Scenario — Assignment Added Between Load and Confirm (Race Condition)

**Trigger Condition:**
- Admin opens a custom role's detail view when it has zero assignments. Before admin confirms deletion, another admin assigns a user or group to this role.

**System Behavior (Functional):**
- System re-validates the assignment count at the time of deletion execution
- System detects that the role now has assignments
- Deletion is blocked

**User Experience (User-Facing):**
- Message displayed as a form-level banner: "This role now has active assignments and cannot be deleted. Please refresh to see the current state."

**Recovery / Retry Behavior:**
- Admin refreshes the role detail view to see the updated assignment count
- Admin removes the new assignments via User Management or Group Management, then retries deletion

---

## Field Definitions

No editable fields. Deletion is a destructive action with a confirmation prompt, not a form submission.

**Read-only information displayed in the deletion confirmation prompt:**

| Field | Value | Purpose |
|---|---|---|
| Role Name | Current role name | Identifies the role being deleted |
| Impact Statement | "This action cannot be undone. All permission assignments on this role will also be removed." | Communicates the permanent and irreversible nature of deletion |

**Read-only information displayed when deletion is blocked (custom role with assignments):**

| Field | Value | Purpose |
|---|---|---|
| Assigned Users | Count of users assigned this role | Shows scope of assignments preventing deletion |
| Assigned Groups | Count of groups assigned this role | Shows scope of assignments preventing deletion |

---

## Validation Rules

No field validation — this story has no editable input fields.

**Business rules enforced:**

| Rule | Condition | Behavior |
|---|---|---|
| Seed role protection | Role type is Seed | Delete action disabled. Deletion blocked with explanation and deactivation guidance. |
| Assignment protection | Role has one or more user or group assignments (any assignment, regardless of user/group status) | Delete action disabled with assignment count. Deletion blocked until all assignments removed. |
| Eligibility | Role type is Custom AND zero user assignments AND zero group assignments | Delete action available. Confirmation required before execution. |

---

## Limits & Thresholds

No system-level limits apply to role deletion.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| Active (Custom, zero assignments) | Deleted (permanent) | Admin confirms deletion | Role removed from role list and all views. Name available for reuse. |
| Deactivated (Custom, zero assignments) | Deleted (permanent) | Admin confirms deletion | Role removed from role list and all views. Name available for reuse. |
| Active or Deactivated (Seed) | No transition — blocked | Admin attempts deletion | Delete action disabled. Explanation displayed. Role unchanged. |
| Active or Deactivated (Custom, has assignments) | No transition — blocked | Admin attempts deletion | Delete action disabled with assignment count. Role unchanged. |

---

## Notifications

No notifications in this story. Role deletion is an admin-only configuration action that does not trigger notifications to other users. Users who were previously assigned the deleted role are not notified — the role was already unassigned (zero assignments prerequisite) before deletion was possible.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Custom role deleted | Admin successfully deletes a custom role | Actor (admin identity), role identity, role name, role type (Custom), role status at time of deletion (Active/Deactivated), number of permission assignments removed, timestamp | No PII — role names are organizational configuration data |
| Role deletion blocked — seed role | Admin attempts to delete a seed role | Actor (admin identity), role identity, role name, role type (Seed), reason (seed role protection), timestamp | No PII |
| Role deletion blocked — has assignments | Admin attempts to delete a custom role with active assignments | Actor (admin identity), role identity, role name, user assignment count, group assignment count, timestamp | No PII |
| Role deletion failed — system error | Unexpected error during deletion | Actor (admin identity), role identity, error context, timestamp | No PII |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Custom role deleted | Admin successfully deletes a custom role | Role lifecycle cleanup — admin is maintaining the role directory by removing unused roles | Custom role deletion rate, average role lifespan (created to deleted) |
| Seed role deletion attempted | Admin encounters the seed role deletion block | Admin education — admin discovering platform constraints around seed roles | Seed role deletion attempt rate, admin awareness of seed role protection |
| Custom role deletion blocked | Admin encounters the assignment block on a custom role | Role assignment awareness — admin learning about assignment prerequisites for deletion | Deletion block frequency, follow-through rate (how often admin unassigns and returns to delete) |

---

## Data Lifecycle

No PII or sensitive data created by this story. Role deletion removes organizational configuration data (role definition and its permission assignments). No PII is involved.

---

## Edge Cases & Handling

### Edge Case 1 — Race Condition: Assignments Added During Deletion Flow

**Scenario:** Admin opens a custom role with zero assignments, initiates deletion, and another admin assigns a user to the role before the first admin confirms.

**System Behavior:** System re-validates assignment count at execution time. Detects the new assignment. Deletion is blocked.

**User Experience:** Error: "This role now has active assignments and cannot be deleted. Please refresh to see the current state." Admin refreshes and sees the updated assignment count.

### Edge Case 2 — Delete a Custom Role That Has Only Deactivated User Assignments

**Scenario:** A custom role is assigned to 3 users, but all 3 users are deactivated. Admin attempts to delete the role.

**System Behavior:** Any existing assignment — regardless of the assigned user's or group's status — counts toward the assignment total. The role has 3 assignments and cannot be deleted. This is consistent with the preserved-but-inactive model: assignments are preserved and would become effective if users are reactivated.

**User Experience:** Delete action disabled. Tooltip: "Remove all assignments to enable deletion (3 users, 0 groups assigned)." Admin must explicitly remove the assignments before deletion.

### Edge Case 3 — Attempt to Delete a Deactivated Seed Role

**Scenario:** Admin deactivated the "End-User" seed role and now wants to permanently remove it.

**System Behavior:** Seed role protection applies regardless of the role's status. Deactivated seed roles cannot be deleted.

**User Experience:** Delete action disabled. Explanation: "Seed roles cannot be deleted. They are foundational to the platform's access control." The role can remain deactivated indefinitely — deactivation achieves the practical effect of removing its permissions from resolution.

### Edge Case 4 — Deleted Role's Name Becomes Available

**Scenario:** Admin deletes a custom role named "Incident Triage". Later, admin creates a new custom role with the same name "Incident Triage".

**System Behavior:** After deletion, the role's name is released from the uniqueness constraint. A new role with the same name can be created. The new role is a completely independent entity — it has no connection to the deleted role's history, permissions, or assignments.

**User Experience:** Name uniqueness check passes. New role "Incident Triage" created as a fresh Custom role with zero permissions and zero assignments.

---

## Accessibility Notes

- **Focus management:** When the delete action is disabled, focus remains on the disabled control with the tooltip/explanation accessible. After successful deletion, focus moves to the role list heading. When deletion is blocked by a runtime error or race condition, focus moves to the error message.
- **Screen reader announcements:** Disabled delete action's tooltip text ("Seed roles cannot be deleted" or "Remove all assignments to enable deletion") is accessible to screen readers. Success message "Role '[role name]' deleted" is announced. Blocking error messages are announced as alerts.
- **Keyboard interaction:** Confirmation prompt supports standard keyboard interaction (Tab between confirm/cancel, Enter to confirm, Escape to cancel). Disabled delete action is focusable but not activatable, with accessible explanation.
- **Visual indicators:** Disabled state uses visual dimming plus text explanation — not color alone. Seed/Custom type indicators use text labels, not color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Seed roles (Admin, Agent, End-User) cannot be deleted under any circumstance — active or deactivated
- The delete action is disabled for seed roles with an explanation: "Seed roles cannot be deleted. They are foundational to the platform's access control."
- When seed role deletion is blocked, the system guides the admin toward deactivation as the alternative
- Custom roles with zero user and zero group assignments can be permanently deleted
- Custom roles with one or more user or group assignments cannot be deleted — the delete action is disabled with the assignment count displayed
- Assignment count for deletion eligibility includes all existing assignments regardless of the assigned user's or group's status (active or deactivated)
- Deletion requires confirmation showing the role name and a warning that the action cannot be undone and will remove permission assignments
- After successful deletion, the role is permanently removed from the role list and all views
- After successful deletion, the deleted role's name becomes available for reuse
- After successful deletion, all permission assignments on the deleted role are removed
- Deactivated custom roles with zero assignments can be deleted directly — no reactivation required
- Canceling the deletion confirmation leaves the role unchanged
- If assignments are added between loading the role and confirming deletion, the system re-validates and blocks deletion with an updated message
- Deletion is irreversible — there is no undo or recovery mechanism

## Non-Functional Acceptance Criteria

- Deletion completes and confirms within 2 seconds (user-perceived)
- Assignment count check (for delete eligibility) completes within 1 second
- Delete action, confirmation prompt, and all blocking messages are fully navigable by keyboard
- Disabled states and blocking reasons are perceivable without relying on color alone

---

## Test Scenarios

### TS-01: Delete a Custom Role with Zero Assignments (Happy Path)

**Precondition:** Active custom role "Incident Triage" with zero user and group assignments.

1. Admin selects "Incident Triage" from the role list
2. Delete action is available (enabled)
3. Admin initiates deletion
4. Confirmation prompt: "Permanently delete role 'Incident Triage'? This action cannot be undone. All permission assignments on this role will also be removed."
5. Admin confirms

**Expected Result:** Role "Incident Triage" permanently deleted. Success message: "Role 'Incident Triage' deleted." Role no longer appears in role list or any view. Name "Incident Triage" is available for reuse.

### TS-02: Seed Role Deletion Blocked — Active Seed Role

**Precondition:** Active seed role "Admin".

1. Admin selects "Admin" from the role list
2. Admin views the delete action

**Expected Result:** Delete action is disabled. Tooltip: "Seed roles cannot be deleted. They are foundational to the platform's access control." No deletion occurs.

### TS-03: Seed Role Deletion Blocked — Deactivated Seed Role

**Precondition:** Deactivated seed role "End-User".

1. Admin selects deactivated "End-User"
2. Admin views the delete action

**Expected Result:** Delete action is disabled despite Deactivated status. Same seed role protection message. Seed protection is permanent and status-independent.

### TS-04: Custom Role Deletion Blocked — Has User Assignments

**Precondition:** Active custom role "Incident Manager" assigned to 5 users and 2 groups.

1. Admin selects "Incident Manager"
2. Admin views the delete action

**Expected Result:** Delete action is disabled. Tooltip: "Remove all assignments to enable deletion (5 users, 2 groups assigned)." No deletion occurs.

### TS-05: Custom Role Deletion Blocked — Has Only Deactivated User Assignments

**Precondition:** Custom role "Old Role" assigned to 3 deactivated users, 0 groups.

1. Admin selects "Old Role"
2. Admin views the delete action

**Expected Result:** Delete action is disabled. Tooltip: "Remove all assignments to enable deletion (3 users, 0 groups assigned)." Assignments to deactivated users still count.

### TS-06: Delete a Deactivated Custom Role with Zero Assignments

**Precondition:** Deactivated custom role "Archived Role" with zero user and group assignments.

1. Admin selects deactivated "Archived Role"
2. Delete action is available (enabled)
3. Admin initiates deletion and confirms

**Expected Result:** Role permanently deleted. No need to reactivate before deleting. Success message displayed. Role removed from all views.

### TS-07: Cancel Deletion

**Precondition:** Custom role "Cleanup Role" with zero assignments.

1. Admin initiates deletion of "Cleanup Role"
2. Confirmation prompt appears
3. Admin cancels

**Expected Result:** Role unchanged. No deletion. No audit event.

### TS-08: Seed Role Deletion — Forced Attempt Blocked

**Precondition:** Active seed role "Agent".

1. Admin triggers the delete action on "Agent" through any means (bypassing the disabled state)

**Expected Result:** System blocks deletion. Message: "Seed roles cannot be deleted. You can deactivate this role instead — deactivation excludes its permissions from access checks while preserving assignments for future reactivation." Role unchanged.

### TS-09: Race Condition — Assignments Added During Deletion Flow

**Precondition:** Custom role "Temp Role" has zero assignments when admin opens detail view.

1. Admin opens "Temp Role" — delete action is available
2. Another admin assigns a user to "Temp Role"
3. First admin confirms deletion

**Expected Result:** System re-validates assignment count. Detects 1 user assignment. Deletion blocked. Error: "This role now has active assignments and cannot be deleted. Please refresh to see the current state."

### TS-10: System Error During Deletion

**Precondition:** Custom role "Delete Me" with zero assignments. System encounters an error.

1. Admin initiates deletion and confirms
2. System error occurs

**Expected Result:** Role unchanged. Error banner: "Something went wrong. Please try again." Admin can retry.

### TS-11: Deleted Role's Name Available for Reuse

**Precondition:** Admin deletes custom role "Incident Triage" (from TS-01).

1. Admin opens role creation form
2. Admin enters name "Incident Triage"
3. Admin submits

**Expected Result:** Uniqueness check passes — no role currently named "Incident Triage". New custom role created successfully.

### TS-12: Custom Role Deletion Blocked — Has Group Assignments Only

**Precondition:** Custom role "Group Role" assigned to 0 users and 3 groups.

1. Admin selects "Group Role"
2. Admin views the delete action

**Expected Result:** Delete action is disabled. Tooltip: "Remove all assignments to enable deletion (0 users, 3 groups assigned)." Group assignments block deletion just like user assignments.

### TS-13: Delete Removes Permission Assignments

**Precondition:** Custom role "Unused Role" with zero user/group assignments but 12 permission assignments (entity-action-scope triplets).

1. Admin deletes "Unused Role"

**Expected Result:** Role permanently deleted. All 12 permission assignments removed. No orphaned permission records remain.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-03.1.01 | Custom roles must be creatable (for deleting custom roles) | Yes — cannot delete a custom role that doesn't exist |
| FE-FND-03.0 (Seed Roles) | Seed roles must exist with protected flag (for enforcing deletion protection) | Yes — seed role protection requires the protected flag |
| US-FND-03.1.03 | Deactivation must be available as the guided alternative when seed role deletion is blocked | Yes — guidance references deactivation as the alternative |

**Constraints:**

- Seed roles cannot be deleted under any circumstance — this is a platform invariant (INV-8)
- Custom role deletion is blocked when any user or group assignments exist (FE-FND-03.1 Decision 3)
- Assignment count includes all assignments regardless of the assigned user's or group's status (consistent with preserved-but-inactive model)
- Deletion is permanent and irreversible — no soft-delete or recovery mechanism for role deletion
- Deletion also removes all permission assignments on the role
- Flat roles — no cascading deletion behavior (INV-4)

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

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin encounters seed role deletion protection and can delete custom roles with zero assignments. Covers both seed role protection (INV-8) and custom role deletion (FE-FND-03.1 Decision 3). Seed roles: delete action disabled with explanation, guidance toward deactivation. Custom roles with assignments: delete action disabled with assignment count, admin must unassign first. Assignment count includes all assignments regardless of user/group status (consistent with preserved-but-inactive model). Custom roles with zero assignments: confirmation required, permanent deletion, name released for reuse, permission assignments removed. Deactivated custom roles deletable without reactivation. Main flow: delete custom role with zero assignments. 5 alternate flows (seed blocked, assignments blocked, deactivated custom, cancel, deactivated seed blocked). 2 failure flows (system error, race condition). 3 business rules (seed protection, assignment protection, eligibility). 4 audit events (deleted, seed blocked, assignment blocked, system error). 3 analytics events (deleted, seed attempt, assignment block). 4 edge cases (race condition, deactivated user assignments, deactivated seed role, name reuse). 13 test scenarios. 16/16 quality checklist passed.
