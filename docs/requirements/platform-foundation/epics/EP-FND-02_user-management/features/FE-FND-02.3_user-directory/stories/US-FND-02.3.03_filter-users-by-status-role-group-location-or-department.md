# Story Title & Metadata

**Story ID:** US-FND-02.3.03
**Epic:** User Management (EP-FND-02)
**Feature:** User Directory (FE-FND-02.3)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (retrieves filter options, applies filter logic, assembles filtered results, updates pagination)

---

# User Story

As a **Platform Admin**,
I want **to filter the user directory by status, role, group, location, or department so I can see only users matching specific criteria**,
So that **I can quickly answer operational questions like "how many active agents are there?" or "who is in Support Group A?" without browsing or searching through the entire user list**.

**Success Definition:**
The admin applies one or more filters to the user directory and immediately sees only users matching the selected criteria — with combinable filters, contextual result counts, and the ability to progressively narrow or broaden the result set by adding, removing, or clearing filters.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to view the user directory
- The user directory listing is available (established by the paginated list story)
- User records exist in the system (created via FE-FND-02.1)

---

# Out of Scope / Not Covered

- Searching users by name or email — handled by the search story within this feature; this story defines the filter interaction, which combines with search via AND when both are active
- Saving or bookmarking filter combinations for reuse — not in prototype scope
- Exporting the filtered user list (CSV, PDF) — not in prototype scope
- Filtering by custom or user-defined attributes — only the defined filter types (status, role, group, location, department) are supported

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin views the user directory with the paginated list visible
2. Filter controls are displayed above the user list, alongside the search field. Each filter type is presented as a separate labeled dropdown: **Status**, **Role**, **Group**. Location and Department filters appear automatically when organizational structure data exists (per EP-FND-05.3).
3. A filter type is only visible if data exists for it:
   - **Status** is always visible (every user has a status)
   - **Role** is visible when at least one role exists in the system
   - **Group** is visible when at least one group exists in the system
   - **Location** is visible when at least one user has a location assignment
   - **Department** is visible when at least one user has a department assignment
4. Admin clicks a filter label (e.g., "Role") → a dropdown opens displaying all available values for that filter type as checkboxes
5. Each filter option displays the value name and a count of matching users in parentheses — e.g., "Agent (24)", "End-User (18)". Counts reflect the current result set (accounting for other active filters and any active search), enabling the admin to see the distribution before selecting.
6. Admin selects one or more values by checking the corresponding checkboxes
7. The filter applies immediately upon each selection (no separate "Apply" action) — the directory list updates in real-time to show only matching users
8. Active filter selections are displayed as removable chips below the filter controls. Each chip shows the filter type and value (e.g., "Role: Agent", "Status: Active"). Each chip has a remove button (X).
9. **Combination logic:**
   - Multiple values within the same filter type combine via **OR**: selecting Role "Agent" and Role "End-User" shows users with either role
   - Different filter types combine via **AND**: selecting Status "Active" and Role "Agent" shows only active users who have the Agent role
   - The Role filter matches on **effective roles** (direct + group-inherited) — a user with the Agent role inherited from a group matches the Agent filter
10. The directory header updates to show the filtered count in context: "N of M users (X active, Y deactivated)" — where N is the number of matching users, M is the total, and the status breakdown reflects only the matching set
11. Pagination resets to page 1 after each filter change. If filtered results exceed 25, pagination applies normally. The current sort order is preserved.
12. A "Clear all filters" action is available when any filter is active, allowing the admin to remove all filters in one action

**End State:**
- The directory shows only users matching the selected filter criteria
- Active filters are visible as chips with individual remove actions
- The header displays the contextual count with status breakdown of the matching set
- The admin can add more filters, combine with search, remove individual filters, or clear all

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — No Matching Users After Filtering

**Trigger Condition:**
- The selected filter combination produces zero matching users

**Flow:**
1. Admin applies a filter combination that matches no users (e.g., Status "Deactivated" + Role "Admin" when no deactivated admins exist)
2. The list area displays an empty state message: "No users match the selected filters."
3. Below the message: "Try removing a filter or broadening your criteria."
4. The header updates to: "0 of M users"
5. Active filter chips remain displayed so the admin can remove specific filters to broaden results
6. Pagination controls are hidden

**End State:**
- Admin sees the empty state with active filter chips. Removing any chip immediately updates the list.

### Alternate Flow B — Remove a Single Filter Value

**Trigger Condition:**
- Admin removes one filter value while other filters remain active

**Flow:**
1. Admin clicks the remove button (X) on a specific filter chip (e.g., removes "Role: Agent" while "Status: Active" remains)
2. The system recalculates the result set without the removed filter value
3. The list updates to reflect the broader result set
4. The removed chip disappears; remaining chips stay
5. Header count and pagination update accordingly
6. If the removed value was the last value in its filter type, the dropdown for that filter type returns to its unselected state
7. Filter option counts in all dropdowns update to reflect the new result set

**End State:**
- The directory shows results matching the remaining filters. The removed filter value is deselected.

### Alternate Flow C — Clear All Filters

**Trigger Condition:**
- Admin clicks "Clear all filters"

**Flow:**
1. Admin clicks the "Clear all filters" action
2. All filter selections are removed; all chips disappear
3. If a search term is active (per the search story), the directory reverts to the search-only result set — not the completely unfiltered list
4. If no search is active, the full user list is restored
5. Header count and pagination update accordingly
6. All filter dropdowns return to their unselected state

**End State:**
- All filters cleared. Directory shows the search-only result set (if search active) or the full list (if no search).

### Alternate Flow D — Filter Combined with Active Search (AND)

**Trigger Condition:**
- Admin has a search term active and applies one or more filters, or has filters active and enters a search term

**Flow:**
1. Admin has a search term active — directory shows search results (e.g., 12 users matching "Smith")
2. Admin applies a filter (e.g., Status "Active")
3. The system applies the filter to the search results via AND — only active users matching "Smith" are shown
4. Header updates to reflect the intersection: "8 of 47 users (8 active, 0 deactivated)"
5. Both the search term and filter chips are visible, each independently removable
6. Clearing the search restores the filter-only result set; clearing filters restores the search-only result set; clearing both restores the full list

**End State:**
- Directory shows the AND intersection of search and filter results. Both controls remain independently active and removable.

### Alternate Flow E — Filter Option Counts Show Zero

**Trigger Condition:**
- A filter option has zero matching users in the current result set

**Flow:**
1. Admin has an active filter (e.g., Status "Deactivated") and opens the Role dropdown
2. Some roles show a count of 0 (e.g., "Admin (0)") — meaning no deactivated users have the Admin role
3. The zero-count option is still selectable (the admin may want to confirm no results)
4. If selected, the result set narrows to zero and the empty state is shown

**End State:**
- Admin can see and select zero-count options. Selecting one produces the zero-result empty state, confirming no users match that combination.

### Alternate Flow F — Location and Department Filters Appear

**Trigger Condition:**
- Organizational structure data becomes available (EP-FND-05.3 is complete and at least one user has a location or department assignment)

**Flow:**
1. Admin navigates to the user directory
2. The system detects that location assignment data exists for at least one user
3. A "Location" filter dropdown appears alongside the existing filters (Status, Role, Group)
4. Similarly, if department assignment data exists, a "Department" filter dropdown appears
5. These filters behave identically to the existing filters — dropdown with checkboxes, counts, multi-select with OR within, AND across types, removable chips
6. No changes are required to the existing filter controls — the new filters extend the set automatically

**End State:**
- Location and/or Department filters are available alongside existing filters. All combination logic (AND across types, OR within) applies uniformly.

---

## Failure & Recovery Flows

### Failure Scenario — System Error Loading Filter Options

**Trigger Condition:**
- System encounters an error while retrieving available filter values (role list, group list, etc.) when the admin opens a filter dropdown

**System Behavior (Functional):**
- The filter options cannot be displayed for the affected filter type

**User Experience (User-Facing):**
- The dropdown opens but displays a message: "Unable to load filter options. Please try again."
- A retry action is available within the dropdown
- Other filter types that loaded successfully remain functional
- The directory list continues to display normally (only the affected filter's options are unavailable)

**Recovery / Retry Behavior:**
- Admin clicks retry within the dropdown to reload the filter options
- Admin can close the dropdown and try again later
- Other filters and search remain fully functional

### Failure Scenario — System Error Applying Filter

**Trigger Condition:**
- System encounters an error while applying a selected filter to calculate the result set

**System Behavior (Functional):**
- The filtered results cannot be calculated. The previously displayed list remains visible.

**User Experience (User-Facing):**
- A non-blocking inline message appears near the filter controls: "Filter could not be applied. Please try again."
- The previously displayed list (before the filter selection) remains visible
- The filter chip for the failed selection is not added (the selection did not take effect)
- The dropdown checkbox reverts to its prior state

**Recovery / Retry Behavior:**
- Admin can re-select the filter value to retry
- Admin can select different filter values or use other filters
- If the problem persists, admin can continue browsing without the affected filter

### Failure Scenario — Slow Filter Response (Degraded Mode)

**Trigger Condition:**
- The filter takes longer than expected to calculate and return results

**System Behavior (Functional):**
- System is processing the filter query but response is delayed

**User Experience (User-Facing):**
- A subtle loading indicator appears over the list area when the filter is applied
- The previous list remains visible during loading — no blank screen
- If the filter exceeds 3 seconds, a supplementary message appears: "Applying filter — this is taking longer than usual."
- Once results arrive, the list updates normally and the filter chip is added

**Recovery / Retry Behavior:**
- Admin waits for results to load
- Admin can remove the pending filter selection to cancel (if the chip has not yet appeared, closing the dropdown cancels)

---

## Field Definitions

This story is primarily a filter interaction, not a data entry form. No free-text input fields are defined. The filter controls are selection-based:

| Control | Type | Options | Behavior |
|---|---|---|---|
| Status filter | Multi-select dropdown (checkboxes) | Active, Deactivated | Always visible. Options are static. Each option shows user count. Immediate apply on selection. |
| Role filter | Multi-select dropdown (checkboxes) | All roles in the system (effective roles) | Visible when at least one role exists. Options are dynamic (loaded from role data). Each option shows user count reflecting current result set. Immediate apply on selection. |
| Group filter | Multi-select dropdown (checkboxes) | All groups in the system | Visible when at least one group exists. Options are dynamic (loaded from group data). Each option shows user count reflecting current result set. Immediate apply on selection. |
| Location filter | Multi-select dropdown (checkboxes) | All locations with assigned users | Visible when at least one user has a location assignment (EP-FND-05.3). Options are dynamic. Each option shows user count. Immediate apply on selection. |
| Department filter | Multi-select dropdown (checkboxes) | All departments with assigned users | Visible when at least one user has a department assignment (EP-FND-05.3). Options are dynamic. Each option shows user count. Immediate apply on selection. |
| Active filter chips | Display (removable tags) | One chip per active filter value | Each chip shows "Type: Value" (e.g., "Role: Agent"). Remove button (X) removes that single filter value. |
| Clear all filters | Action | — | Visible when at least one filter is active. Removes all filter selections in one action. |

---

## Validation Rules

No validation rules — filter controls are selection-based with predefined options. No free-text input is involved in filtering. Invalid combinations (zero results) are handled by the empty state in Alternate Flow A.

---

## Limits & Thresholds

| Item | Limit | Scope | System Behavior When Exceeded |
|---|---|---|---|
| Maximum active filter values across all types | No hard limit in prototype scope | Per admin session | All selected values are applied. Performance may degrade with extremely complex combinations, handled by the degraded mode failure flow. |

---

### State Transitions (If Applicable)

No entity state transitions — filtering is a transient interaction that constrains the display without modifying any user records.

---

## Notifications

No notifications in this story. Filtering the directory does not trigger any notifications.

---

## Audit Events

No audit events for this story. Filtering the user directory is a routine navigation aid for Platform Admins. Filter selections are transient interactions, not state-changing actions. Individual user profile views are audited by the profile story. Directory filtering does not warrant per-filter audit records.

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Directory filter applied | Admin selects a filter value from any filter type (Main Flow step 7) | Admin is segmenting the user population — signals analytical usage of the directory beyond simple browsing | Filter adoption rate, filter frequency by type, most-used filter combinations |
| Directory filter removed | Admin removes a single filter chip (Alternate Flow B) | Admin is broadening the result set — signals iterative exploration | Filter adjustment rate, average filters per session |
| Directory filters cleared | Admin clicks "Clear all filters" (Alternate Flow C) | Filter session ended — admin either found what they needed or is starting fresh | Clear-all frequency, filter session duration |
| Directory filter yielded no results | Filter combination produces zero matching users (Alternate Flow A) | Admin asked a question the data couldn't answer — may signal filter UX issues or data gaps | Zero-result rate by filter combination, most common empty combinations |
| Directory filter type used | Admin opens a specific filter dropdown (Main Flow step 4) | Interest in a filter category — even if not selected, opening signals consideration | Filter exploration rate by type, opened-but-not-selected rate |

---

## Data Lifecycle

No PII or sensitive data created by this story. Filter selections are transient — they exist only in the active browser session and are not persisted. The story displays existing PII (name, email) from user records but does not create or modify any data.

---

## Edge Cases & Handling

### Edge Case 1 — Role or Group Created While Admin Has Filters Active

**Scenario:** While the admin is viewing filtered results, another admin creates a new role or group. The filter options list is now stale.

**System Behavior:** Filter option lists are loaded when the dropdown is opened. The new role or group will appear the next time the admin opens the affected filter dropdown. Already-applied filters continue to work with the existing selection.

**User Experience:** The admin sees filter options as of the last dropdown open. Opening the dropdown again loads fresh options. No automatic interruption of the admin's workflow.

### Edge Case 2 — Role or Group Deleted While Admin Has It Selected as a Filter

**Scenario:** While the admin has "Role: Agent" as an active filter, another admin deactivates or removes the Agent role. The filter selection references a role that no longer exists (or is inactive).

**System Behavior:** The next filter recalculation (triggered by any filter/search/page action) detects the stale filter value. The stale chip is automatically removed, and the result set recalculates without it. If no other filters remain, the full list (or search-only set) is restored.

**User Experience:** The admin sees the stale chip disappear and the list update. A brief inline message appears: "A filter was removed because the selected value is no longer available." The remaining filters continue to function.

### Edge Case 3 — All Users Match the Selected Filter

**Scenario:** Admin selects Status "Active" and all users in the system are active. The filter produces the same result as the unfiltered list.

**System Behavior:** The system returns all users. The header shows "47 of 47 users (47 active, 0 deactivated)". The filter chip is active, confirming the selection.

**User Experience:** The admin sees the full list with the filter chip active. The contextual count confirms all users match. The admin may remove the filter or add more to narrow further.

### Edge Case 4 — Multiple Filters Narrow Progressively to Zero

**Scenario:** Admin applies Status "Deactivated" (5 results), then adds Role "Admin" (1 result), then adds Group "Support Group A" (0 results). Each filter progressively narrows.

**System Behavior:** Each filter application recalculates the result set. The option counts in other filter dropdowns update to reflect the progressively narrower set. When the final combination yields zero, the empty state is shown.

**User Experience:** The admin sees the result set shrink with each filter. Filter option counts in dropdowns update dynamically, providing preview of what each additional selection will yield. The zero-result empty state provides guidance to remove a filter.

### Edge Case 5 — Admin Opens Filter Dropdown with Many Options

**Scenario:** The system has a large number of roles (e.g., 50 custom roles). The Role filter dropdown contains many options.

**System Behavior:** The dropdown displays all options in a scrollable list. Options are sorted alphabetically.

**User Experience:** The admin scrolls through the list to find the desired role. The alphabetical sort aids location. (Prototype scope does not include search-within-filter — the admin scrolls or scans visually.)

---

## Accessibility Notes

- **Focus management:** When the admin opens a filter dropdown, focus moves to the first option in the dropdown. When the admin selects or deselects a checkbox, focus remains on that checkbox so the admin can continue selecting. When the dropdown is closed (via clicking outside, pressing Escape, or selecting and moving on), focus returns to the filter label that opened it. When a filter chip is removed, focus moves to the next chip; if no chips remain, focus moves to the first filter label. When "Clear all filters" is activated, focus moves to the first filter label. After filter results update, focus stays on the current control — results update below without stealing focus. After a filter error, the error message is announced but focus remains on the filter control.
- **Screen reader announcements:** When a filter is applied, the updated result count is announced: "12 of 47 users" (or "No users match the selected filters" for zero results). Each checkbox announces its label, count, and checked state (e.g., "Agent, 24 users, unchecked"). When a chip is removed, the updated result count is announced. When "Clear all filters" is activated, "All filters cleared" is announced followed by the result count. Filter option counts update announcements occur when the dropdown is reopened, not live during other filter changes. The loading indicator during slow filter is announced: "Applying filter." Error messages are announced.
- **Keyboard interaction:** Each filter label is reachable via Tab. Enter or Space on a filter label opens its dropdown. Within the dropdown, arrow keys navigate between options. Space toggles the checkbox for the focused option. Escape closes the dropdown and returns focus to the filter label. Tab from the last filter label reaches the active filter chips. Each chip is focusable; Enter or Backspace on a focused chip removes it. The "Clear all filters" action is keyboard-accessible via Tab and activatable via Enter or Space.
- **Visual indicators:** Active filter chips use a distinct visual style (filled background, visible remove button) — not color alone. Checked checkboxes in dropdowns use a checkmark icon — not color alone. The "Clear all filters" action is visually distinct when filters are active. Filter option counts are displayed as text, not color-coded. Focus outlines are visible on all interactive filter elements (labels, checkboxes, chips, clear action).

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Filter controls appear above the user list alongside the search field, with separate dropdowns for Status, Role, and Group
- Status filter is always visible with options "Active" and "Deactivated"
- Role filter is visible when at least one role exists; lists all roles in the system
- Group filter is visible when at least one group exists; lists all groups in the system
- Location filter appears automatically when at least one user has a location assignment
- Department filter appears automatically when at least one user has a department assignment
- Each filter option displays the value name and a count of matching users in parentheses
- Filter option counts reflect the current result set (accounting for other active filters and search)
- Selecting a filter value applies immediately — no separate "Apply" action
- Multiple values within the same filter type combine via OR
- Different filter types combine via AND
- The Role filter matches on effective roles (direct + group-inherited)
- Active filter selections are displayed as removable chips showing "Type: Value"
- Removing a chip removes that single filter value and updates the result set
- "Clear all filters" removes all filter selections in one action
- The directory header updates to show contextual count: "N of M users (X active, Y deactivated)"
- Pagination resets to page 1 after each filter change; sort order is preserved
- Filters combine with search via AND — narrowing within the search results
- Clearing filters while search is active restores the search-only result set
- When no users match the selected filters, an empty state displays: "No users match the selected filters." with suggestion "Try removing a filter or broadening your criteria."
- Filter types with no data are hidden (not shown as disabled)
- Zero-count filter options are selectable

## Non-Functional Acceptance Criteria

- Filter results appear within 500 milliseconds of selection under normal conditions
- If filter application exceeds 3 seconds, a supplementary message appears: "Applying filter — this is taking longer than usual."
- Filter dropdowns open within 500 milliseconds, including loading option counts
- Focus remains on filter controls during result updates — results do not steal focus
- Screen reader users receive a result count announcement after each filter change
- All filter interactions (open, select, close, remove chip, clear all) are operable via keyboard only

---

## Test Scenarios

### TS-01: Filter by Status — Active Users (Happy Path)

**Precondition:** 47 users exist (42 active, 5 deactivated). Admin views the directory.

1. Admin clicks the "Status" filter dropdown
2. Admin checks "Active"

**Expected Result:** Directory shows 42 active users. Header: "42 of 47 users (42 active, 0 deactivated)". Chip "Status: Active" appears. Pagination updated. Deactivated users not shown.

### TS-02: Filter by Role — Effective Roles

**Precondition:** 15 users have the "Agent" role (10 direct, 5 group-inherited). Admin views the directory.

1. Admin clicks the "Role" filter dropdown
2. Dropdown shows "Agent (15)" among other roles
3. Admin checks "Agent"

**Expected Result:** Directory shows all 15 users with the Agent role (including group-inherited). Chip "Role: Agent" appears. Header: "15 of 47 users".

### TS-03: Multi-Select Within Same Filter (OR Logic)

**Precondition:** Admin views the directory.

1. Admin opens the "Role" filter
2. Admin checks "Agent" (15 users) and "End-User" (18 users), with 3 users having both

**Expected Result:** Directory shows users with Agent OR End-User role (30 unique users). Two chips: "Role: Agent" and "Role: End-User". Header: "30 of 47 users".

### TS-04: Cross-Filter Combination (AND Logic)

**Precondition:** Admin views the directory.

1. Admin selects Status "Active" (42 users)
2. Admin selects Role "Agent" (15 users total, 13 active)

**Expected Result:** Directory shows only active agents (13 users). Chips: "Status: Active" and "Role: Agent". Header: "13 of 47 users (13 active, 0 deactivated)".

### TS-05: Filter Combined with Search (AND)

**Precondition:** Admin has search term "Smith" active (showing 5 users).

1. Admin selects Status "Active"

**Expected Result:** Directory shows only active users matching "Smith" (e.g., 4 users). Search term and filter chip both visible. Header: "4 of 47 users". Clearing search shows all active users; clearing filter shows all "Smith" users.

### TS-06: No Matching Users — Empty State

**Precondition:** No deactivated users have the Admin role.

1. Admin selects Status "Deactivated"
2. Admin selects Role "Admin"

**Expected Result:** Empty state: "No users match the selected filters." with "Try removing a filter or broadening your criteria." Header: "0 of 47 users". Filter chips remain. No pagination.

### TS-07: Remove a Single Filter Chip

**Precondition:** Admin has Status "Active" and Role "Agent" active (showing 13 users).

1. Admin clicks the remove (X) on the "Role: Agent" chip

**Expected Result:** "Role: Agent" chip disappears. Directory shows all active users (42). "Status: Active" chip remains. Header: "42 of 47 users". Role filter dropdown shows "Agent" unchecked.

### TS-08: Clear All Filters

**Precondition:** Admin has multiple filters active (showing 8 users).

1. Admin clicks "Clear all filters"

**Expected Result:** All chips removed. Full user list restored (47 users). Header: "47 users (42 active, 5 deactivated)". All filter dropdowns in unselected state.

### TS-09: Clear All Filters with Search Active

**Precondition:** Admin has filters and search "Smith" active (showing 3 users).

1. Admin clicks "Clear all filters"

**Expected Result:** All filter chips removed. Directory shows search-only results (5 "Smith" users). Search field still shows "Smith". Header: "5 of 47 users".

### TS-10: Filter Option Counts Update Dynamically

**Precondition:** Admin views the directory.

1. Admin selects Status "Deactivated" (5 users)
2. Admin opens the "Role" filter dropdown

**Expected Result:** Role option counts reflect only deactivated users — e.g., "Agent (2)", "End-User (3)", "Admin (0)". Counts total to 5 or fewer (accounting for multi-role users).

### TS-11: Select a Zero-Count Filter Option

**Precondition:** Admin has Status "Deactivated" active. Role "Admin" shows count 0.

1. Admin checks "Admin" in the Role dropdown

**Expected Result:** Empty state shown (0 deactivated admins). Chips: "Status: Deactivated" and "Role: Admin". Header: "0 of 47 users".

### TS-12: Group Filter Hidden When No Groups Exist

**Precondition:** No groups have been created in the system.

1. Admin views the directory

**Expected Result:** Only Status and Role filter dropdowns are visible. No Group filter shown. When a group is created and the admin reloads the directory, the Group filter appears.

### TS-13: Location Filter Appears When Org Data Exists

**Precondition:** EP-FND-05.3 is complete. At least one user has a location assignment.

1. Admin navigates to the user directory

**Expected Result:** Location filter dropdown appears alongside Status, Role, and Group filters. Location options show assigned locations with user counts. Behavior identical to other filters.

### TS-14: Filter Chip Removed When Referenced Value Deleted

**Precondition:** Admin has "Role: Custom Role" filter active. Another admin deactivates "Custom Role".

1. Admin performs any action that triggers a filter recalculation (e.g., changes another filter, navigates a page)

**Expected Result:** "Role: Custom Role" chip is automatically removed. Inline message: "A filter was removed because the selected value is no longer available." Results recalculate without the stale filter.

### TS-15: Filter Preserves Sort Order

**Precondition:** Admin has sorted the directory by "Last Login" (most recent first).

1. Admin selects Status "Active"

**Expected Result:** Filtered results maintain the "Last Login" sort order. Pagination resets to page 1. Sort indicator still shows on "Last Login" column.

### TS-16: System Error Loading Filter Options

**Precondition:** System error occurs when loading role data.

1. Admin clicks the "Role" filter dropdown

**Expected Result:** Dropdown opens with message: "Unable to load filter options. Please try again." Retry action available. Status and Group filters remain functional. Directory list unaffected.

### TS-17: Slow Filter Application

**Precondition:** System is responding slowly.

1. Admin selects a filter value
2. Filter application exceeds 3 seconds

**Expected Result:** Loading indicator appears over list area. After 3 seconds: "Applying filter — this is taking longer than usual." Previous list remains visible. Once results arrive, list updates normally and chip appears.

### TS-18: Filter Dropdown with Many Options

**Precondition:** 50 custom roles exist in the system.

1. Admin opens the "Role" filter dropdown

**Expected Result:** All 50 roles listed alphabetically with user counts. Dropdown is scrollable. Admin can scroll to find and select desired roles.

### TS-19: Pagination Reset After Filter

**Precondition:** Admin is viewing page 3 of the unfiltered directory.

1. Admin selects Status "Active"

**Expected Result:** Filtered results display on page 1. Pagination recalculated for the filtered set. Previous page position is not preserved.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-02.3.01 (List all users with pagination) | The base paginated directory list, sort controls, pagination, and header count must be established | Yes — filters constrain the listing; listing must exist |
| FE-FND-02.1 (User CRUD & Profile) | User records with status, role assignments, and group memberships must exist for filters to operate on | Yes — no users to filter without creation |
| EP-FND-03 (Role & Permission Management) | Role data must exist for the Role filter to display options | No — Role filter is hidden when no roles exist; appears when roles are available |
| EP-FND-04 (Group Management) | Group data must exist for the Group filter to display options | No — Group filter is hidden when no groups exist; appears when groups are available |
| EP-FND-05.3 (User Org Assignment) | Location and department assignment data for Location and Department filters | No — these filters appear automatically when org data exists; directory ships without them |
| US-FND-02.3.02 (Search users by name or email) | Search state must be compatible with filters for AND combination. Either story can be built first; the AND combination logic must be coordinated. | No — filters work independently; AND combination applies when search is available |

**Constraints:**

- Only Platform Admins can access the user directory and its filters
- Filter types: Status, Role, Group (initially); Location, Department (when EP-FND-05.3 data exists)
- AND across filter types, OR within multi-value filters of the same type
- Role filter uses effective roles (direct + group-inherited)
- Filters combine with search via AND
- Filter selections are transient — not persisted across sessions
- Filter types are hidden when no data exists for them (not shown as disabled)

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

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. User-facing filter story: Platform Admin filters the user directory by status, role, group, location, or department with combinable, immediately-applied filters. Main flow: filter controls displayed as separate labeled dropdowns alongside the search field → each option shows value name and count of matching users reflecting current result set → immediate apply on checkbox selection → AND across filter types, OR within multi-value → active selections displayed as removable chips → contextual header count "N of M users (X active, Y deactivated)" → pagination resets to page 1 on each change → "Clear all filters" removes all. Role filter matches effective roles (direct + group-inherited). Filter types hidden when no data exists. Location and Department filters extend automatically when EP-FND-05.3 data exists. 6 alternate flows (zero results with empty state and guidance, remove single chip, clear all filters, filter + search AND combination, zero-count options selectable, location/department auto-appear). 3 failure flows (error loading options with per-dropdown retry, error applying filter with stale list preserved, slow filter with 3-second supplementary message). 7 filter controls defined (Status, Role, Group, Location, Department dropdowns + active chips + clear-all action). No validation rules. No state transitions. No notifications. No audit events (transient interaction). 5 analytics events (filter applied, removed, cleared, zero results, filter type explored). No PII created. 5 edge cases (stale options after role/group creation, deleted filter value auto-removal, all-match scenario, progressive narrowing to zero, many-option dropdown). 19 test scenarios. 16/16 quality checklist passed.
