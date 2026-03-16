# Story Title & Metadata

**Story ID:** US-FND-02.2.04
**Epic:** User Management (EP-FND-02)
**Feature:** User Role & Group Assignment (FE-FND-02.2)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (retrieves and assembles assignment data from direct roles, group memberships, and group-inherited roles with source attribution)

---

# User Story

As a **Platform Admin**,
I want **to view a user's complete role and group assignment picture — including directly assigned roles, group memberships, and group-inherited roles with source attribution**,
So that **I can understand exactly where the user's permissions come from and make informed decisions about role and group changes**.

**Success Definition:**
The admin sees a clear, organized view of the user's assignments with three distinct sections — directly assigned roles, group memberships, and group-inherited roles — each with source attribution, overlap indicators, and an effective role summary that enables confident permission management decisions.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to view user assignments
- Target user record exists (Active or Deactivated — view is accessible for both, with management actions disabled for deactivated users)

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin navigates to the user's profile
2. Admin opens the assignment management view
3. System retrieves the user's current assignment data and displays the complete assignment picture:

   **Summary Header:**
   - "N effective roles (M direct, K inherited)" — a deduplicated count of the user's total effective roles, broken down by source type. Roles that are both directly assigned and group-inherited are counted once in the total but reflected in both the direct and inherited counts.

   **Section 1 — Directly Assigned Roles:**
   - Each directly assigned role displayed by name
   - If a directly assigned role is also inherited from one or more groups, the entry includes an overlap indicator: "Also inherited from [Group Name]" (or "Also inherited from [Group Name 1], [Group Name 2]" if inherited from multiple groups)
   - Each role entry includes a removal action (enabled for active users)
   - If no roles are directly assigned: "No roles directly assigned."

   **Section 2 — Group Memberships:**
   - Each group the user is a member of, displayed with group name and role count (e.g., "3 roles") or "(no roles)" if the group has zero roles assigned
   - Each group entry includes a removal action (enabled for active users)
   - If user has no group memberships: "Not a member of any groups."

   **Section 3 — Group-Inherited Roles:**
   - Each role inherited from group memberships, displayed with source group attribution (e.g., "Tier-1 Support — from Support Group A")
   - If a role is inherited from multiple groups, it appears once per source group (e.g., "Tier-1 Support — from Support Group A" and "Tier-1 Support — from Escalation Team") — each inheritance path is visible
   - If user has group memberships but no inherited roles (all groups have zero roles): "No roles inherited from groups."
   - If user has no group memberships: section is not displayed (Section 2 already conveys no groups)

4. Management actions are available at the view level: assign roles action, assign groups action (both enabled for active users, disabled for deactivated users)

**End State:**
- The admin sees the complete assignment picture and understands: which roles the user holds directly, which groups the user belongs to, which roles come from group inheritance, and where overlaps exist between direct and inherited roles
- The admin can initiate any management action (assign roles, assign groups, remove a role, remove a group membership) directly from this view

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — User with Only Direct Roles (No Group Memberships)

**Trigger Condition:**
- The user has one or more directly assigned roles but no group memberships

**Flow:**
1. System displays the assignment view
2. Section 1 shows the directly assigned roles (no overlap indicators since there are no groups)
3. Section 2 shows: "Not a member of any groups."
4. Section 3 is not displayed (no groups means no inherited roles)
5. Summary header shows: "N effective roles (N direct, 0 inherited)"

**End State:**
- Admin sees that all of the user's permissions come from direct assignment. Admin can assign groups to enable role inheritance.

### Alternate Flow B — User with Only Group-Inherited Roles (No Direct Roles)

**Trigger Condition:**
- The user has no directly assigned roles but is a member of one or more groups that grant roles

**Flow:**
1. System displays the assignment view
2. Section 1 shows: "No roles directly assigned."
3. Section 2 shows the group memberships with role counts
4. Section 3 shows the inherited roles with source attribution
5. Summary header shows: "N effective roles (0 direct, N inherited)"

**End State:**
- Admin sees that all permissions come from group inheritance. Admin understands that removing any group must be evaluated against the minimum effective role invariant.

### Alternate Flow C — User with Group Memberships but No Inherited Roles

**Trigger Condition:**
- The user is a member of one or more groups, but all groups have zero roles assigned

**Flow:**
1. System displays the assignment view
2. Section 1 shows the user's directly assigned roles (at least one must exist per platform requirement)
3. Section 2 shows the group memberships, each with "(no roles)"
4. Section 3 shows: "No roles inherited from groups."
5. Summary header reflects only direct roles: "N effective roles (N direct, 0 inherited)"

**End State:**
- Admin sees the user is in groups but gains no additional roles from them. When roles are later assigned to those groups, the user will inherit them automatically.

### Alternate Flow D — Deactivated User (Read-Only View)

**Trigger Condition:**
- The target user is in Deactivated status

**Flow:**
1. System displays the assignment view with all data visible
2. All management actions are disabled: assign roles, assign groups, remove role, remove group membership
3. All sections display current data as of deactivation — assignments are frozen

**End State:**
- Admin sees the deactivated user's assignments for reference. No changes can be made. The view serves audit and reference purposes.

### Alternate Flow E — Role Overlap Between Direct and Group-Inherited

**Trigger Condition:**
- One or more roles are both directly assigned to the user and inherited from one or more groups

**Flow:**
1. System displays the assignment view
2. In Section 1, the overlapping role shows an indicator: "Also inherited from [Group Name]"
3. In Section 3, the same role appears attributed to its group source(s)
4. Summary header counts the overlapping role once in the total effective count but reflects it in both the direct and inherited sub-counts

**End State:**
- Admin understands the role has multiple sources. If the admin removes the direct assignment, the role persists via group inheritance. If the admin removes the group membership, the role persists via direct assignment. This enables informed removal decisions.

---

## Failure & Recovery Flows

### Failure Scenario — System Error Loading Assignment Data

**Trigger Condition:**
- System encounters an unexpected error while retrieving the user's assignment data

**System Behavior (Functional):**
- The assignment view cannot be displayed

**User Experience (User-Facing):**
- Message: "Unable to load assignment data. Please try again."
- Displayed in place of the assignment view content
- A retry action is available

**Recovery / Retry Behavior:**
- Admin clicks retry to reload the assignment data
- If the problem persists, admin contacts system support

### Failure Scenario — Partial Data Load (Degraded Mode)

**Trigger Condition:**
- System retrieves some assignment data but encounters a delay or intermittent error loading group-inherited role calculations

**System Behavior (Functional):**
- System displays the data it has (direct roles, group memberships) and indicates that inherited role information is loading or temporarily unavailable

**User Experience (User-Facing):**
- Sections 1 and 2 display normally
- Section 3 shows a loading indicator, or if the load fails: "Unable to load inherited role information. Group memberships are shown above — inherited roles may be temporarily unavailable."
- Summary header shows available counts with a note that inherited count may be incomplete
- Management actions remain available — the admin can still assign or remove based on the data displayed

**Recovery / Retry Behavior:**
- The admin can refresh the view to retry loading inherited role data
- Management actions (assign, remove) perform their own server-side calculations at save time and do not depend on the client-side display being complete

---

## Field Definitions

This story is a read-only display — no user input fields. The following defines the data elements displayed:

| Display Element | Source | Content |
|---|---|---|
| Effective Role Summary | Calculated | "N effective roles (M direct, K inherited)" — deduplicated total, with source breakdown |
| Directly Assigned Role Entry | User's direct role assignments | Role name; overlap indicator if also group-inherited ("Also inherited from [Group Name]"); removal action |
| Group Membership Entry | User's group memberships | Group name; role count (e.g., "3 roles") or "(no roles)"; removal action |
| Group-Inherited Role Entry | Calculated from group memberships and group role assignments | Role name with source group attribution (e.g., "Tier-1 Support — from Support Group A"); one entry per source group if inherited from multiple groups |

---

## Validation Rules

No validation rules — this is a read-only display story. Management actions initiated from this view are validated by their respective stories (direct role assignment, group assignment, removal).

---

## Limits & Thresholds

No system-level limits apply to this story. The assignment view displays all of a user's assignments without pagination — the number of roles and groups per user in prototype scope does not warrant pagination or truncation.

---

### State Transitions (If Applicable)

No state transitions — this story is a read-only view. State changes are owned by the assignment and removal stories.

---

## Notifications

No notifications in this story. Viewing assignments does not trigger any notifications.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| User assignments viewed | Admin opens the assignment management view for a user (Main Flow step 2) | Actor (admin who viewed), target user, timestamp | No PII — organizational identity reference only |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Assignment view opened | Admin opens the assignment management view (Main Flow step 2) | Admin engagement with assignment visibility — how often admins review user permissions | Assignment view adoption, views per user, frequency of review before management actions |
| Assignment view opened for deactivated user | Admin views assignments for a deactivated user (Alternate Flow D) | Deactivated user reference pattern — how often admins reference frozen assignments | Deactivated user audit access frequency |

---

## Data Lifecycle

No PII or sensitive data created by this story. This is a read-only view of organizational data (role assignments, group memberships). No data is created, modified, or stored by this story.

---

## Edge Cases & Handling

### Edge Case 1 — Assignment Data Changes While Admin Is Viewing

**Scenario:** While the admin is viewing the assignment view, another admin assigns or removes a role or group for the same user — the displayed data becomes stale.

**System Behavior:** The assignment view displays a point-in-time snapshot loaded when the view was opened. It does not auto-refresh. Any management action initiated from the view performs its own server-side validation against current state.

**User Experience:** The admin sees the data as of page load. If they initiate a removal and the item has already been removed, the removal story handles the concurrent-admin scenario gracefully. If they initiate an assignment and the item has already been assigned, the assignment story handles the concurrent scenario. No automatic refresh interrupts the admin's review.

### Edge Case 2 — User Has Many Groups with Many Inherited Roles

**Scenario:** A user is a member of numerous groups, each granting several roles. The inherited roles section becomes long with many entries.

**System Behavior:** All inherited roles are displayed — no truncation or pagination in prototype scope. The summary header gives the admin a quick count without needing to scan the full list.

**User Experience:** The admin can scroll through the full list. The summary header ("N effective roles (M direct, K inherited)") provides an at-a-glance understanding. Each inherited role entry clearly attributes its source group.

### Edge Case 3 — Same Role Inherited from Multiple Groups

**Scenario:** "Tier-1 Support" role is assigned to both "Support Group A" and "Escalation Team". The user is a member of both groups.

**System Behavior:** The role appears in Section 3 with two entries, each attributed to its source group. In the effective role summary, the role is counted once in the total (deduplicated) and once in the inherited count.

**User Experience:** The admin sees: "Tier-1 Support — from Support Group A" and "Tier-1 Support — from Escalation Team" as separate entries. This makes it clear that removing the user from one group does not revoke the role — it is also sourced from the other group.

---

## Accessibility Notes

- **Focus management:** When the assignment management view loads, focus is placed on the summary header area. If the view loads with an error, focus moves to the error message. When management actions are initiated from this view, focus transitions follow the respective story's accessibility notes (role assignment, group assignment, removal).
- **Screen reader announcements:** The summary header is announced on view load ("N effective roles, M direct, K inherited"). Each section heading is announced as a landmark or region. Empty state messages ("No roles directly assigned", "Not a member of any groups") are announced within their section context. Overlap indicators ("Also inherited from [Group Name]") are announced as part of the role entry. Group-inherited role entries are announced with full attribution ("Tier-1 Support, from Support Group A"). Loading indicators and error messages are announced when they appear.
- **Keyboard interaction:** Tab moves through the three sections, each assignment entry, and each management action (removal actions on items, assign roles action, assign groups action). Each removal action is focusable and activatable via Enter or Space. Section headings serve as navigation landmarks for screen readers. Standard navigation patterns — no story-specific custom interactions.
- **Visual indicators:** The three sections are visually distinct from each other (headings, spacing, or grouping — not color alone). Overlap indicators use text, not color. Empty state messages are styled as informational text, not error-like. Role count on group entries uses text. Deactivated user state (disabled actions) is indicated by visual styling beyond color alone (e.g., reduced opacity plus disabled label or icon). The distinction between directly assigned roles and group-inherited roles does not rely on color alone — section headings and placement provide the distinction.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can open the assignment management view from a user's profile
- The view displays a summary header with deduplicated effective role count and source breakdown: "N effective roles (M direct, K inherited)"
- Section 1 (Directly Assigned Roles) lists all roles directly assigned to the user, each by name, with a removal action
- If a directly assigned role is also inherited from a group, the entry shows "Also inherited from [Group Name]"
- If no roles are directly assigned, Section 1 shows "No roles directly assigned."
- Section 2 (Group Memberships) lists all groups the user is a member of, each with group name and role count (or "(no roles)")
- Each group entry includes a removal action
- If user has no group memberships, Section 2 shows "Not a member of any groups."
- Section 3 (Group-Inherited Roles) lists all roles inherited from group memberships with source group attribution
- A role inherited from multiple groups appears once per source group with separate attribution
- If user has groups but no inherited roles, Section 3 shows "No roles inherited from groups."
- If user has no groups, Section 3 is not displayed
- Management actions (assign roles, assign groups) are available from the view
- For deactivated users, the view displays all data but all management actions are disabled
- System error loading data displays "Unable to load assignment data. Please try again." with a retry action
- Partial data load shows available sections and indicates inherited role data is temporarily unavailable

## Non-Functional Acceptance Criteria

- Assignment management view loads completely within 1 second (all three sections and summary)
- Focus management follows accessibility notes — summary header on load, error message on failure
- Screen reader users can navigate all three sections and understand source attribution using keyboard only
- The view is usable and informative without relying on color to distinguish sections or states

---

## Test Scenarios

### TS-01: Full Assignment View — Direct Roles, Groups, and Inherited Roles (Happy Path)

**Precondition:** User "Jane Smith" has "Agent" and "End-User" directly assigned. Jane is a member of "Support Group A" (grants "Tier-1 Support") and "Escalation Team" (grants "Tier-2 Support").

1. Admin navigates to Jane Smith's profile
2. Admin opens the assignment management view

**Expected Result:** Summary: "4 effective roles (2 direct, 2 inherited)". Section 1 shows "Agent" and "End-User" with removal actions. Section 2 shows "Support Group A (1 role)" and "Escalation Team (1 role)" with removal actions. Section 3 shows "Tier-1 Support — from Support Group A" and "Tier-2 Support — from Escalation Team". Assign roles and assign groups actions are available.

### TS-02: User with Only Direct Roles

**Precondition:** User "John Doe" has "Agent" directly assigned. No group memberships.

1. Admin opens John Doe's assignment management view

**Expected Result:** Summary: "1 effective role (1 direct, 0 inherited)". Section 1 shows "Agent". Section 2 shows "Not a member of any groups." Section 3 is not displayed. Assign roles and assign groups actions available.

### TS-03: User with Only Group-Inherited Roles

**Precondition:** User "Jane Smith" has no directly assigned roles. Jane is a member of "Support Group A" which grants "Tier-1 Support".

1. Admin opens Jane Smith's assignment management view

**Expected Result:** Summary: "1 effective role (0 direct, 1 inherited)". Section 1 shows "No roles directly assigned." Section 2 shows "Support Group A (1 role)". Section 3 shows "Tier-1 Support — from Support Group A".

### TS-04: User with Group Memberships but No Inherited Roles

**Precondition:** User "John Doe" has "Agent" directly assigned. John is a member of "Empty Group" which has no roles.

1. Admin opens John Doe's assignment management view

**Expected Result:** Summary: "1 effective role (1 direct, 0 inherited)". Section 1 shows "Agent". Section 2 shows "Empty Group (no roles)". Section 3 shows "No roles inherited from groups."

### TS-05: Role Overlap — Direct and Group-Inherited

**Precondition:** User "Jane Smith" has "Tier-1 Support" directly assigned. Jane is a member of "Support Group A" which also grants "Tier-1 Support".

1. Admin opens Jane Smith's assignment management view

**Expected Result:** Summary: "1 effective role (1 direct, 1 inherited)" — the deduplicated total is 1. Section 1 shows "Tier-1 Support" with overlap indicator: "Also inherited from Support Group A". Section 3 shows "Tier-1 Support — from Support Group A".

### TS-06: Same Role Inherited from Multiple Groups

**Precondition:** User "John Doe" has "Agent" directly assigned. John is a member of "Support Group A" and "Escalation Team", both of which grant "Tier-1 Support".

1. Admin opens John Doe's assignment management view

**Expected Result:** Summary: "2 effective roles (1 direct, 1 inherited)" — deduplicated total is 2 (Agent + Tier-1 Support). Section 3 shows two entries: "Tier-1 Support — from Support Group A" and "Tier-1 Support — from Escalation Team". Both inheritance paths are visible.

### TS-07: Deactivated User — Read-Only View

**Precondition:** User "Former Employee" is in Deactivated status with "Agent" role and membership in "Support Group A".

1. Admin opens the deactivated user's assignment management view

**Expected Result:** All three sections display data correctly. Summary header shows effective role count. All management actions (assign roles, assign groups, remove role, remove group) are disabled. Data is visible for reference and audit purposes.

### TS-08: System Error Loading Assignment Data

**Precondition:** System encounters an error retrieving assignment data for a user.

1. Admin opens the assignment management view

**Expected Result:** Message: "Unable to load assignment data. Please try again." displayed in place of the view content. Retry action available.

### TS-09: Partial Data Load — Inherited Roles Unavailable

**Precondition:** Direct roles and group memberships load successfully, but inherited role calculation fails.

1. Admin opens the assignment management view

**Expected Result:** Sections 1 and 2 display normally. Section 3 shows: "Unable to load inherited role information. Group memberships are shown above — inherited roles may be temporarily unavailable." Summary header notes that inherited count may be incomplete. Management actions remain available.

### TS-10: User with No Assignments Beyond Minimum

**Precondition:** User "Jane Smith" has exactly one directly assigned role: "End-User". No group memberships.

1. Admin opens Jane Smith's assignment management view

**Expected Result:** Summary: "1 effective role (1 direct, 0 inherited)". Section 1 shows "End-User" with removal action. Section 2 shows "Not a member of any groups." Section 3 not displayed. The removal action on "End-User" is present — the minimum effective role invariant is enforced by the removal story, not this view.

### TS-11: Overlap Indicator with Multiple Group Sources

**Precondition:** User "John Doe" has "Tier-1 Support" directly assigned. John is a member of "Support Group A" and "Escalation Team", both of which also grant "Tier-1 Support".

1. Admin opens John Doe's assignment management view

**Expected Result:** Section 1 shows "Tier-1 Support" with overlap indicator: "Also inherited from Support Group A, Escalation Team". Section 3 shows two entries: "Tier-1 Support — from Support Group A" and "Tier-1 Support — from Escalation Team".

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-02.1.01 | User records must exist to view their assignments | Yes — no users to view without creation |
| US-FND-02.2.01 | Direct role assignment story establishes the directly assigned roles displayed in Section 1 | No — the view functions with only creation-time roles; additional role assignments enrich the display |
| US-FND-02.2.02 | Group assignment story establishes the group memberships displayed in Section 2 and the inherited roles in Section 3 | No — the view functions without group memberships; group sections show empty states |
| EP-FND-03 (Role & Permission Management) | Role data (names) must exist for display in all sections | Yes — roles must exist to be displayed |
| EP-FND-04 (Group Management) | Group data (names, role assignments) must exist for display in Sections 2 and 3 | No — the view functions without groups; group sections show empty states when no groups exist |

**Constraints:**

- Only Platform Admins can view the assignment management view
- The view is read-only — all mutations are owned by the assignment and removal stories
- Deactivated users' assignments are viewable but not modifiable
- All assignment data is displayed without pagination or truncation in prototype scope
- The effective role summary uses deduplicated counts — a role present in both direct and inherited sources is counted once in the total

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. User-facing read-only display story: Platform Admin views a user's complete role and group assignment picture. Three-section display: (1) directly assigned roles with overlap indicators for roles also group-inherited, (2) group memberships with role count, (3) group-inherited roles with source group attribution. Summary header with deduplicated effective role count and source breakdown. 5 alternate flows (only direct roles, only group-inherited roles, groups with no roles, deactivated user read-only, role overlap between direct and inherited). 2 failure flows (system error, partial data load with degraded display). No input fields — read-only display with 4 display element types defined. No validation rules — mutations owned by other stories. No state transitions. No notifications. 1 audit event (assignments viewed). 2 analytics events (view opened, deactivated user view). No PII created. 3 edge cases (stale data during concurrent admin changes, many groups with many inherited roles, same role from multiple groups). 11 test scenarios covering all section combinations, overlap indicators, deactivated user, error states, and multi-source inheritance. 16/16 quality checklist passed.
