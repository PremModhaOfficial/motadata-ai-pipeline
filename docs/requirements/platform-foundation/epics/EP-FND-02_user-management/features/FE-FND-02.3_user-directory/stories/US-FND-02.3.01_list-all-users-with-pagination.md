# Story Title & Metadata

**Story ID:** US-FND-02.3.01
**Epic:** User Management (EP-FND-02)
**Feature:** User Directory (FE-FND-02.3)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (retrieves user records, assembles summary data, calculates pagination)

---

# User Story

As a **Platform Admin**,
I want **to see a paginated, alphabetically sorted list of all users on the platform with key summary information per entry**,
So that **I can browse the user population, quickly identify users by name, email, status, or role, and navigate to any user's profile to manage their account**.

**Success Definition:**
The admin opens the directory and sees a well-organized list of all users — sorted alphabetically, paginated at 25 per page — with each entry showing the user's name, avatar, email, status, primary role, and last login. The admin can navigate pages, re-sort by column, and click any entry to reach the user's profile.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to view the user directory
- User records exist in the system (created via FE-FND-02.1)

---

# Out of Scope / Not Covered

- Searching users by name or email — handled by the search story within this feature; this story provides the base listing that search narrows
- Filtering users by status, role, group, location, or department — handled by the filter story within this feature; this story provides the base listing that filters constrain
- Creating users from the directory — creation is owned by FE-FND-02.1; the directory may include a navigation shortcut to the creation form, but the creation flow is outside this story
- User profile display — the profile page is owned by FE-FND-02.1; this story navigates to it

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin navigates to the user directory
2. System retrieves all user records and displays a paginated list sorted alphabetically by last name, then first name (ascending, A–Z)
3. The directory header displays the total user count with status breakdown: "N users (X active, Y deactivated)"
4. Each user entry displays the following summary information:
   - **Avatar:** User's avatar image or a default placeholder (initials-based) if no avatar is uploaded
   - **Name:** Full name (first name + last name), displayed as the primary identifier
   - **Email:** Email address
   - **Status:** "Active" or "Deactivated" — visually distinguished with a status indicator
   - **Role:** Primary role badge showing the first role alphabetically among the user's effective roles. If the user has multiple effective roles, the badge includes "+N more" (e.g., "Agent +2 more")
   - **Last Login:** Timestamp of the user's most recent sign-in, formatted per the account's date format and timezone settings. If the user has never signed in: "Never"
5. The list displays 25 users per page
6. Pagination controls appear at the bottom of the list: page numbers, previous page and next page navigation, and a current page indicator (e.g., "Page 2 of 4")
7. Column headers are clickable to re-sort the list:
   - **Name:** Alphabetical ascending (default) / descending
   - **Email:** Alphabetical ascending / descending
   - **Status:** Active first / Deactivated first
   - **Last Login:** Most recent first / oldest first
   - The currently active sort column and direction are visually indicated
   - Changing the sort resets pagination to page 1
8. Admin clicks a user entry → system navigates to the selected user's profile page

**End State:**
- The admin sees a complete, organized view of all users on the platform with key summary information
- The admin can browse pages, re-sort by any column, and navigate to any user's profile
- The total user count and status breakdown provide immediate population insight

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Empty Directory (No Users Created)

**Trigger Condition:**
- No user records exist in the system (first-use scenario — though at minimum the admin's own account should exist)

**Flow:**
1. Admin navigates to the user directory
2. System displays an empty state: "No users have been created yet."
3. A navigation shortcut to the user creation form is displayed: "Create your first user"
4. No pagination controls are shown

**End State:**
- Admin sees the empty state and can navigate to create the first user.

### Alternate Flow B — Single Page (Fewer Than 26 Users)

**Trigger Condition:**
- Fewer than 26 users exist in the system

**Flow:**
1. System displays all users on a single page
2. Pagination controls are not shown (or shown but disabled — single page indicator: "Page 1 of 1")
3. All other behavior (summary fields, column sorting, navigation) is identical to the main flow

**End State:**
- Admin sees all users in a single view without pagination. Sorting and navigation to profiles work normally.

### Alternate Flow C — Sort by a Different Column

**Trigger Condition:**
- Admin clicks a column header other than the default (Name ascending)

**Flow:**
1. Admin clicks a column header (e.g., "Last Login")
2. System re-sorts the list by the selected column in its default direction (Last Login: most recent first)
3. Pagination resets to page 1
4. The sort indicator moves to the selected column with the appropriate direction
5. Admin clicks the same column header again → sort direction toggles (e.g., Last Login: oldest first)

**End State:**
- The list is sorted by the selected column and direction. The admin can toggle direction or select a different column. Clicking "Name" returns to the default sort.

### Alternate Flow D — Navigate Between Pages

**Trigger Condition:**
- More than 25 users exist, admin is viewing any page

**Flow:**
1. Admin clicks "Next" → system displays the next page of 25 users (or fewer on the last page)
2. Admin clicks "Previous" → system displays the previous page
3. Admin clicks a specific page number → system displays that page
4. The current page indicator updates to reflect the active page
5. The current sort and any active search/filters are preserved across page navigation

**End State:**
- The admin sees the requested page with the same sort order and any active search/filters applied.

---

## Failure & Recovery Flows

### Failure Scenario — System Error Loading Directory

**Trigger Condition:**
- System encounters an unexpected error while retrieving user records

**System Behavior (Functional):**
- The directory list cannot be displayed

**User Experience (User-Facing):**
- Message: "Unable to load the user directory. Please try again."
- Displayed in place of the directory content
- A retry action is available

**Recovery / Retry Behavior:**
- Admin clicks retry to reload the directory
- If the problem persists, admin contacts system support

### Failure Scenario — Slow Load (Degraded Mode)

**Trigger Condition:**
- System is responding slowly when loading user records

**System Behavior (Functional):**
- System begins loading user data

**User Experience (User-Facing):**
- A loading indicator is displayed in place of the list content
- If loading exceeds 5 seconds, a supplementary message appears: "Loading users — this is taking longer than usual."
- Once data loads, the full directory is displayed normally

**Recovery / Retry Behavior:**
- Admin waits for the load to complete, or refreshes the page to retry

---

## Field Definitions

This story is primarily a read-only display. No user input fields are defined — the directory presents data from user records. The following defines the display elements per user entry:

| Display Element | Source | Content |
|---|---|---|
| Avatar | User's avatar (from profile, FE-FND-02.1) | User's uploaded avatar image scaled to a small thumbnail. If no avatar: default placeholder using the user's initials (first initial + last initial) on a colored background. |
| Name | User's first name + last name | Full name displayed as "{First Name} {Last Name}". Primary identifier in the entry. |
| Email | User's email (from profile) | Full email address. |
| Status | User's status (Active or Deactivated) | Status label with visual indicator. "Active" and "Deactivated" are visually distinct. |
| Role Badge | Calculated from user's effective roles (direct + group-inherited) | First effective role alphabetically displayed as a badge. If the user has more than one effective role: badge shows "+N more" (e.g., "Agent +2 more"). If the user has exactly one role: badge shows the role name only. |
| Last Login | Last login timestamp (from authentication data, EP-FND-01) | Formatted per account date format and timezone (EP-FND-07). If user has never signed in: "Never". |

---

## Validation Rules

No validation rules — this is a read-only display story. The column sort interaction does not involve user input validation.

---

## Limits & Thresholds

| Item | Limit | Scope | System Behavior When Exceeded |
|---|---|---|---|
| Page size | 25 users per page | Per page load | Users beyond 25 appear on subsequent pages. Pagination controls reflect total page count. |

---

### State Transitions (If Applicable)

No state transitions — this story is a read-only display. User records are not created, modified, or deleted by this story.

---

## Notifications

No notifications in this story. Viewing the directory does not trigger any notifications.

---

## Audit Events

No audit events for this story. Viewing the directory is a routine navigation action for Platform Admins. Individual user profile views are audited by the profile story (FE-FND-02.1). Browsing a paginated list does not warrant per-page audit records.

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Directory viewed | Admin navigates to the user directory (Main Flow step 1) | Admin engagement with user management — how often admins access the directory | Directory adoption, frequency of use, active admin count |
| Directory page navigated | Admin navigates to a different page (next, previous, or specific page) | Browsing depth — how much of the user list admins explore | Average pages viewed per session, browsing patterns |
| Directory sorted | Admin clicks a column header to re-sort (Alternate Flow C) | Sort preference signal — which columns admins find most useful for locating users | Sort column distribution, most-used sort orders |
| User selected from directory | Admin clicks a user entry to navigate to their profile (Main Flow step 8) | Directory-to-profile conversion — how effectively the directory serves as a navigation hub | Click-through rate, time-to-selection, entries viewed before selection |

---

## Data Lifecycle

No PII or sensitive data created by this story. The directory displays existing PII (name, email) from user records but does not create, modify, or store any data.

---

## Edge Cases & Handling

### Edge Case 1 — User Created or Deactivated While Admin Is Viewing

**Scenario:** While the admin is viewing the directory, another admin creates a new user or deactivates an existing user. The displayed list is now stale.

**System Behavior:** The directory displays a point-in-time snapshot loaded when the page was loaded or last navigated. It does not auto-refresh. The next page navigation or sort action fetches fresh data.

**User Experience:** The admin sees the list as of the last data fetch. If the admin navigates to a different page or re-sorts, the updated user data appears. No automatic interruption of the admin's browsing.

### Edge Case 2 — Last Page Has Fewer Than 25 Users

**Scenario:** The total user count is not evenly divisible by 25 (e.g., 47 users). The last page has fewer entries.

**System Behavior:** The last page displays the remaining users (e.g., page 2 of 2 shows 22 users). Pagination indicates the correct total page count.

**User Experience:** The admin sees a shorter list on the last page. No empty rows or padding. The pagination indicator correctly shows the page and total (e.g., "Page 2 of 2").

### Edge Case 3 — User Has Zero Effective Roles

**Scenario:** Due to a cross-feature edge case (e.g., all group roles removed by another admin), a user temporarily has zero effective roles. (This should not normally occur due to the minimum effective role invariant, but could occur if roles are removed from a group.)

**System Behavior:** The directory entry displays the user with no role badge — the role column shows "No roles" or remains empty.

**User Experience:** The admin sees the user without a role badge. This signals an anomaly that the admin may want to investigate by navigating to the user's profile.

### Edge Case 4 — Very Long User Name or Email

**Scenario:** A user has a very long first name, last name, or email address that exceeds the typical display width of the directory entry.

**System Behavior:** Long text is truncated with an ellipsis to fit the directory entry layout. The full name and email are visible on the user's profile page.

**User Experience:** The admin sees the truncated text with an ellipsis. Hovering or focusing on the entry reveals the full text via a tooltip.

---

## Accessibility Notes

- **Focus management:** When the directory loads, focus is placed on the directory content area (first user entry or the empty state message). After page navigation, focus moves to the first user entry on the new page. After re-sorting, focus moves to the first user entry in the new sort order. After an error, focus moves to the error message.
- **Screen reader announcements:** The total user count and status breakdown are announced on directory load ("47 users, 42 active, 5 deactivated"). Page navigation is announced ("Page 2 of 4, showing users 26 to 50"). Sort changes are announced ("Sorted by last login, most recent first"). The empty state message is announced. Each user entry is announced with its full summary (name, email, status, role, last login). The loading indicator and slow-load message are announced.
- **Keyboard interaction:** Tab moves through the directory: header count, column headers (sortable), user entries, pagination controls. Each user entry is focusable and activatable via Enter (navigates to profile). Column headers are activatable via Enter or Space (toggles sort). Pagination controls (page numbers, previous, next) are keyboard-accessible. Arrow keys navigate between user entries within the list. Standard table/list keyboard patterns.
- **Visual indicators:** Active and deactivated status are distinguished by text label and a non-color-dependent indicator (icon or badge shape). The current sort column and direction use an arrow icon alongside the column header text, not color alone. The current page in pagination is indicated by styling beyond color alone (bold, underline, or outlined). Truncated text entries have a visible ellipsis. Focus outlines are visible on all interactive elements.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can navigate to the user directory and see a list of all users
- Users are sorted alphabetically by last name, then first name (ascending) by default
- The directory header shows total user count with status breakdown: "N users (X active, Y deactivated)"
- Each user entry displays avatar (or initials placeholder), full name, email, status, primary role badge (with "+N more" for multiple roles), and last login timestamp
- Last login timestamp is formatted per account date format and timezone; "Never" displayed for users who have not signed in
- The primary role badge shows the first effective role alphabetically; "+N more" indicates additional roles
- The list displays 25 users per page with pagination controls (page numbers, previous, next, current page indicator)
- Clicking a column header re-sorts the list by that column; clicking again toggles sort direction
- Changing the sort resets pagination to page 1
- The current sort column and direction are visually indicated
- Clicking a user entry navigates to the user's profile page
- If no users exist, an empty state displays: "No users have been created yet." with a shortcut to the creation form
- If fewer than 26 users exist, pagination controls are minimal (single page)
- Deactivated users appear in the directory with a visually distinct status indicator
- Long names and emails are truncated with an ellipsis; full text available via tooltip
- System error displays "Unable to load the user directory. Please try again." with a retry action
- A loading indicator appears while the directory data is being retrieved

## Non-Functional Acceptance Criteria

- Directory loads and displays the first page within 1 second under normal conditions
- Page navigation (next, previous, specific page) completes within 1 second
- Re-sorting the list completes within 1 second
- If loading exceeds 5 seconds, a supplementary message appears: "Loading users — this is taking longer than usual."
- Focus management follows accessibility notes — first entry on load, first entry after page change or sort
- Screen reader users can navigate the directory, sort columns, browse pages, and select users using keyboard only

---

## Test Scenarios

### TS-01: Directory Load with Multiple Pages (Happy Path)

**Precondition:** 47 users exist in the system (42 active, 5 deactivated). Platform Admin is signed in.

1. Admin navigates to the user directory

**Expected Result:** Header shows "47 users (42 active, 5 deactivated)". First 25 users displayed, sorted alphabetically by last name then first name (A–Z). Each entry shows avatar/placeholder, name, email, status, role badge, last login. Pagination shows "Page 1 of 2" with next page and page 2 controls.

### TS-02: Single Page Directory

**Precondition:** 12 users exist in the system.

1. Admin navigates to the user directory

**Expected Result:** All 12 users displayed on one page. Header shows "12 users (X active, Y deactivated)". Pagination controls are minimal or hidden (single page). All entries sorted alphabetically.

### TS-03: Empty Directory

**Precondition:** No user records exist (edge case — typically at least the admin exists).

1. Admin navigates to the user directory

**Expected Result:** Empty state: "No users have been created yet." with navigation shortcut "Create your first user". No pagination controls.

### TS-04: Navigate to Page 2

**Precondition:** 47 users exist. Admin is viewing page 1.

1. Admin clicks "Next" or page number "2"

**Expected Result:** Page 2 displays users 26–47 (22 users). Pagination shows "Page 2 of 2". Previous page control is available. Sort order preserved from page 1.

### TS-05: Sort by Last Login

**Precondition:** Admin is viewing the directory sorted by name (default).

1. Admin clicks the "Last Login" column header

**Expected Result:** List re-sorts by last login (most recent first). Pagination resets to page 1. Sort indicator shows on "Last Login" column with descending direction. Users who have never signed in appear at the end (or beginning, depending on direction).

### TS-06: Toggle Sort Direction

**Precondition:** Admin has sorted by name ascending (default).

1. Admin clicks the "Name" column header

**Expected Result:** Sort direction toggles to descending (Z–A). Pagination resets to page 1. Sort indicator shows descending direction.

### TS-07: Click User Entry — Navigate to Profile

**Precondition:** User "Jane Smith" appears in the directory.

1. Admin clicks Jane Smith's entry

**Expected Result:** Admin navigates to Jane Smith's profile page. The profile page displays Jane's full details (owned by FE-FND-02.1).

### TS-08: User with Multiple Roles — Role Badge Display

**Precondition:** User "John Doe" has three effective roles: "Admin", "Agent", "End-User".

1. Admin views the directory

**Expected Result:** John Doe's entry shows role badge "Admin +2 more" (Admin is first alphabetically). Clicking the entry navigates to the profile where all roles are visible.

### TS-09: User with Single Role

**Precondition:** User "Jane Smith" has one effective role: "Agent".

1. Admin views the directory

**Expected Result:** Jane Smith's entry shows role badge "Agent" with no "+N more" indicator.

### TS-10: Deactivated User in Directory

**Precondition:** User "Former Employee" exists with Deactivated status.

1. Admin views the directory

**Expected Result:** "Former Employee" appears in the list with "Deactivated" status and a visually distinct indicator. Entry is clickable, navigates to the read-only profile.

### TS-11: User with No Avatar — Initials Placeholder

**Precondition:** User "Jane Smith" has no uploaded avatar.

1. Admin views the directory

**Expected Result:** Jane Smith's entry shows an initials-based placeholder ("JS") in place of an avatar image.

### TS-12: User Never Signed In — Last Login Display

**Precondition:** User "New User" was recently created but has never signed in.

1. Admin views the directory

**Expected Result:** "New User" entry shows "Never" in the last login column.

### TS-13: Long Name Truncation

**Precondition:** A user has a very long name (e.g., "Bartholomew Alexander Montgomery-Richardson III").

1. Admin views the directory

**Expected Result:** The name is truncated with an ellipsis to fit the entry layout. Hovering or focusing reveals the full name via tooltip.

### TS-14: System Error Loading Directory

**Precondition:** System encounters an error retrieving user records.

1. Admin navigates to the user directory

**Expected Result:** Message: "Unable to load the user directory. Please try again." displayed in place of content. Retry action available. No partial data displayed.

### TS-15: Slow Load — Loading Indicator

**Precondition:** System is responding slowly.

1. Admin navigates to the user directory

**Expected Result:** Loading indicator displayed immediately. If load exceeds 5 seconds: "Loading users — this is taking longer than usual." appears. Once data loads, full directory displayed normally.

### TS-16: Data Freshness After Page Navigation

**Precondition:** Admin is viewing page 1. Another admin creates a new user while the first admin is browsing.

1. Admin clicks "Next" to navigate to page 2

**Expected Result:** Page 2 is loaded with fresh data. The new user appears in the correct alphabetical position (may be on page 1 or 2 depending on name). Page count and total user count reflect the current state.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| FE-FND-02.1 (User CRUD & Profile) | User records with name, email, status, avatar, and role assignments must exist for display | Yes — no users to list without creation |
| EP-FND-03 (Role & Permission Management) | Role data for role badge display per user entry | No — directory functions without role data; role badge shows "No roles" if unavailable |
| EP-FND-01 (Authentication) | Last login timestamp data per user | No — directory shows "Never" if last login data is unavailable |
| EP-FND-07 (Account & Branding) | Account date format and timezone for last login formatting | No — directory uses a default format if account settings are not configured |
| FE-FND-02.1 (User Profile) | Profile page exists as the navigation target when admin clicks a user entry | No — this story defines the directory; the profile target can be built in parallel |

**Constraints:**

- Only Platform Admins can access the user directory
- Fixed page size of 25 users per page — not user-configurable in prototype scope
- Default sort: alphabetical by last name, then first name (ascending)
- All users displayed regardless of status — deactivated users are visible
- The directory is a read-only list — no inline editing or bulk actions
- Search and filter capabilities are defined in sibling stories, not this story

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

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. User-facing read-only display story: Platform Admin views a paginated, alphabetically sorted directory of all users with summary information per entry. Main flow: admin navigates to directory → sees total count with status breakdown → browses paginated list (25/page) sorted by last name then first name → each entry shows avatar (or initials placeholder), name, email, status (Active/Deactivated), primary role badge with "+N more" for multiple effective roles, and last login timestamp (or "Never") → clickable column headers re-sort by name, email, status, or last login with toggleable direction → clicking a user entry navigates to their profile. 4 alternate flows (empty directory with first-use guidance, single page without pagination, sort by different column with direction toggle, page navigation). 2 failure flows (system error with retry, slow load with progressive indicator). 6 display elements defined (avatar, name, email, status, role badge, last login). No validation rules. 1 limit (25 users/page). No state transitions. No notifications. No audit events (routine navigation). 4 analytics events (directory viewed, page navigated, sorted, user selected). No PII created. 4 edge cases (concurrent data changes, last page with fewer entries, zero effective roles, long name/email truncation). 16 test scenarios. 16/16 quality checklist passed.
