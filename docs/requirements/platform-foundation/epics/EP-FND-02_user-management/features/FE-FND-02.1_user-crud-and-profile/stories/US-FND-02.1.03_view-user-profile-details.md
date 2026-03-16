# Story Title & Metadata

**Story ID:** US-FND-02.1.03
**Epic:** User Management (EP-FND-02)
**Feature:** User CRUD & Profile (FE-FND-02.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (retrieves and assembles profile data from multiple sources)

---

# User Story

As a **Platform Admin**,
I want **to view a comprehensive profile for any user on the platform — including their personal details, status, role and group assignments, organizational placement, and activity information**,
So that **I have a single pane of glass to understand who this user is, what they can do, where they belong, and when they last accessed the platform — enabling informed decisions about edits, assignments, or deactivation**.

**Success Definition:**
The admin navigates to a user's profile and sees all available information organized clearly — profile fields, status, assignment summaries, and activity data — with appropriate empty states for data that isn't yet available, and clear visual distinction for deactivated users.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to view users
- The user record exists in the system (created via the user creation story)

---

# Out of Scope / Not Covered

- Editing profile fields — handled by the edit profile story; this story provides the view from which edits are initiated
- Deactivating a user — handled by the deactivation story; this story provides the view from which deactivation is initiated
- Managing role and group assignments — handled by the role and group assignment feature (FE-FND-02.2); this story displays read-only summaries
- Managing location and department assignments — handled by organizational structure (EP-FND-05, FE-FND-05.3); this story displays read-only summaries

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin navigates to a user's profile (via the user directory, a direct link, or redirect after user creation)
2. System retrieves the user's data and assembles the profile view
3. System displays the profile organized in three sections:

   **Profile Information section:**
   - Avatar (uploaded image or default placeholder — initials-based or generic icon)
   - First name and last name (displayed as full name)
   - Email address
   - Phone number (or "No phone number" if not provided)
   - User status badge: "Active" or "Deactivated"

   **Assignments section:**
   - Role assignments: list of assigned role names (or "No roles assigned" if none — though this should not occur given creation requires at least one role)
   - Group memberships: list of group names the user belongs to (or "No groups assigned" if none)
   - Location: primary location name with parent path (or "No location assigned" if not set)
   - Department: primary department name with parent path (or "No department assigned" if not set)

   **Activity section:**
   - Created date: date and time the user record was created, displayed in account-wide timezone and date format
   - Last login: date and time of the user's most recent sign-in, displayed in account-wide timezone and date format (or "Never signed in" if the user has not yet authenticated)

4. System displays available actions for the user: edit profile, manage assignments (link to role/group assignment), and deactivate — all enabled for Active users
5. Admin reviews the profile information

**End State:**
- Admin is viewing the complete user profile with all available data
- Admin can navigate to edit the profile, manage assignments, or deactivate the user (for Active users)
- The profile accurately reflects the current state of the user record and all cross-feature data

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — View Deactivated User

**Trigger Condition:**
- Admin navigates to a user whose status is Deactivated

**Flow:**
1. System retrieves the deactivated user's data and assembles the profile view
2. System displays all three sections with the same data as the main flow
3. User status badge displays "Deactivated" with visual distinction (muted styling applied to the profile)
4. Action buttons for edit profile, manage assignments, and deactivate are disabled or hidden — no management actions available
5. A clear indication is displayed that the user is deactivated and cannot be modified

**End State:**
- Admin sees the complete profile in a read-only, visually muted state
- All data is visible for reference (historical records preserved per INV-2)
- No edit, assignment, or deactivation actions are available
- Admin understands immediately that this is a deactivated user

### Alternate Flow B — View User with Minimal Data

**Trigger Condition:**
- Admin views a newly created user who has no optional data (no phone, no avatar, no groups, no org assignment) and has never signed in

**Flow:**
1. System retrieves the user's data
2. Profile Information section shows: default avatar placeholder, full name, email, "No phone number", status "Active"
3. Assignments section shows: role name(s) from creation, "No groups assigned", "No location assigned", "No department assigned"
4. Activity section shows: created date, "Never signed in"
5. All actions (edit, manage assignments, deactivate) are enabled

**End State:**
- Admin sees the profile with appropriate empty state messages for missing optional data
- No blank spaces, broken layouts, or missing sections — every field has either a value or a contextual message

### Alternate Flow C — View User via Post-Creation Redirect

**Trigger Condition:**
- Admin has just created a user and is redirected to the new user's profile (per the creation story)

**Flow:**
1. System displays the profile with a success confirmation message indicating the user was created
2. The success message is dismissible and does not obscure profile content
3. Profile displays as per the main flow (likely with minimal data — per Alternate Flow B)
4. Actions are enabled — admin can proceed to manage assignments or continue to the directory

**End State:**
- Admin sees confirmation of successful creation alongside the new user's profile
- Natural continuation point for the admin's workflow (assign groups, assign location/department, or return to directory)

### Alternate Flow D — Cross-Feature Data Not Yet Available

**Trigger Condition:**
- Features that provide cross-feature data (EP-FND-01 for last login, EP-FND-04 for groups, EP-FND-05 for org assignment) are not yet built or integrated

**Flow:**
1. System retrieves the user's data
2. For each cross-feature data point that is unavailable:
   - Last login: displays "Never signed in" (indistinguishable from a user who simply hasn't logged in — acceptable for prototype)
   - Group memberships: displays "No groups assigned"
   - Location: displays "No location assigned"
   - Department: displays "No department assigned"
3. Sections are always displayed — never hidden due to missing integrations

**End State:**
- Profile displays cleanly without errors, broken sections, or "unavailable" messages
- As cross-feature integrations are built, the data populates naturally without profile view changes

---

## Failure & Recovery Flows

### Failure Scenario — User Not Found

**Trigger Condition:**
- Admin navigates to a user profile using an invalid reference (e.g., bookmarked URL for a user that no longer exists — though hard-delete is not supported, this covers corrupted or invalid references)

**System Behavior (Functional):**
- System cannot locate the user record
- No profile is displayed

**User Experience (User-Facing):**
- Message: "User not found."
- Displayed as a page-level message
- Admin is provided a link to return to the user directory

**Recovery / Retry Behavior:**
- Admin navigates to the user directory to find the correct user

### Failure Scenario — System Error Loading Profile

**Trigger Condition:**
- System encounters an unexpected error while retrieving user data or assembling the profile view

**System Behavior (Functional):**
- Partial or no profile data is available

**User Experience (User-Facing):**
- Message: "Unable to load user profile. Please try again."
- Displayed as a page-level message
- Admin is provided a retry action and a link to return to the user directory

**Recovery / Retry Behavior:**
- Admin retries loading the profile
- If the problem persists, admin returns to the user directory

### Failure Scenario — Partial Cross-Feature Data Failure

**Trigger Condition:**
- Profile fields load successfully but one or more cross-feature data sources (last login, groups, org assignment) fail to respond

**System Behavior (Functional):**
- The profile displays with available data
- Failed cross-feature sections show their empty-state messages (e.g., "No groups assigned") rather than an error — the profile degrades gracefully

**User Experience (User-Facing):**
- Admin sees a complete profile layout with no errors
- Cross-feature data that failed to load appears as if the data simply doesn't exist yet
- No user-facing error for partial data failures — the profile is usable with the data that loaded

**Recovery / Retry Behavior:**
- Admin can refresh the page to retry loading all data
- The core profile data (name, email, phone, avatar, status, roles) is always available from the user record

---

## Field Definitions

This story displays fields but does not accept input. All field definitions are established in the creation story. The following describes the display behavior:

| Field | Display Type | Source | Empty State |
|---|---|---|---|
| Avatar | Image (or placeholder) | User record | Default placeholder: initials-based or generic icon |
| Full Name | Text (first name + last name) | User record | — (always present — required at creation) |
| Email | Text | User record | — (always present — required at creation) |
| Phone | Text | User record | "No phone number" |
| Status | Badge | User record | — (always present — Active or Deactivated) |
| Role(s) | List of role names | User record (role assignments) | "No roles assigned" (should not occur — creation requires at least one) |
| Group(s) | List of group names | Group membership data (EP-FND-04) | "No groups assigned" |
| Location | Text (name with parent path) | Org assignment data (EP-FND-05) | "No location assigned" |
| Department | Text (name with parent path) | Org assignment data (EP-FND-05) | "No department assigned" |
| Created Date | Date/time | User record | — (always present — set at creation) |
| Last Login | Date/time | Authentication data (EP-FND-01) | "Never signed in" |

---

## Validation Rules

No validation rules — this is a read-only display story with no user input.

---

## Limits & Thresholds

No system-level limits apply to this story. Viewing a single user profile has no rate limiting or concurrency concerns.

---

### State Transitions (If Applicable)

This story does not introduce state transitions. It is a read-only view that displays current state without modifying it.

---

## Notifications

No notifications in this story. Viewing a profile does not trigger any notification.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| User profile viewed | Admin navigates to and views a user's profile (Main Flow step 2) | Actor (admin who viewed the profile), viewed user identity, timestamp | Email of viewed user protected (organizational identity) |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| User profile viewed | Admin navigates to a user's profile (Main Flow step 2) | Admin engagement with user details — how often admins review user profiles | User management adoption, profile view frequency, navigation patterns (from directory vs. direct link vs. post-creation) |
| Deactivated user profile viewed | Admin views a deactivated user's profile (Alternate Flow A) | Interest in deactivated user records — reference frequency for historical users | Deactivated user reference rate, admin workflow patterns |

---

## Data Lifecycle

No PII or sensitive data created by this story. This story reads and displays existing data but does not create, modify, or store any data elements. PII data lifecycle is defined in the creation story for the fields displayed here.

---

## Edge Cases & Handling

### Edge Case 1 — Very Long Name

**Scenario:** A user has very long first and last names (up to 100 characters each, totaling up to 200+ characters for full name display).

**System Behavior:** The full name is displayed in its entirety. The layout accommodates long text without truncation — text wraps if necessary.

**User Experience:** Admin sees the complete full name. No tooltip or truncation needed — the profile layout is flexible enough to handle maximum-length names.

### Edge Case 2 — Many Roles Assigned

**Scenario:** A user has been assigned a large number of roles (e.g., 10+ roles through direct assignment).

**System Behavior:** All assigned roles are displayed in the assignments section. No truncation or pagination within the role list.

**User Experience:** Admin sees all assigned roles. If the list is long, the section expands to accommodate. Role names are displayed as a list, not a single comma-separated line.

### Edge Case 3 — Deep Org Hierarchy Path

**Scenario:** A user is assigned to a location or department deep in the hierarchy (e.g., "Global > North America > East Coast > New York > Manhattan Office").

**System Behavior:** The full parent path is displayed alongside the location or department name.

**User Experience:** Admin sees the complete path showing organizational context. The path uses a separator (e.g., " > ") between levels. Long paths wrap if necessary — no truncation.

### Edge Case 4 — Concurrent Profile Update

**Scenario:** Admin A is viewing a user's profile while Admin B edits the same user's profile simultaneously.

**System Behavior:** The profile view displays data as of the time it was loaded. It does not live-update when another admin makes changes.

**User Experience:** Admin A sees the profile as it was when loaded. If Admin A refreshes the page, the updated data from Admin B's edit is reflected. No conflict or error — viewing is read-only.

---

## Accessibility Notes

- **Focus management:** When the profile page loads, focus is placed on the primary content area (the user's name/heading). After a "User not found" or system error, focus moves to the error message. After dismissing the post-creation success message, focus returns to the profile content.
- **Screen reader announcements:** The user's full name and status are announced as the page heading (e.g., "Jane Smith — Active"). The success confirmation after creation is announced when it appears. Error messages ("User not found", "Unable to load user profile") are announced. Status badge text ("Active" or "Deactivated") is accessible — not conveyed by color alone.
- **Keyboard interaction:** Tab navigates through actionable elements: edit profile action, manage assignments link, deactivate action, role name links, and navigation links (back to directory). For deactivated users, disabled actions are skipped in the tab order. Standard navigation — no story-specific keyboard patterns.
- **Visual indicators:** Deactivated status uses both a badge label ("Deactivated") and visual muting — not color alone. The "Active" status badge is also labeled — not conveyed by color alone. Empty state messages ("No phone number", "No groups assigned", etc.) are visually distinct from populated data — not just lighter color text.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can navigate to any user's profile (active or deactivated) and see the comprehensive view
- Profile displays three organized sections: Profile Information, Assignments, and Activity
- Profile Information section shows: avatar (or default placeholder), full name, email, phone (or "No phone number"), and status badge
- Assignments section shows: role names, group names (or "No groups assigned"), location with path (or "No location assigned"), department with path (or "No department assigned")
- Activity section shows: created date (in account-wide format) and last login (in account-wide format, or "Never signed in")
- Active users show enabled actions: edit profile, manage assignments, deactivate
- Deactivated users show a clear visual distinction (status badge + muted styling) with all management actions disabled or hidden
- Deactivated user profiles display all data in read-only mode — no blank sections
- Post-creation redirect displays a dismissible success confirmation alongside the profile
- Empty state messages appear for all optional/cross-feature data when not available — no blank spaces or broken layouts
- Role names in the assignments section link to role detail (when available; degrade gracefully otherwise)
- Date/time values use account-wide timezone and date format settings
- "User not found" message displayed with directory link when navigating to an invalid user reference
- System error displays a retry action and directory link when profile data cannot be loaded
- Partial cross-feature data failure degrades gracefully — available data displayed, failed sections show empty state

## Non-Functional Acceptance Criteria

- Profile page loads within 1 second (user-perceived, from navigation to fully rendered profile)
- Focus is placed on the user's name/heading when the profile page loads
- Screen reader users can navigate and understand all profile sections using keyboard only
- Deactivated status is conveyed without relying on color alone (badge label + visual muting)

---

## Test Scenarios

### TS-01: View Active User with All Data (Happy Path)

**Precondition:** Active user "Jane Smith" exists with email "jane@example.com", phone "+1 555-1234", uploaded avatar, Agent role, member of "Support Team" group, assigned to location "New York" (under "North America"), department "IT Support" (under "IT"). User has signed in previously.

1. Admin navigates to Jane Smith's profile

**Expected Result:** Profile displays: avatar image, "Jane Smith", "jane@example.com", "+1 555-1234", "Active" badge. Assignments: "Agent" role, "Support Team" group, "North America > New York" location, "IT > IT Support" department. Activity: created date, last login date/time. Edit, manage assignments, and deactivate actions are enabled.

### TS-02: View Active User with Minimal Data

**Precondition:** Active user "John Doe" exists with email "john@example.com", no phone, no avatar, End-User role, no groups, no org assignment. User has never signed in.

1. Admin navigates to John Doe's profile

**Expected Result:** Profile displays: default avatar placeholder, "John Doe", "john@example.com", "No phone number", "Active" badge. Assignments: "End-User" role, "No groups assigned", "No location assigned", "No department assigned". Activity: created date, "Never signed in". All actions enabled.

### TS-03: View Deactivated User

**Precondition:** Deactivated user "Former Employee" exists with email "former@example.com", Agent role, member of "Support Team" group.

1. Admin navigates to Former Employee's profile

**Expected Result:** Profile displays with "Deactivated" badge and visual muting. All data visible (name, email, role, group, etc.). Edit, manage assignments, and deactivate actions are disabled or hidden. Clear indication of deactivated state.

### TS-04: Post-Creation Redirect

**Precondition:** Admin just created user "New User" via the creation form.

1. System redirects admin to New User's profile

**Expected Result:** Profile displays with a dismissible success confirmation ("User created successfully" or similar). Profile shows the new user's data. Success message does not obscure profile content. After dismissing, focus returns to profile content.

### TS-05: User Not Found

**Precondition:** Admin has a bookmarked or direct URL to a user profile with an invalid reference.

1. Admin navigates to the invalid user profile URL

**Expected Result:** "User not found." displayed as page-level message. Link to user directory provided. No partial profile displayed.

### TS-06: System Error Loading Profile

**Precondition:** System encounters an error retrieving user data.

1. Admin navigates to a user profile

**Expected Result:** "Unable to load user profile. Please try again." displayed as page-level message. Retry action and directory link provided.

### TS-07: Partial Cross-Feature Data Failure

**Precondition:** Active user exists. Group membership data source fails to respond. All other data loads successfully.

1. Admin navigates to the user's profile

**Expected Result:** Profile displays with all available data. Groups section shows "No groups assigned" (graceful degradation). No error message displayed. Core profile data is complete.

### TS-08: Last Login — Never Signed In

**Precondition:** Active user exists who has never authenticated.

1. Admin views the user's profile

**Expected Result:** Activity section shows created date and "Never signed in" for last login.

### TS-09: Long Name Display

**Precondition:** User exists with first name "Bartholomew-Christopher" (23 chars) and last name "Worthington-Smythe the Third" (28 chars).

1. Admin views the user's profile

**Expected Result:** Full name "Bartholomew-Christopher Worthington-Smythe the Third" displayed in its entirety. No truncation. Layout accommodates the long name.

### TS-10: Many Roles Assigned

**Precondition:** User exists with 5 roles assigned (e.g., Agent, Senior Agent, Team Lead, Reviewer, Escalation Manager).

1. Admin views the user's profile

**Expected Result:** All 5 roles displayed in the assignments section as a list. No truncation or "show more" pattern needed. Section expands to accommodate.

### TS-11: Deep Org Hierarchy Path

**Precondition:** User assigned to location "Manhattan Office" with hierarchy "Global > North America > East Coast > New York > Manhattan Office".

1. Admin views the user's profile

**Expected Result:** Location displays as "Global > North America > East Coast > New York > Manhattan Office". Full path visible. No truncation.

### TS-12: Date Format from Account Settings

**Precondition:** Account timezone set to "US/Eastern". Account date format set to "MM/DD/YYYY". User's created date is March 1, 2026 at 2:30 PM UTC.

1. Admin views the user's profile

**Expected Result:** Created date displays as "03/01/2026 09:30 AM" (converted to Eastern time, formatted per account settings).

### TS-13: Deactivated User — Actions Disabled

**Precondition:** Deactivated user exists.

1. Admin views the deactivated user's profile
2. Admin attempts to tab through actions

**Expected Result:** Edit, manage assignments, and deactivate actions are disabled/hidden. Tab skips disabled actions. No edit or deactivation can be initiated from this view.

### TS-14: Role Name Links

**Precondition:** Active user with "Agent" role. Role detail view is available (EP-FND-03).

1. Admin views the user's profile
2. Admin clicks the "Agent" role name in the assignments section

**Expected Result:** Admin is navigated to the Agent role detail view. If role detail view is not available, the role name is displayed as plain text (not a broken link).

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-02.1.01 | User records with profile fields, status, role assignments, and created date must exist | Yes — no profile to view without user data |
| EP-FND-01 (Authentication) | Last login timestamp for activity display | No — profile displays "Never signed in" if unavailable |
| EP-FND-04 (Group Management) | Group membership data for assignments summary | No — profile displays "No groups assigned" if unavailable |
| EP-FND-05 (Organizational Structure) | Location and department assignment data | No — profile displays "No location/department assigned" if unavailable |
| EP-FND-07 (Account & Branding) | Account-wide timezone and date format for date/time display | No — profile uses system defaults if not configured |

**Constraints:**

- Read-only view — no modifications to user data occur in this story
- Profile displays all users regardless of status (Active and Deactivated)
- Deactivated users are viewable but all management actions are disabled
- Cross-feature data degrades gracefully — profile always renders without errors
- Date/time values respect account-wide timezone and date format settings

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin views a comprehensive user profile organized in three sections (Profile Information, Assignments, Activity). Main flow: admin navigates to profile → system displays avatar, name, email, phone, status, role/group/org assignment summaries, created date, and last login. 4 alternate flows (deactivated user with visual distinction and disabled actions, minimal data with contextual empty states, post-creation redirect with success confirmation, cross-feature data unavailable with graceful degradation). 3 failure flows (user not found, system error, partial cross-feature failure). 11 display fields with empty state definitions. No validation rules (read-only). 2 audit events (profile viewed, deactivated user profile viewed). 2 analytics events (profile viewed, deactivated profile viewed). No PII created. 4 edge cases (very long name, many roles, deep org path, concurrent edit). 14 test scenarios. 16/16 quality checklist passed.
