# Story Title & Metadata

**Story ID:** US-FND-03.1.05
**Epic:** Role & Permission Management (EP-FND-03)
**Feature:** Role CRUD (FE-FND-03.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** None

---

# User Story

As a **Platform Admin**,
I want **to see a list of all roles showing each role's type, status, and assignment context**,
So that **I can browse the complete role directory, understand which roles are active, how they are being used, and navigate to any role to manage it**.

**Success Definition:**
The admin opens the role management area and sees every role in the system — seed and custom, active and deactivated — with type, status, description, and assignment counts at a glance. The admin can sort the list, navigate to any role's detail view, and initiate role creation from this view.

---

# Preconditions

- Actor is authenticated and has Platform Admin role (or equivalent permissions for role management)
- Platform is initialized with seed roles (FE-FND-03.0 completed)
- Role management area is accessible

---

# Out of Scope / Not Covered

- Role detail view — the list navigates to the detail view, but the detail view's layout and content are defined by the individual role management stories (create, edit, deactivate, delete)
- Filtering or searching roles by name — the prototype's role count is small enough that a scrollable list with sorting suffices; filtering can be added if the role count grows
- Inline actions on the list (edit, deactivate, delete from the list row) — all management actions are accessed from the role detail view

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin navigates to the role management area
2. System retrieves all roles (seed and custom, active and deactivated) and displays them in a scrollable list
3. The list header displays the total role count with status breakdown: "[N] roles ([X] active, [Y] deactivated)"
4. Roles are sorted by default: Seed roles first, then Custom roles; within each type, alphabetically by name (A–Z)
5. Each role entry displays the following summary information:
   - **Role Name** — displayed as the primary identifier
   - **Type** — "Seed" or "Custom" badge distinguishing platform-provided from admin-created roles
   - **Status** — "Active" or "Deactivated" indicator; deactivated roles are visually subdued with muted text in addition to the text label
   - **Description** — first line of the role's description, truncated with an ellipsis if it exceeds the available space; full description visible on hover or focus
   - **User Assignments** — count of users currently assigned this role
   - **Group Assignments** — count of groups currently assigned this role
   - **Permission Count** — count of permissions currently assigned to this role
6. Admin clicks a role entry → system navigates to that role's detail view
7. A "Create Role" action is prominently available in the list header — entry point for the create custom role flow

**End State:**
- Admin sees a complete, organized view of all roles in the system with key summary information per role
- Admin can sort by any column, navigate to any role's detail view, and initiate role creation
- The total count and status breakdown provide immediate directory insight

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Only Seed Roles Exist (No Custom Roles)

**Trigger Condition:**
- Platform is freshly initialized — only the 3 seed roles (Admin, Agent, End-User) exist

**Flow:**
1. Admin navigates to the role management area
2. System displays the 3 seed roles in the list
3. Below the list, a guidance message is displayed: "Only seed roles exist. Create a custom role to tailor access control to your organization."
4. The "Create Role" action is prominently available

**End State:**
- Admin sees the 3 seed roles and is guided toward creating custom roles. The list is functional — seed roles are clickable and sortable.

### Alternate Flow B — Sort by a Different Column

**Trigger Condition:**
- Admin clicks a column header other than the default sort

**Flow:**
1. Admin clicks a column header (e.g., "User Assignments")
2. System re-sorts the list by the selected column in its default direction (User Assignments: highest first)
3. The sort indicator moves to the selected column with the appropriate direction arrow
4. Admin clicks the same column header again → sort direction toggles (e.g., User Assignments: lowest first)

**Sortable columns and default directions:**

| Column | Default Sort Direction | Toggle Direction |
|---|---|---|
| Role Name | A–Z | Z–A |
| Type | Seed first | Custom first |
| Status | Active first | Deactivated first |
| User Assignments | Highest first | Lowest first |
| Group Assignments | Highest first | Lowest first |
| Permission Count | Highest first | Lowest first |

**End State:**
- List is sorted by the selected column and direction. The active sort column and direction are visually indicated. Admin can toggle direction or select a different column.

### Alternate Flow C — All Roles Deactivated

**Trigger Condition:**
- Every role in the system (seed and custom) has been deactivated

**Flow:**
1. Admin navigates to the role management area
2. System displays all roles with Deactivated status
3. List header shows: "[N] roles (0 active, [N] deactivated)"
4. All role entries are visually subdued

**End State:**
- Admin sees the complete list with all roles deactivated. This is a valid but unusual state — the admin can reactivate roles from their detail views.

---

## Failure & Recovery Flows

### Failure Scenario — System Error Loading Role List

**Trigger Condition:**
- System encounters an error while retrieving the role data

**System Behavior (Functional):**
- Role list cannot be displayed
- Error is logged for operational troubleshooting

**User Experience (User-Facing):**
- Message displayed in the list area: "Unable to load roles. Please try again."
- A retry action is available

**Recovery / Retry Behavior:**
- Admin clicks retry to reload the role list
- If the error persists, admin contacts support

---

## Field Definitions

No editable fields. This is a read-only list view.

**Summary fields displayed per role entry:**

| Field | Source | Display Behavior |
|---|---|---|
| Role Name | Role's current name | Displayed in full (max 100 characters per role name field definition). Primary identifier — clickable to navigate to detail view. |
| Type | Seed or Custom | Displayed as a badge. Seed roles distinguished visually from Custom roles. |
| Status | Active or Deactivated | Displayed as a text indicator. Deactivated roles have muted visual emphasis in addition to the text label. |
| Description | Role's current description | Truncated to one line with ellipsis. Full text visible on hover or focus. Empty if no description set. |
| User Assignments | Count of users assigned this role | Numeric count. Includes assignments to both active and deactivated users (consistent with preserved-but-inactive model). |
| Group Assignments | Count of groups assigned this role | Numeric count. Includes assignments to both active and deactivated groups. |
| Permission Count | Count of entity-action-scope permissions assigned to this role | Numeric count. Zero for newly created roles that have no permissions yet. |

**List header information:**

| Field | Display |
|---|---|
| Total Role Count | "[N] roles" |
| Status Breakdown | "([X] active, [Y] deactivated)" |

---

## Validation Rules

No validation rules — this is a read-only list view with no user input.

---

## Limits & Thresholds

No system-level limits apply. The prototype does not impose a maximum number of roles. The list displays all roles in a single scrollable view without pagination.

---

### State Transitions (If Applicable)

No state transitions — this story is a read-only view. State changes to roles are handled by the create, edit, deactivate, and delete stories, and the list reflects those changes immediately.

---

## Notifications

No notifications in this story. Viewing the role list is a read-only action.

---

## Audit Events

No audit events. Viewing the role list is a read-only operation that does not modify state. Audit events for role management actions (create, edit, deactivate, delete) are defined in their respective stories.

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Role list viewed | Admin navigates to the role management area | Role management engagement — admin is actively browsing the role directory | Role management area visit frequency, admin engagement with access control configuration |
| Role list sorted | Admin changes the sort column or direction | Usage pattern — which columns admin finds most useful for organizing roles | Sort column usage distribution, admin workflow patterns |
| Role detail navigated from list | Admin clicks a role entry to view its details | Role interest — which roles admin is actively managing | Most-viewed roles, seed vs custom role management frequency |

---

## Data Lifecycle

No PII or sensitive data created or displayed by this story. Role names, descriptions, types, statuses, and assignment counts are organizational configuration data, not personal data.

---

## Edge Cases & Handling

### Edge Case 1 — Role Created, Edited, Deactivated, or Deleted by Another Admin While Viewing the List

**Scenario:** Admin A is viewing the role list. Admin B creates a new role, edits a role's name, deactivates a role, or deletes a role.

**System Behavior:** The role list displays the state at the time it was loaded. Changes by other admins are reflected when Admin A refreshes or re-navigates to the list. There is no real-time push update — the list is a point-in-time snapshot.

**User Experience:** Admin A sees the list as it was when loaded. Navigating to a role that has been deleted by another admin results in a "Role not found" message with navigation back to the list.

### Edge Case 2 — Role with Zero Permissions, Zero Assignments

**Scenario:** A newly created custom role has no permissions assigned and no user or group assignments.

**System Behavior:** The role appears in the list with 0 for all counts.

**User Experience:** Admin sees the role with "0" for user assignments, group assignments, and permission count. This is a valid state for a newly created role — the admin is expected to assign permissions and then assign the role to users/groups.

### Edge Case 3 — Role with Very Long Description

**Scenario:** A role has a description that is close to the 500-character maximum.

**System Behavior:** Description is truncated to one line with an ellipsis in the list view.

**User Experience:** Admin sees the first portion of the description. Full text is accessible on hover or focus. Admin can navigate to the role detail view for the complete description.

### Edge Case 4 — Navigating to a Deleted Role

**Scenario:** Admin bookmarked or directly navigates to a role that has since been deleted.

**System Behavior:** The role no longer exists. System cannot display the detail view.

**User Experience:** Message displayed: "This role no longer exists." Navigation provided back to the role list.

---

## Accessibility Notes

- **Focus management:** When navigating to the role list, focus moves to the list heading or the first role entry. When returning from a role detail view, focus returns to the role entry that was previously selected (or the first entry if the role was deleted). When the list fails to load, focus moves to the error message and retry action.
- **Screen reader announcements:** List header count "[N] roles ([X] active, [Y] deactivated)" is announced when the list loads. Sort changes are announced: "Sorted by [column], [direction]." Guidance message for seed-roles-only state is announced.
- **Keyboard interaction:** Tab navigates between role entries, column headers, and the "Create Role" action. Enter activates a role entry (navigates to detail) or a column header (changes sort). Arrow keys navigate between role entries within the list. Standard keyboard patterns — no story-specific additions.
- **Visual indicators:** Status (Active/Deactivated) uses text labels plus visual muting for deactivated — not color alone. Type (Seed/Custom) uses text badges — not color alone. Sort direction uses directional arrows plus the currently sorted column is visually highlighted.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- The role list displays all roles in the system — seed and custom, active and deactivated
- Each role entry shows: name, type (Seed/Custom), status (Active/Deactivated), description (truncated), user assignment count, group assignment count, and permission count
- The list header shows the total role count with status breakdown
- Default sort is Seed roles first, then Custom roles, alphabetically by name within each type
- Admin can sort by any displayed column (name, type, status, user assignments, group assignments, permission count) with togglable direction
- The sort indicator visually shows the active sort column and direction
- Admin can click any role entry to navigate to that role's detail view
- A "Create Role" action is available from the list view
- When only seed roles exist, a guidance message encourages creating custom roles
- Deactivated roles are visually subdued with muted text in addition to the Deactivated text label
- The list is a single scrollable view without pagination
- Assignment counts include all assignments regardless of the assigned user's or group's status (consistent with preserved-but-inactive model)
- The list reflects the state at the time of loading — role changes by other admins appear on refresh
- Navigating to a deleted role shows "This role no longer exists" with a link back to the list

## Non-Functional Acceptance Criteria

- Role list loads and displays within 2 seconds (user-perceived)
- Sort changes reflect within 1 second
- The list view is fully navigable by keyboard
- Status and type indicators are perceivable without relying on color alone

---

## Test Scenarios

### TS-01: View Role List with Seed and Custom Roles (Happy Path)

**Precondition:** Platform has 3 seed roles (Admin, Agent, End-User) all active, plus 2 custom roles ("Incident Manager" active, "Reviewer" active).

1. Admin navigates to the role management area

**Expected Result:** List displays 5 roles. Header: "5 roles (5 active, 0 deactivated)". Seed roles (Admin, Agent, End-User) appear first, then custom roles (Incident Manager, Reviewer) — all sorted alphabetically within type. Each entry shows name, type badge, Active status, description, assignment counts, and permission count. "Create Role" action available.

### TS-02: Only Seed Roles Exist

**Precondition:** Freshly initialized platform — only 3 seed roles exist.

1. Admin navigates to the role management area

**Expected Result:** List displays 3 seed roles. Header: "3 roles (3 active, 0 deactivated)". Guidance message: "Only seed roles exist. Create a custom role to tailor access control to your organization." "Create Role" action prominent.

### TS-03: Mix of Active and Deactivated Roles

**Precondition:** 3 seed roles (Admin active, Agent active, End-User deactivated), 2 custom roles ("Incident Manager" active, "Old Role" deactivated).

1. Admin navigates to the role management area

**Expected Result:** List displays 5 roles. Header: "5 roles (3 active, 2 deactivated)". Deactivated roles (End-User, Old Role) appear with muted visual emphasis and "Deactivated" text label. Active roles appear with full emphasis and "Active" text label.

### TS-04: Sort by User Assignments

**Precondition:** Multiple roles with varying user assignment counts.

1. Admin clicks the "User Assignments" column header

**Expected Result:** List re-sorts by user assignment count, highest first. Sort indicator shows on "User Assignments" column with descending direction. Admin clicks again — toggles to lowest first.

### TS-05: Sort by Name (A–Z / Z–A)

**Precondition:** Multiple roles exist.

1. Admin clicks the "Role Name" column header

**Expected Result:** List sorts alphabetically by name A–Z (ignoring type grouping). Admin clicks again — toggles to Z–A.

### TS-06: Sort by Type

**Precondition:** Mix of seed and custom roles.

1. Admin clicks the "Type" column header

**Expected Result:** Default: Seed roles first, then Custom. Click again: Custom first, then Seed. Alphabetical by name within each group.

### TS-07: Sort by Status

**Precondition:** Mix of active and deactivated roles.

1. Admin clicks the "Status" column header

**Expected Result:** Default: Active first, then Deactivated. Click again: Deactivated first, then Active. Alphabetical by name within each group.

### TS-08: Navigate to Role Detail

**Precondition:** Role "Incident Manager" exists in the list.

1. Admin clicks the "Incident Manager" entry

**Expected Result:** System navigates to the "Incident Manager" role detail view.

### TS-09: Navigate to Create Role

**Precondition:** Admin is viewing the role list.

1. Admin clicks the "Create Role" action

**Expected Result:** System navigates to the role creation form (per the create custom role story).

### TS-10: System Error Loading Role List

**Precondition:** System encounters an error retrieving roles.

1. Admin navigates to the role management area

**Expected Result:** Error message: "Unable to load roles. Please try again." Retry action available. Admin clicks retry — list loads successfully (if error resolved).

### TS-11: Role with Zero Counts

**Precondition:** Newly created custom role "Empty Role" with 0 permissions, 0 user assignments, 0 group assignments.

1. Admin views the role list

**Expected Result:** "Empty Role" appears with 0 for all count columns. Valid state for a newly created role.

### TS-12: Navigating to a Deleted Role

**Precondition:** Admin bookmarked the detail URL for a role that has since been deleted.

1. Admin navigates directly to the deleted role's detail view

**Expected Result:** Message: "This role no longer exists." Link provided to navigate back to the role list.

### TS-13: All Roles Deactivated

**Precondition:** All 3 seed roles and all custom roles are deactivated.

1. Admin navigates to the role management area

**Expected Result:** List displays all roles with Deactivated status. Header: "[N] roles (0 active, [N] deactivated)". All entries visually subdued. Valid but unusual state.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| FE-FND-03.0 (Seed Roles) | Seed roles must exist to appear in the list | Yes — at minimum 3 seed roles should exist |
| US-FND-03.1.01 | Custom roles must be creatable for the list to show more than seed roles | No — list works with seed roles only |

**Constraints:**

- All roles are displayed in a single scrollable list — no pagination (prototype scope, expected <50 roles)
- Assignment counts include all assignments regardless of user/group status (consistent with preserved-but-inactive model)
- The role list is the primary entry point for all role management actions — it must provide clear navigation to role detail views and the create role flow
- Flat roles — no hierarchical grouping or parent-child display (INV-4)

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

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin views a scrollable list of all roles with summary information. 7 summary fields per role entry (name, type badge, status indicator, truncated description, user assignment count, group assignment count, permission count). List header with total count and status breakdown. Default sort: Seed first then Custom, alphabetical within type. 6 sortable columns with togglable direction. Single scrollable view without pagination (prototype scope, <50 roles). "Create Role" action in list header. Guidance message when only seed roles exist. Deactivated roles visually subdued with muted text plus text label. Navigate to detail on click. No audit events (read-only view). 3 analytics events (list viewed, sorted, detail navigated). No PII. Main flow plus 3 alternate flows (seed-only, sort change, all deactivated). 1 failure flow (system error). 4 edge cases (concurrent changes, zero counts, long description, deleted role navigation). 13 test scenarios. 16/16 quality checklist passed.
