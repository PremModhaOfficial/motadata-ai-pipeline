# Story Title & Metadata

**Story ID:** US-FND-02.2.03
**Epic:** User Management (EP-FND-02)
**Feature:** User Role & Group Assignment (FE-FND-02.2)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (evaluates minimum effective role invariant, calculates net impact of group removal, validates user and item status, revokes permissions)

---

# User Story

As a **Platform Admin**,
I want **to remove a directly assigned role or a group membership from a user**,
So that **the user's effective permissions are narrowed to reflect their current responsibilities — with the platform ensuring the user always retains at least one effective role to remain functional**.

**Success Definition:**
The admin identifies a role or group to remove, reviews the impact (including which permissions will be revoked), confirms the action, and the system completes the removal — updating the user's effective permissions immediately while guaranteeing the user is never left with zero roles.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to manage user assignments
- Target user record exists with Active status (deactivated users are blocked by the deactivated-user prevention story)
- The user has at least one directly assigned role or group membership that could be removed

---

# Out of Scope / Not Covered

- Assigning roles directly to a user — handled by the direct role assignment story within this feature; this story handles removal only
- Adding a user to groups — handled by the group assignment story within this feature; this story handles membership removal only
- Assigning or removing roles from a group (changing which roles a group grants its members) — handled by EP-FND-04 (Group Management); this story removes the user's membership in the group, not the group's role configuration
- Detailed read-only assignment view specification — the assignment view is displayed here as the starting point for identifying what to remove, but the complete display specification is owned by the view assignments story

---

# Functional Description

## Main Flow A — Remove a Directly Assigned Role (Happy Path)

1. Platform Admin navigates to the user's assignment management view from the user's profile
2. System displays the user's current assignments: directly assigned roles, group memberships, and group-inherited roles with source group attribution
3. Admin identifies a directly assigned role to remove and initiates the removal action on that specific role
4. System evaluates the minimum effective role invariant: after removing this direct role, will the user still have at least one effective role from any source (remaining direct roles + roles inherited from all current group memberships)?
5. Invariant check passes — system displays a removal confirmation: "Remove [Role Name] from [User Name]'s direct assignments?"
6. Admin confirms the removal
7. System validates at save time: target user is still Active, the role is still directly assigned to the user
8. System removes the direct role assignment
9. System displays a success confirmation: "[Role Name] has been removed from [User Name]'s direct assignments."
10. The assignment view updates — the removed role no longer appears in the directly assigned section; effective permissions are revoked on the next permission check

**End State:**
- The role is no longer directly assigned to the user
- If the same role is also inherited from a group, the user still holds the role via group inheritance — only the direct assignment source is removed
- The user retains at least one effective role (invariant guaranteed)
- The admin sees a success confirmation and the updated assignment view

---

## Main Flow B — Remove a Group Membership (Happy Path)

1. Platform Admin navigates to the user's assignment management view from the user's profile
2. System displays the user's current assignments: directly assigned roles, group memberships, and group-inherited roles with source group attribution
3. Admin identifies a group membership to remove and initiates the removal action on that specific group
4. System calculates the net impact of removal: which roles inherited from this group will actually be lost? Roles that are also directly assigned or inherited from another group are retained — only roles exclusively sourced from this group are revoked
5. System evaluates the minimum effective role invariant: after removing this group membership and the net-lost roles, will the user still have at least one effective role from any source?
6. Invariant check passes — system displays a removal confirmation with impact summary:
   - "Remove [User Name] from [Group Name]?"
   - **Roles that will be revoked:** list of roles exclusively sourced from this group (these will be lost)
   - **Roles retained from other sources:** list of roles that are also directly assigned or inherited from another group, with source noted (e.g., "[Role X] — retained, also directly assigned" or "[Role Y] — retained, inherited from [Other Group Name]")
   - If the group has no roles: "This group has no roles assigned — no permissions will be affected."
7. Admin confirms the removal
8. System validates at save time: target user is still Active, the user is still a member of this group
9. System removes the group membership — roles exclusively inherited from this group are revoked; roles with other sources are unaffected
10. System displays a success confirmation: "[User Name] has been removed from [Group Name]." with a summary of roles revoked (if any)
11. The assignment view updates — the group no longer appears in the group memberships section; exclusively inherited roles are removed from the group-inherited roles section; roles retained from other sources remain; effective permissions are recalculated on the next permission check

**End State:**
- The user is no longer a member of the group
- Roles exclusively inherited from that group are revoked
- Roles also sourced from direct assignment or other groups are unaffected
- The user retains at least one effective role (invariant guaranteed)
- The admin sees a success confirmation with impact summary and the updated assignment view

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Remove Last Direct Role, Group-Inherited Roles Cover the Minimum

**Trigger Condition:**
- Admin removes the user's last directly assigned role, but the user inherits at least one role from group memberships

**Flow:**
1. Admin initiates removal of the last directly assigned role
2. System evaluates invariant: user has zero direct roles after removal, but group-inherited roles exist — invariant passes
3. Confirmation displayed as per Main Flow A
4. Admin confirms — role removed

**End State:**
- The user has no directly assigned roles. All effective roles come from group inheritance. The user remains functional. The assignment view shows the directly assigned section as empty and the group-inherited roles section populated.

### Alternate Flow B — Remove Group with No Roles Assigned

**Trigger Condition:**
- Admin removes the user from a group that has no roles currently assigned to it

**Flow:**
1. Admin initiates removal of the group membership
2. System detects the group has no roles — no impact on effective permissions, invariant check trivially passes
3. Confirmation displayed: "Remove [User Name] from [Group Name]? This group has no roles assigned — no permissions will be affected."
4. Admin confirms — membership removed

**End State:**
- The user is no longer a member of the group. No change to effective permissions. The group disappears from the group memberships section.

### Alternate Flow C — Remove Role That Is Also Group-Inherited

**Trigger Condition:**
- Admin removes a directly assigned role that the user also inherits from a group membership

**Flow:**
1. Admin initiates removal of the directly assigned role
2. System evaluates invariant: the role will still exist via group inheritance, plus any other direct/inherited roles — invariant passes
3. Confirmation displayed: "Remove [Role Name] from [User Name]'s direct assignments? Note: [User Name] also inherits this role from [Group Name] — the role will remain in effect via group inheritance."
4. Admin confirms — direct assignment removed

**End State:**
- The direct assignment is removed. The role persists via group inheritance. The assignment view shows the role only in the group-inherited section (no longer in direct section). Effective permissions are unchanged because the role is still active via group inheritance.

### Alternate Flow D — Remove Group Membership, All Inherited Roles Retained from Other Sources

**Trigger Condition:**
- Admin removes a group membership, but every role the group grants is also directly assigned or inherited from another group

**Flow:**
1. Admin initiates removal of the group membership
2. System calculates net impact: all roles from this group are retained from other sources — zero roles will be revoked
3. Confirmation displayed: "Remove [User Name] from [Group Name]?" with impact summary listing each role as retained from its other source. No roles revoked.
4. Admin confirms — membership removed

**End State:**
- The user is no longer a member of the group. No roles are lost because all were sourced elsewhere. The assignment view removes the group from memberships; inherited roles from the group are no longer attributed to this group but remain attributed to their other sources.

---

## Failure & Recovery Flows

### Failure Scenario — Removal Would Leave Zero Effective Roles (Blocked)

**Trigger Condition:**
- Removing a directly assigned role would leave the user with zero effective roles (no remaining direct roles and no group-inherited roles)
- OR removing a group membership would leave the user with zero effective roles (the net-lost roles plus any remaining roles from other sources totals zero)

**System Behavior (Functional):**
- System detects that the removal would violate the minimum effective role invariant
- The removal is blocked — no confirmation dialog is shown
- No changes are saved

**User Experience (User-Facing):**
- For role removal: "Cannot remove [Role Name]. [User Name] must have at least one effective role. Assign another role or add [User Name] to a role-bearing group before removing this role."
- For group removal: "Cannot remove [User Name] from [Group Name]. This would leave [User Name] with no effective roles. Assign a direct role or add [User Name] to another role-bearing group before removing this group membership."
- Displayed as a form-level banner in the assignment view
- The removal action remains available (not disabled) — the admin can retry after resolving the dependency

**Recovery / Retry Behavior:**
- Admin assigns another role directly (via the direct role assignment story) or adds the user to a role-bearing group (via the group assignment story), then returns to remove the original item
- The invariant is re-evaluated on the next removal attempt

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

### Failure Scenario — Item Already Removed (Concurrent Admin)

**Trigger Condition:**
- Another admin removes the same direct role or group membership between page load and the current admin's confirmation

**System Behavior (Functional):**
- System validates at save time that the item is still assigned
- If the direct role is no longer assigned, or the user is no longer a member of the group, the operation is a no-op

**User Experience (User-Facing):**
- Message: "This [role/group membership] has already been removed."
- Displayed as an informational banner — no error, since the intended outcome is achieved
- The assignment view refreshes to reflect the current state

**Recovery / Retry Behavior:**
- No recovery needed — the intended outcome (item removed) is already achieved

### Failure Scenario — User Deactivated Between Page Load and Save

**Trigger Condition:**
- Admin loads the assignment view for an Active user, but another admin deactivates the user before the removal is saved

**System Behavior (Functional):**
- System validates user status at save time
- If the user has been deactivated, the removal is rejected — no changes saved

**User Experience (User-Facing):**
- Message: "This user has been deactivated. Assignment changes are no longer permitted."
- Displayed as a form-level banner
- All assignment actions are disabled

**Recovery / Retry Behavior:**
- No recovery — the user has been deactivated. Admin returns to the user's profile or the directory.

### Failure Scenario — System Error During Save

**Trigger Condition:**
- System encounters an unexpected error while processing the removal

**System Behavior (Functional):**
- No changes are saved — the user's existing assignments remain unchanged

**User Experience (User-Facing):**
- Message: "Unable to complete the removal. Please try again."
- Displayed as a form-level banner

**Recovery / Retry Behavior:**
- Admin retries the removal action
- If the problem persists, admin contacts system support

### Failure Scenario — Invariant State Changed Between Check and Save

**Trigger Condition:**
- The invariant check passes when the admin initiates removal, but between the confirmation display and the admin's confirm action, another admin removes a different role or group from the same user — changing the effective role count such that the original removal would now violate the invariant

**System Behavior (Functional):**
- System re-evaluates the minimum effective role invariant at save time (not only at confirmation display time)
- If the removal would now leave the user with zero effective roles, the save is rejected

**User Experience (User-Facing):**
- Message: "Cannot complete this removal. [User Name]'s assignments have changed — this removal would now leave them with no effective roles. Please review the current assignments and try again."
- Displayed as a form-level banner
- The assignment view refreshes to reflect the current state

**Recovery / Retry Behavior:**
- Admin reviews the updated assignment view, resolves the dependency (assign another role or group), then retries the removal

---

## Field Definitions

This story does not introduce new input fields. The admin interacts with existing assignment items displayed in the assignment view — initiating removal on a specific directly assigned role or group membership. No free-text input.

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Removal target | Removing this item would leave the user with zero effective roles (from any source) | Cannot remove [item]. [User Name] must have at least one effective role. Assign another role or add [User Name] to a role-bearing group before removing this [role/group membership]. | Form-level banner |
| V-02 | User status | Target user has been deactivated at save time | This user has been deactivated. Assignment changes are no longer permitted. | Form-level banner |
| V-03 | Removal target | The item has already been removed by another admin at save time | This [role/group membership] has already been removed. | Informational banner |
| V-04 | Removal target | Invariant check passed at confirmation but would now fail at save time due to concurrent changes | Cannot complete this removal. [User Name]'s assignments have changed — this removal would now leave them with no effective roles. Please review the current assignments and try again. | Form-level banner |

### Validation Timing

- **On removal initiation:** V-01 (minimum effective role invariant — pre-check before showing confirmation)
- **On save (server-side):** V-01 (re-evaluated), V-02 (user still active), V-03 (item still assigned), V-04 (invariant re-check)

---

## Limits & Thresholds

No system-level limits apply to this story. Assignment removal is restricted to authenticated Platform Admins — no public-facing surface. No rate limiting for prototype scope.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| User has role R directly assigned | User no longer has role R directly assigned | Admin removes direct role assignment and system saves | Assignment view removes role from directly assigned section; if role is also group-inherited, it remains in the inherited section |
| User is a member of group G | User is no longer a member of group G | Admin removes group membership and system saves | Assignment view removes group from memberships section; exclusively inherited roles from group G are revoked; retained roles remain with their other sources |

---

## Notifications

No notifications in this story. Assignment removal changes do not trigger email or in-app notifications.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Direct role removed from user | Admin confirms and system removes a directly assigned role (Main Flow A step 8) | Actor (admin who removed), target user, role removed (name), removal type (direct role), whether role is retained via group inheritance (yes/no with source group), timestamp | No PII in role removal events — user referenced by organizational identity |
| Group membership removed from user | Admin confirms and system removes a group membership (Main Flow B step 9) | Actor (admin who removed), target user, group removed (name), roles revoked (names of roles exclusively lost), roles retained from other sources (names with source), timestamp | No PII |
| Assignment removal blocked — minimum role invariant | System blocks removal because it would leave user with zero effective roles | Actor (admin who attempted), target user, item attempted (role or group name), reason (would leave zero effective roles), current effective role count, timestamp | No PII |
| Assignment removal failed — user deactivated | User deactivated between page load and save | Actor (admin), target user, reason (user deactivated), timestamp | No PII |
| Assignment removal failed — system error | System error during save | Actor (admin), target user, error context (system error), timestamp | No PII |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Role removal initiated | Admin initiates removal of a directly assigned role (Main Flow A step 3) | Admin engagement with permission narrowing — how often admins reduce user access | Permission management activity, removal funnel entry |
| Group removal initiated | Admin initiates removal of a group membership (Main Flow B step 3) | Admin engagement with group management — how often admins restructure team membership | Group management activity, removal funnel entry |
| Removal confirmed and succeeded | Admin confirms and system completes removal (either type) | Successful permission narrowing — governance hygiene signal | Removals per user, removal frequency, role vs. group removal ratio |
| Removal blocked by invariant | System blocks removal due to minimum effective role invariant | Invariant enforcement frequency — indicates how often admins hit the minimum-role constraint | Invariant block rate, common blocked scenarios (last direct role, last group), recovery patterns |
| Removal failed | System error or concurrent state change prevents removal | Removal friction — identifies operational blockers | Removal failure rate, failure reason breakdown |

---

## Data Lifecycle

No PII or sensitive data created by this story. Role and group assignment removals modify organizational relationships (which roles/groups a user holds), not personal data. The user's identity is referenced but not created or modified by this story.

---

## Edge Cases & Handling

### Edge Case 1 — Double-Click on Confirm

**Scenario:** Admin clicks the confirm action twice in rapid succession after the removal confirmation is displayed.

**System Behavior:** The confirm action is disabled after the first click to prevent duplicate processing. Only one removal operation is processed.

**User Experience:** The confirm action becomes non-interactive after the first click and shows a processing indicator. If the removal succeeds, the success confirmation is displayed and the assignment view updates. If it fails, the confirm action is re-enabled and the error is displayed.

### Edge Case 2 — Admin Removes a Role Then Immediately Removes Another

**Scenario:** Admin removes a direct role (succeeds), then immediately initiates removal of another direct role. The invariant check for the second removal must account for the first removal already being complete.

**System Behavior:** Each removal action re-evaluates the invariant against the current assignment state. After the first removal is saved, the second removal's invariant check uses the updated state (one fewer direct role).

**User Experience:** If the second removal would now violate the invariant (because the first removal reduced the effective role count), the admin sees the blocked message. The admin must assign a replacement before proceeding.

### Edge Case 3 — Group Roles Changed Between Page Load and Removal Initiation

**Scenario:** Admin loads the assignment view showing "Support Group A" with 3 inherited roles. Before the admin initiates removal, another admin removes a role from the group — the group now has 2 roles.

**System Behavior:** The invariant check and net impact calculation use the current state at the time of removal initiation (and re-validated at save time). The confirmation shows the actual current roles that will be affected, not the stale page-load data.

**User Experience:** The impact summary in the confirmation reflects the current group role composition. If the assignment view is stale, the confirmation corrects the picture. No error — this is expected behavior.

### Edge Case 4 — Browser Closes After Confirmation Displayed But Before Confirm

**Scenario:** Admin sees the removal confirmation dialog but closes the browser or navigates away without confirming.

**System Behavior:** No removal is processed — changes require explicit confirmation.

**User Experience:** No data is changed. If the admin returns to the assignment view, the item is still assigned.

---

## Accessibility Notes

- **Focus management:** When the admin initiates a removal action, focus moves to the removal confirmation (or the blocked message if the invariant fails). After the admin confirms and the removal succeeds, focus moves to the success confirmation. After a form-level error (user deactivated, system error, invariant re-check failure), focus moves to the error banner. After the blocked message (invariant failed on initiation), focus moves to the blocked message.
- **Screen reader announcements:** The removal confirmation content is announced when displayed, including the impact summary for group removal (roles to be revoked, roles retained). The blocked message is announced when the invariant prevents removal. Success confirmation is announced after removal. Error messages are announced when they appear. The processing state after confirm is announced ("Removing assignment...").
- **Keyboard interaction:** Removal actions on each assignment item are keyboard-accessible (focusable and activatable via Enter or Space). The confirmation presents confirm and cancel actions, both keyboard-accessible. Tab moves between confirm and cancel. Escape dismisses the confirmation without removing. Standard dialog keyboard patterns — no story-specific custom interactions.
- **Visual indicators:** The removal action on each assignment item is visually distinguishable without relying on color alone. The blocked state (invariant failure) uses text and an icon, not color alone. The impact summary in group removal confirmation distinguishes revoked roles from retained roles using text labels, not color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can initiate removal of a directly assigned role from the assignment management view
- Platform Admin can initiate removal of a group membership from the assignment management view
- Before any removal, the system evaluates the minimum effective role invariant — the user must retain at least one effective role from any source (direct or group-inherited) after the removal
- If the invariant would be violated, the removal is blocked with a clear message explaining why and what the admin can do to resolve it
- Removing a directly assigned role shows a confirmation: "Remove [Role Name] from [User Name]'s direct assignments?"
- Removing a group membership shows a confirmation with net impact: roles that will actually be revoked listed separately from roles retained via other sources
- Removing a group with no roles shows simplified confirmation noting no permissions will be affected
- Removing a directly assigned role that is also inherited from a group shows a note that the role will remain via group inheritance
- After confirmed removal, the assignment view updates immediately — removed item no longer appears
- Effective permissions are updated on the next permission check — removed roles are revoked immediately
- Removing the last directly assigned role succeeds if the user has group-inherited roles covering the minimum
- Removing a group membership succeeds if the user has direct roles covering the minimum
- Removing a group membership where all inherited roles are retained from other sources succeeds with no permission impact
- The invariant is re-evaluated at save time to account for concurrent changes — if it would now fail, the removal is rejected
- Assignment removal for deactivated users is blocked — all management actions are disabled
- If the item has already been removed by another admin, the system informs the admin gracefully
- Double-clicking confirm does not process the removal twice
- Each removal is a single-item action — one role or one group per removal

## Non-Functional Acceptance Criteria

- Invariant evaluation and confirmation display complete within 1 second of initiating removal
- Removal saves and confirms within 2 seconds (user-perceived, from confirm to success confirmation)
- Focus management follows accessibility notes — confirmation on initiation, success or error after save
- Screen reader users can complete the entire removal flow using keyboard only

---

## Test Scenarios

### TS-01: Remove Directly Assigned Role — Other Roles Remain (Happy Path)

**Precondition:** User "Jane Smith" has two directly assigned roles: "Agent" and "End-User". No group memberships.

1. Admin navigates to Jane Smith's assignment management view
2. Admin initiates removal of "End-User" role
3. System checks invariant: "Agent" remains → passes
4. Confirmation displayed: "Remove End-User from Jane Smith's direct assignments?"
5. Admin confirms

**Expected Result:** "End-User" removed from direct assignments. Assignment view shows only "Agent". Success confirmation displayed. Audit event recorded with role removed and removal type. Effective permissions updated.

### TS-02: Remove Directly Assigned Role — Group-Inherited Roles Cover the Minimum

**Precondition:** User "John Doe" has one directly assigned role: "End-User". John is a member of "Support Group A" which grants "Tier-1 Support" role.

1. Admin initiates removal of "End-User" (last direct role)
2. System checks invariant: zero direct roles after removal, but "Tier-1 Support" inherited from group → passes
3. Confirmation displayed
4. Admin confirms

**Expected Result:** "End-User" removed. John has no directly assigned roles. "Tier-1 Support" from "Support Group A" remains as the effective role. Invariant satisfied via group inheritance.

### TS-03: Remove Last Effective Role — Blocked

**Precondition:** User "Jane Smith" has one directly assigned role: "Agent". No group memberships (or groups with no roles).

1. Admin initiates removal of "Agent" (last effective role)
2. System checks invariant: zero effective roles after removal → fails

**Expected Result:** Removal blocked. Message: "Cannot remove Agent. Jane Smith must have at least one effective role. Assign another role or add Jane Smith to a role-bearing group before removing this role." No confirmation displayed. No changes saved. Audit event recorded for blocked removal.

### TS-04: Remove Group Membership — Roles Exclusively Inherited (Happy Path)

**Precondition:** User "Jane Smith" has "Agent" directly assigned. Jane is a member of "Support Group A" which grants "Tier-1 Support" role. "Tier-1 Support" is not directly assigned and not inherited from any other group.

1. Admin initiates removal of "Support Group A" membership
2. System calculates net impact: "Tier-1 Support" will be revoked (exclusively from this group)
3. System checks invariant: "Agent" (direct) remains → passes
4. Confirmation: "Remove Jane Smith from Support Group A? Roles that will be revoked: Tier-1 Support."
5. Admin confirms

**Expected Result:** Jane removed from "Support Group A". "Tier-1 Support" revoked. Assignment view shows only "Agent" as direct role, no group memberships. Audit event captures group removed and roles revoked.

### TS-05: Remove Group Membership — Inherited Roles Retained from Other Sources

**Precondition:** User "John Doe" has "Agent" directly assigned and "Tier-1 Support" directly assigned. John is a member of "Support Group A" which also grants "Tier-1 Support".

1. Admin initiates removal of "Support Group A" membership
2. System calculates net impact: "Tier-1 Support" retained (also directly assigned) — zero roles actually revoked
3. Confirmation: "Remove John Doe from Support Group A? Tier-1 Support — retained, also directly assigned. No roles will be revoked."
4. Admin confirms

**Expected Result:** John removed from "Support Group A". "Tier-1 Support" remains via direct assignment. No permissions affected. Audit event captures group removed with roles retained.

### TS-06: Remove Group Membership — Would Leave Zero Effective Roles — Blocked

**Precondition:** User "Jane Smith" has no directly assigned roles. Jane is a member of one group "Support Group A" which grants "Tier-1 Support" (her only effective role).

1. Admin initiates removal of "Support Group A" membership
2. System checks invariant: zero direct roles + zero other group-inherited roles after removal → fails

**Expected Result:** Removal blocked. Message: "Cannot remove Jane Smith from Support Group A. This would leave Jane Smith with no effective roles. Assign a direct role or add Jane Smith to another role-bearing group before removing this group membership." No confirmation. No changes.

### TS-07: Remove Group with No Roles Assigned

**Precondition:** User "John Doe" has "Agent" directly assigned. John is a member of "Empty Group" which has no roles.

1. Admin initiates removal of "Empty Group" membership
2. System detects group has no roles — invariant trivially passes
3. Confirmation: "Remove John Doe from Empty Group? This group has no roles assigned — no permissions will be affected."
4. Admin confirms

**Expected Result:** John removed from "Empty Group". No change to effective permissions. Assignment view updates.

### TS-08: Remove Role Also Inherited from Group

**Precondition:** User "Jane Smith" has "Tier-1 Support" directly assigned. Jane is a member of "Support Group A" which also grants "Tier-1 Support".

1. Admin initiates removal of "Tier-1 Support" (direct assignment)
2. System checks invariant: role still inherited from group → passes
3. Confirmation: "Remove Tier-1 Support from Jane Smith's direct assignments? Note: Jane Smith also inherits this role from Support Group A — the role will remain in effect via group inheritance."
4. Admin confirms

**Expected Result:** Direct assignment removed. "Tier-1 Support" remains via group inheritance. Assignment view shows the role only in the group-inherited section. Effective permissions unchanged.

### TS-09: Deactivated User — Removal Blocked

**Precondition:** User "Former Employee" is in Deactivated status with roles and group memberships.

1. Admin navigates to the deactivated user's assignment management view

**Expected Result:** All management actions disabled. Current assignments visible for reference but cannot be modified.

### TS-10: Item Already Removed by Another Admin

**Precondition:** Admin A and Admin B both view the assignment management for user "Jane Smith". Admin A removes "End-User" role. Admin B then attempts to remove "End-User" role.

1. Admin B initiates removal of "End-User"
2. System detects "End-User" is no longer directly assigned

**Expected Result:** Informational banner: "This role has already been removed." Assignment view refreshes. No error.

### TS-11: User Deactivated Between Page Load and Save

**Precondition:** Admin loads assignment view for active user "Jane Smith". Another admin deactivates Jane before the removal is saved.

1. Admin initiates removal of a role, sees confirmation
2. Admin confirms

**Expected Result:** Form-level banner: "This user has been deactivated. Assignment changes are no longer permitted." All assignment actions disabled. No changes saved.

### TS-12: System Error During Save

**Precondition:** Admin has confirmed a valid removal. System encounters an error during save.

1. Admin confirms removal
2. System fails during save

**Expected Result:** Form-level banner: "Unable to complete the removal. Please try again." No changes saved. User's existing assignments unchanged. Confirm action re-enabled.

### TS-13: Double-Click Prevention

**Precondition:** Admin has confirmed a valid removal.

1. Admin clicks the confirm action twice rapidly

**Expected Result:** Only one removal is processed. Confirm action disabled after first click with processing indicator.

### TS-14: Invariant State Changed Between Check and Save

**Precondition:** User "Jane Smith" has "Agent" and "End-User" directly assigned. Admin A initiates removal of "Agent" — invariant passes (End-User remains). Before Admin A confirms, Admin B removes "End-User".

1. Admin A sees confirmation for removing "Agent"
2. Admin A confirms

**Expected Result:** System re-evaluates invariant at save time: removing "Agent" now leaves zero effective roles → rejected. Form-level banner: "Cannot complete this removal. Jane Smith's assignments have changed — this removal would now leave them with no effective roles. Please review the current assignments and try again." Assignment view refreshes.

### TS-15: Sequential Removals — Second Blocked by Invariant

**Precondition:** User "John Doe" has two directly assigned roles: "Agent" and "End-User". No group memberships.

1. Admin removes "Agent" — invariant passes, "End-User" remains. Removal succeeds.
2. Admin initiates removal of "End-User" (now the last effective role)

**Expected Result:** Invariant fails — removal blocked. Message: "Cannot remove End-User. John Doe must have at least one effective role." Admin must assign another role before proceeding.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-02.2.01 | Direct role assignment story must have established direct role assignments that can be removed | Yes — cannot remove roles that were never assigned |
| US-FND-02.2.02 | Group assignment story must have established group memberships that can be removed | No — this story can function for direct role removal without group memberships; group removal becomes available when memberships exist |
| US-FND-02.1.06 | Deactivated-user prevention story blocks removal actions on deactivated users | No — removal functions without the prevention gate, but deactivated users should be blocked |
| US-FND-02.2.04 | View assignments story specifies the full assignment display that serves as the starting point for removal actions | No — this story includes contextual display sufficient for identifying removal targets |
| EP-FND-03, FE-FND-03.3 (Permission Resolution) | Effective permission recalculation after role/group changes — ensures revoked roles are reflected in access decisions | No — removals are saved regardless; permission resolution operates independently |

**Constraints:**

- Only Platform Admins can remove role assignments or group memberships from users
- The minimum effective role invariant must be enforced — no removal may leave a user with zero effective roles from any source (direct or group-inherited)
- The invariant is evaluated both at removal initiation (pre-check) and at save time (final gate) to handle concurrent changes
- Removal changes take effect immediately — no approval workflow in prototype scope
- One removal per action — the admin removes a single role or group membership per operation
- Deactivated users cannot have assignments removed (enforced by the deactivated-user prevention story)
- Removing a direct role does not affect group-inherited instances of the same role (and vice versa — removing a group does not affect direct assignments of the same roles)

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin removes a directly assigned role or a group membership from a user, with minimum effective role invariant enforcement. Two main flows: (A) remove a directly assigned role with confirmation, (B) remove a group membership with net impact summary showing roles actually revoked vs. roles retained from other sources. 4 alternate flows (last direct role removed with group-inherited covering, group with no roles, role also inherited from group, group with all roles retained from other sources). 6 failure flows (removal blocked by invariant with actionable guidance, deactivated user, item already removed by concurrent admin, user deactivated mid-flow, system error, invariant state changed between check and save). No new input fields — removal acts on existing assignment items. 4 validation rules with dual-timing (on initiation and on save). 2 state transitions (direct role removal, group membership removal). No notifications. 5 audit events (direct role removed, group membership removed with revoked/retained roles, removal blocked by invariant, user deactivated, system error). 5 analytics events (role removal initiated, group removal initiated, removal succeeded, removal blocked by invariant, removal failed). No PII created. 4 edge cases (double-click, sequential removals, group roles changed mid-flow, browser close before confirm). 15 test scenarios covering invariant enforcement, net impact calculation, concurrent admin, and sequential removal blocking. 16/16 quality checklist passed.
