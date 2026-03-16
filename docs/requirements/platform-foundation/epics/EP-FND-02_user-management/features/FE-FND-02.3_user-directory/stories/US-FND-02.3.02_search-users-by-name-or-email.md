# Story Title & Metadata

**Story ID:** US-FND-02.3.02
**Epic:** User Management (EP-FND-02)
**Feature:** User Directory (FE-FND-02.3)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (executes search against user records, assembles matching results, updates pagination)

---

# User Story

As a **Platform Admin**,
I want **to search the user directory by name or email and see results narrow as I type**,
So that **I can quickly locate a specific user without browsing through pages, even when the directory contains many users**.

**Success Definition:**
The admin types part of a user's name or email into the search field, and the directory immediately narrows to show only matching users — with the matching text highlighted, a contextual result count, and the ability to navigate directly to the desired user's profile.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to view the user directory
- The user directory listing is available (established by the paginated list story)
- User records exist in the system (created via FE-FND-02.1)

---

# Out of Scope / Not Covered

- Filtering users by status, role, group, location, or department — handled by the filter story within this feature; this story defines the search interaction, which combines with filters via AND when both are active
- Advanced search operators (quoted phrases, field-specific search like "role:Agent", Boolean operators) — simple partial-match search only in prototype scope
- Search history or saved searches — not in prototype scope

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin views the user directory with the paginated list visible
2. The search field is positioned above the user list, always visible, with placeholder text: "Search by name or email"
3. Admin begins typing a search term in the search field
4. After 300 milliseconds of inactivity (debounce), the system performs a case-insensitive partial match of the search term against each user's first name, last name, and email address
5. A user matches if the search term appears as a substring anywhere in their first name, last name, or email — any single field matching is sufficient
6. The directory list updates to show only matching users, maintaining the current sort order
7. Matching text within each result entry is subtly highlighted (bold or underline on the matching substring) in the name and email fields so the admin can see why each entry matched
8. The directory header updates to show the filtered count in context: "12 of 47 users (10 active, 2 deactivated)" — where 12 is the number of matching users, 47 is the total, and the status breakdown reflects only the matching set
9. If the matching results exceed 25, pagination applies normally (25 per page, pagination controls updated). If 25 or fewer results, a single page is displayed with pagination controls hidden or minimal
10. Pagination resets to page 1 after each search update
11. Admin can continue typing to further narrow results — each debounce cycle triggers a new search with the updated term
12. Admin clicks a matching user entry to navigate to that user's profile
13. A clear button (X icon) appears in the search field once any text is entered, allowing the admin to clear the search with a single action

**End State:**
- The directory shows only users matching the search term, with matching text highlighted
- The header displays the contextual count (matching of total) with status breakdown of the matching set
- The admin can select any matching user to navigate to their profile, or continue refining the search

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — No Matching Users

**Trigger Condition:**
- The search term does not match any user's first name, last name, or email

**Flow:**
1. Admin types a search term that produces zero matches
2. After the debounce, the system finds no matching users
3. The list area displays an empty state message: "No users match '[search term]'." (where [search term] is the actual text entered)
4. Below the message, a suggestion is displayed: "Try a different spelling or search by email address."
5. The header updates to: "0 of 47 users"
6. Pagination controls are hidden
7. The search field remains active with the entered term — admin can modify the term or clear it

**End State:**
- Admin sees the empty state with guidance. The search field is active for modification or clearing.

### Alternate Flow B — Clear Search

**Trigger Condition:**
- Admin clears the search field (via the clear button, selecting all text and deleting, or backspacing to empty)

**Flow:**
1. Admin clears the search field by any method
2. The system immediately restores the full, unfiltered user list
3. The header reverts to the full count: "47 users (42 active, 5 deactivated)"
4. Pagination is recalculated for the full list
5. The current sort order is preserved
6. If filters are active (per the filter story), clearing the search restores the filter-only result set — not the completely unfiltered list
7. The clear button disappears from the search field; placeholder text reappears

**End State:**
- The directory displays the full list (or the filter-only result set if filters are active). Search field is empty and ready for a new search.

### Alternate Flow C — Search with Active Filters

**Trigger Condition:**
- Admin has one or more filters active (status, role, group, location, or department — per the filter story) and enters a search term

**Flow:**
1. Admin has filters active — the directory already shows a constrained set (e.g., 30 of 47 users matching filter criteria)
2. Admin types a search term
3. After the debounce, the system applies the search within the already-filtered set (AND logic — the search narrows the filtered results, not the full list)
4. The header reflects the combined narrowing: "8 of 47 users (7 active, 1 deactivated)" — showing the intersection count
5. Results display only users matching both the active filters and the search term
6. Clearing the search restores the filter-only result set; clearing filters restores the search-only result set; clearing both restores the full list

**End State:**
- The directory shows the intersection of search and filter results. Both can be independently cleared to progressively broaden the result set.

### Alternate Flow D — Search Matches on Email Only

**Trigger Condition:**
- The search term matches a user's email but not their name

**Flow:**
1. Admin types a search term (e.g., "support@")
2. System matches users whose email address contains the term, even though their names do not
3. The matching substring in the email field is highlighted
4. No highlighting appears in the name field (no match there)

**End State:**
- Admin sees the matching users with the email match highlighted, making it clear why the user appeared in results.

---

## Failure & Recovery Flows

### Failure Scenario — System Error During Search

**Trigger Condition:**
- System encounters an unexpected error while executing the search query

**System Behavior (Functional):**
- The search cannot be completed. The previously displayed list remains visible (stale but available).

**User Experience (User-Facing):**
- A non-blocking inline message appears near the search field: "Search could not be completed. Please try again."
- The previously displayed list (before the search attempt) remains visible so the admin is not left with a blank screen
- The search field remains active with the entered term

**Recovery / Retry Behavior:**
- Admin can modify the search term (triggers a new search attempt on debounce) or clear and re-enter the term
- If the problem persists, admin can continue browsing the directory without search by clearing the field

### Failure Scenario — Slow Search Response (Degraded Mode)

**Trigger Condition:**
- The search takes longer than expected to return results

**System Behavior (Functional):**
- System is processing the search but response is delayed

**User Experience (User-Facing):**
- A subtle loading indicator appears within or adjacent to the search field (e.g., spinner replacing the clear button) immediately when the debounced search fires
- The previous list remains visible during loading — no blank screen
- If the search exceeds 3 seconds, a supplementary message appears: "Searching — this is taking longer than usual."
- Once results arrive, they replace the previous list normally

**Recovery / Retry Behavior:**
- Admin waits for results to load, or modifies the search term (cancels the pending search and triggers a new one on debounce)

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Search | Text | No | Max 100 characters | Empty (placeholder: "Search by name or email") | Any printable characters | Auto-trimmed (leading/trailing whitespace removed before matching). Clear button (X) appears when field contains text. Debounce: 300ms after last keystroke before search executes. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Search | Search term exceeds 100 characters | "Search term is too long. Please use fewer characters." | Inline below search field |

### Validation Timing

- **On input (client-side):** V-01 — enforced by maximum field length; characters beyond 100 are not accepted
- **On submit:** Not applicable — no explicit submit action; search is triggered by debounce

---

## Limits & Thresholds

| Item | Limit | Scope | System Behavior When Exceeded |
|---|---|---|---|
| Search debounce interval | 300 milliseconds | Per keystroke cycle | Search does not execute until 300ms of typing inactivity. Rapid typing defers the search to the final debounce. |
| Search field maximum length | 100 characters | Per search input | Characters beyond 100 are not accepted. |

---

### State Transitions (If Applicable)

No entity state transitions — search is a transient interaction that filters the display without modifying any user records.

---

## Notifications

No notifications in this story. Searching the directory does not trigger any notifications.

---

## Audit Events

No audit events for this story. Searching the user directory is a routine navigation aid for Platform Admins. Search queries are transient interactions, not state-changing actions. Individual user profile views are audited by the profile story. Directory search does not warrant per-query audit records.

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Directory search performed | Debounced search executes with a non-empty term (Main Flow step 4) | Admin is searching for a specific user — signals targeted lookup vs. casual browsing | Search frequency, search vs. browse ratio, active admin engagement |
| Directory search yielded no results | Search completes with zero matching users (Alternate Flow A) | Admin is looking for someone not easily found — may indicate data quality issues or admin confusion | Zero-result rate, common no-result search terms (aggregated), search effectiveness |
| Directory search cleared | Admin clears the search field (Alternate Flow B) | Search session ended — admin either found the user or gave up | Search abandonment rate, search-to-selection funnel |
| User selected from search results | Admin clicks a user entry while a search term is active (Main Flow step 12) | Successful search-to-profile navigation — search helped the admin find and access the right user | Search-to-selection conversion rate, time from first keystroke to selection, average results at selection |

---

## Data Lifecycle

No PII or sensitive data created by this story. The search term is a transient input that is not persisted — it exists only in the active browser session and is discarded when the admin navigates away or clears the search. The story displays existing PII (name, email) from user records but does not create or modify any data.

---

## Edge Cases & Handling

### Edge Case 1 — Rapid Typing Followed by Immediate Clear

**Scenario:** Admin types several characters rapidly and then immediately clears the search field before the debounce triggers. The pending search should not execute.

**System Behavior:** Clearing the search field cancels any pending debounced search. The full list is restored immediately without an intermediate search flash.

**User Experience:** The admin sees the full list restored cleanly without a momentary flash of search results that would have been immediately discarded.

### Edge Case 2 — User Created or Deactivated While Search Is Active

**Scenario:** While the admin is viewing search results, another admin creates a new user or deactivates an existing user that matches the search term. The displayed search results are now stale.

**System Behavior:** Search results are a point-in-time snapshot from the last debounce execution. The new or changed user will appear in results the next time the search re-executes (admin modifies the term, clears and re-searches, or navigates pages).

**User Experience:** The admin sees the results as of the last search execution. No automatic refresh interrupts the admin's workflow. Modifying the search term triggers a fresh search with current data.

### Edge Case 3 — Search Term Matches Every User

**Scenario:** Admin enters a very common substring (e.g., a single letter "a") that matches nearly all or all users.

**System Behavior:** The system returns all matching users, paginated normally. The header shows the match count in context (e.g., "45 of 47 users").

**User Experience:** The admin sees a large result set that is still paginated and sorted. The contextual count makes it clear that the search is not very selective. The admin can refine the search by typing more characters.

### Edge Case 4 — Search Term Contains Only Whitespace

**Scenario:** Admin enters spaces or tabs in the search field without any visible characters.

**System Behavior:** After trimming, the search term is empty. The system treats this as no search — the full list is displayed.

**User Experience:** The admin sees the full directory list. The clear button may appear (if untrimmed text exists in the field), but the results reflect no active search.

---

## Accessibility Notes

- **Focus management:** When the admin focuses the search field, focus remains in the field during typing and debounce. After search results update, focus stays in the search field — the results update below without stealing focus. If the admin clears the search, focus remains in the search field. After a search error message appears, the error is announced but focus stays in the search field so the admin can adjust the term.
- **Screen reader announcements:** After each debounced search completes, the result count is announced: "12 of 47 users" (or "No users match [search term]" for zero results). The announcement occurs after the list updates, not during typing. The loading indicator during slow search is announced: "Searching." The slow-search supplementary message is announced when it appears. The search error message is announced when it appears.
- **Keyboard interaction:** The search field is reachable via Tab from the directory controls. Typing in the search field triggers the debounced search. Escape while in the search field clears the current search term and restores the full list (same as clicking the clear button). The clear button (X) is keyboard-accessible via Tab and activatable via Enter or Space. After results update, the admin can Tab from the search field into the result list to navigate entries.
- **Visual indicators:** The search field has a visible focus outline when active. The loading indicator (spinner) is not color-dependent — it is an animated icon. Highlighted matching text uses bold or underline — not color alone — to distinguish the matching substring within results. The empty state message and error message are visually distinct from the list content.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- A search field is visible above the user directory list with placeholder text "Search by name or email"
- Typing in the search field triggers a debounced search after 300 milliseconds of inactivity
- Search performs a case-insensitive partial match against first name, last name, and email
- A user matches if the search term appears as a substring in any one of the three fields
- The directory list updates to show only matching users, maintaining the current sort order
- Matching text in name and email fields is highlighted (bold or underline) in the results
- The header updates to show contextual count: "N of M users (X active, Y deactivated)" where N is matches, M is total, and the status breakdown reflects only matching users
- Pagination resets to page 1 after each search update; results exceeding 25 are paginated normally
- A clear button (X) appears in the search field when text is entered; clicking it clears the search and restores the full list
- Pressing Escape while in the search field clears the search term and restores the full list
- When no users match, an empty state displays: "No users match '[search term]'." with suggestion "Try a different spelling or search by email address."
- Search combines with active filters via AND logic — search narrows within the filtered set
- Clearing the search while filters are active restores the filter-only result set
- Search field accepts a maximum of 100 characters
- A loading indicator appears in the search field area when the search is in progress

## Non-Functional Acceptance Criteria

- Search results appear within 500 milliseconds of the debounce trigger under normal conditions (user-perceived time from typing pause to list update)
- If search exceeds 3 seconds, a supplementary message appears: "Searching — this is taking longer than usual."
- Focus remains in the search field during typing and after results update — results do not steal focus
- Screen reader users receive a result count announcement after each search completes
- Search highlighting does not depend on color alone — uses bold or underline

---

## Test Scenarios

### TS-01: Basic Search by Name (Happy Path)

**Precondition:** 47 users exist. User "Jane Smith" exists. Admin views the directory.

1. Admin clicks the search field
2. Admin types "Smith"
3. After 300ms debounce, results update

**Expected Result:** Directory shows users whose first name, last name, or email contains "Smith". "Smith" is highlighted in matching fields. Header shows "N of 47 users" with status breakdown. Jane Smith appears in results.

### TS-02: Search by Email

**Precondition:** User with email "jane.smith@example.com" exists.

1. Admin types "example.com" in the search field
2. After debounce, results update

**Expected Result:** All users with "example.com" in their email appear. The matching substring is highlighted in the email column. Name field has no highlighting (unless name also matches).

### TS-03: Search by Partial First Name

**Precondition:** Users "John Doe" and "Jonathan Adams" exist.

1. Admin types "Jon"

**Expected Result:** Both "John Doe" and "Jonathan Adams" appear (partial match on first name). "Jon" is highlighted within "John" and "Jonathan".

### TS-04: Case-Insensitive Search

**Precondition:** User "Jane Smith" exists.

1. Admin types "SMITH"

**Expected Result:** Jane Smith appears in results. "Smith" is highlighted in her name despite the search term being uppercase.

### TS-05: No Matching Users

**Precondition:** No user has "zzzzz" in their name or email.

1. Admin types "zzzzz"

**Expected Result:** Empty state: "No users match 'zzzzz'." with suggestion "Try a different spelling or search by email address." Header shows "0 of 47 users". No pagination controls.

### TS-06: Clear Search via Clear Button

**Precondition:** Admin has an active search showing 5 results.

1. Admin clicks the clear button (X) in the search field

**Expected Result:** Search field clears. Full list restores with original count ("47 users (42 active, 5 deactivated)"). Pagination recalculated. Clear button disappears. Placeholder text reappears.

### TS-07: Clear Search via Escape Key

**Precondition:** Admin has an active search with cursor in the search field.

1. Admin presses Escape

**Expected Result:** Search term clears. Full list restores. Identical to clearing via the clear button.

### TS-08: Progressive Narrowing

**Precondition:** Admin views full directory.

1. Admin types "S" → debounce → results narrow to users matching "S"
2. Admin types "m" (field now "Sm") → debounce → results narrow further
3. Admin types "ith" (field now "Smith") → debounce → results narrow to "Smith" matches

**Expected Result:** Each debounce cycle progressively narrows the results. Header count decreases with each narrowing. Only the final match set ("Smith") is displayed after the last debounce.

### TS-09: Search with Active Filters (AND Logic)

**Precondition:** Admin has filter set to status "Active" (showing 42 of 47 users).

1. Admin types "Smith" in the search field

**Expected Result:** Results show only active users whose name or email contains "Smith". Header shows the intersection count (e.g., "3 of 47 users (3 active, 0 deactivated)"). Deactivated users named Smith are excluded by the filter.

### TS-10: Clear Search with Active Filters

**Precondition:** Admin has status filter "Active" and search term "Smith" active.

1. Admin clears the search field

**Expected Result:** Search clears. Directory shows the filter-only result set (all 42 active users). The filter remains active. Header shows "42 of 47 users (42 active, 0 deactivated)".

### TS-11: Search Results Paginated

**Precondition:** 100 users exist. 30 users have "a" in their name or email.

1. Admin types "a"

**Expected Result:** First 25 matching users displayed on page 1. Pagination shows "Page 1 of 2". Header shows "30 of 100 users". Admin can navigate to page 2 to see remaining 5.

### TS-12: Search Resets Pagination to Page 1

**Precondition:** Admin is viewing page 3 of the unfiltered directory.

1. Admin types a search term

**Expected Result:** After debounce, results display on page 1 regardless of the admin's previous page position. Pagination reflects the new result count.

### TS-13: System Error During Search

**Precondition:** System encounters an error while executing the search.

1. Admin types a search term
2. Debounce triggers search
3. System error occurs

**Expected Result:** Inline message near search field: "Search could not be completed. Please try again." Previous list remains visible. Search field stays active for modification.

### TS-14: Slow Search — Loading Indicator

**Precondition:** System is responding slowly.

1. Admin types a search term
2. Debounce triggers search
3. Search takes longer than 3 seconds

**Expected Result:** Loading indicator appears in the search field area immediately. After 3 seconds: "Searching — this is taking longer than usual." Previous list remains visible during loading. Once results arrive, list updates normally.

### TS-15: Whitespace-Only Search Term

**Precondition:** Admin views the directory.

1. Admin types several spaces in the search field

**Expected Result:** After trimming, the search term is empty. Full directory list remains displayed. No search is executed.

### TS-16: Rapid Type and Clear (Debounce Cancellation)

**Precondition:** Admin views the full directory.

1. Admin types "Smi" rapidly
2. Immediately clears the field before 300ms debounce triggers

**Expected Result:** No search executes. Full list remains displayed without a momentary flash of search results. No loading indicator appears.

### TS-17: Very Long Search Term

**Precondition:** Admin views the directory.

1. Admin attempts to type more than 100 characters in the search field

**Expected Result:** Search field stops accepting characters at 100. The search executes against the 100-character term after debounce.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-02.3.01 (List all users with pagination) | The base paginated directory list, sort controls, pagination, header count, and user entry structure must be established | Yes — search narrows the listing; listing must exist |
| FE-FND-02.1 (User CRUD & Profile) | User records with first name, last name, and email must exist for search to match against | Yes — no users to search without creation |
| US-FND-02.3.03 (Filter users by status, role, group, location, or department) | Filter state must be compatible with search for AND combination. Either story can be built first; the AND combination logic must be coordinated. | No — search works independently; AND combination applies when filters are available |

**Constraints:**

- Only Platform Admins can access the user directory and search
- Search is case-insensitive partial match on first name, last name, and email — no advanced operators
- Search term is not persisted — it exists only in the active browser session
- Debounce interval is 300 milliseconds — not user-configurable
- Maximum search term length is 100 characters
- Search and filters combine via AND logic when both are active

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

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. User-facing search story: Platform Admin searches the user directory by name or email with instant results. Main flow: admin types in a persistent search field above the list → 300ms debounce → case-insensitive partial match against first name, last name, and email → list narrows to matching users with matching text highlighted (bold/underline) → header shows contextual count "N of M users (X active, Y deactivated)" → pagination resets to page 1 and applies to results → admin selects a user to navigate to profile. 4 alternate flows (no matching users with empty state and suggestion, clear search restoring full list or filter-only set, search with active filters via AND intersection, email-only match with email highlighting). 2 failure flows (system error with inline message and stale list preserved, slow search with loading indicator and 3-second supplementary message). 1 input field (search text, max 100 characters, trimmed). 1 validation rule (max length enforced at input). 2 limits (300ms debounce, 100-char max). No state transitions. No notifications. No audit events (transient search interaction). 4 analytics events (search performed, zero results, search cleared, user selected from search). No PII created (search term transient, not persisted). 4 edge cases (rapid type-then-clear cancels debounce, concurrent data changes during search, broad single-character match, whitespace-only input treated as no search). 17 test scenarios covering happy path, email search, partial match, case insensitivity, empty results, clear via button and Escape, progressive narrowing, AND with filters, paginated results, pagination reset, error, slow load, whitespace, debounce cancellation, max length. 16/16 quality checklist passed.
