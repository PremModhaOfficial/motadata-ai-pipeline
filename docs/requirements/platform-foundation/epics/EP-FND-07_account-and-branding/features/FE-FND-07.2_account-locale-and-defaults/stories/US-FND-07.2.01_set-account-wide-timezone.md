# Story Title & Metadata

**Story ID:** US-FND-07.2.01
**Epic:** Account & Branding (EP-FND-07)
**Feature:** Account Locale & Defaults (FE-FND-07.2)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (persists timezone and exposes it as the single source of truth for platform date/time rendering)

---

# User Story

As a **Platform Admin**,
I want **to set and update the account-wide timezone**,
So that **all date and time values across the platform — incident timestamps, audit logs, SLA displays, and any other temporal data — are rendered in our organization's operating timezone**.

**Success Definition:**
The configured timezone is persisted and immediately becomes the single source of truth for all date/time rendering across the platform. All timestamps (past and future) are displayed in the configured timezone.

---

# Preconditions

- Actor is authenticated with Platform Admin role (or equivalent permissions for account settings)
- Account entity exists with a default timezone value (UTC if locale detection has not run, or a detected value if the locale detection story has pre-filled it)

---

# Out of Scope / Not Covered

- Setting the date format — handled by the sibling date format story
- How individual platform modules apply the timezone to their date/time displays — handled by the locale application story
- Locale detection and pre-filling — handled by the locale detection story; this story receives the pre-filled value but does not perform detection
- Per-user timezone overrides — PRD constrains to account-wide only

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin opens the locale settings area
2. System displays the current timezone selection (pre-filled by locale detection, or default UTC if detection has not run)
3. System shows the selected timezone's current UTC offset and a sample of the current time in that timezone
4. Admin searches for a timezone by city or timezone name, or browses the list grouped by region (Americas, Europe, Asia/Pacific, Africa, Atlantic/Indian, etc.)
5. Admin selects a timezone from the list
6. System updates the displayed UTC offset and sample current time to reflect the newly selected timezone
7. Admin saves the change
8. System persists the updated timezone
9. System confirms the save was successful
10. The updated timezone is immediately the source of truth for all platform date/time rendering — all timestamps (past and future) are displayed in the new timezone

**End State:**
- The timezone is updated to the selected value
- The admin sees the confirmed, saved timezone with its UTC offset and sample time
- All platform modules render date/time values in the new timezone on their next render

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Accept Pre-Filled Value

**Trigger Condition:**
- Locale detection has pre-filled the timezone and it matches the organization's operating timezone

**Flow:**
1. Admin opens locale settings
2. System displays the pre-filled timezone (e.g., "America/New_York — UTC−05:00") with sample current time
3. Admin reviews the pre-filled value and confirms it is correct
4. Admin saves without making changes
5. Flow continues from Main Flow step 8

**End State:**
- Timezone is saved as the pre-filled value
- Zero-friction setup — admin confirmed without searching or browsing
- Audit event records the save (even though the value didn't change from the pre-fill, this is the admin's first explicit save)

### Alternate Flow B — Override Pre-Filled Value

**Trigger Condition:**
- Locale detection pre-filled a timezone that does not match the organization's operating timezone

**Flow:**
1. Admin opens locale settings
2. System displays the pre-filled timezone
3. Admin recognizes the pre-filled value is incorrect (e.g., admin is traveling, org operates in a different region)
4. Admin searches or browses for the correct timezone
5. Admin selects the correct timezone
6. Flow continues from Main Flow step 6

**End State:**
- Timezone is updated to the admin-selected value, overriding the detected value

### Alternate Flow C — First-Time Configuration Without Detection

**Trigger Condition:**
- Locale detection has not run or failed — timezone is at the UTC default

**Flow:**
1. Admin opens locale settings
2. System displays UTC as the current timezone with its offset (UTC+00:00) and sample time
3. Admin searches or browses for the correct timezone
4. Admin selects the organization's timezone
5. Flow continues from Main Flow step 6

**End State:**
- Timezone is updated from UTC to the admin-selected value

### Alternate Flow D — No Change Made

**Trigger Condition:**
- Admin opens locale settings but does not modify the timezone (or navigates away without saving)

**Flow:**
1. Admin opens locale settings
2. System displays the current timezone
3. Admin navigates away or closes the settings without saving

**End State:**
- Timezone remains unchanged
- No audit event is recorded (no state change occurred)

---

## Failure & Recovery Flows

### Failure Scenario — No Timezone Selected

**Trigger Condition:**
- Admin somehow clears the timezone selection (e.g., clears search without selecting a result) and attempts to save

**System Behavior (Functional):**
- System rejects the save and retains the previously saved timezone

**User Experience (User-Facing):**
- Message: "Timezone is required. Please select a timezone."
- Displayed inline below the timezone selection area

**Recovery / Retry Behavior:**
- Admin selects a timezone from the list and saves again
- No data is lost — previously saved timezone remains in effect

### Failure Scenario — System Save Failure

**Trigger Condition:**
- System is unable to persist the timezone change (e.g., service unavailable, unexpected error)

**System Behavior (Functional):**
- System retains the previously saved timezone — no partial update

**User Experience (User-Facing):**
- Message: "Unable to save timezone. Please try again."
- Displayed as a form-level banner

**Recovery / Retry Behavior:**
- Admin can retry the save immediately
- The selected timezone is preserved in the form — admin does not need to re-select
- If the problem persists, admin should contact support

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Timezone | Selection | Yes | — | UTC (or pre-filled by locale detection) | Curated list of IANA timezones | Grouped by region (Americas, Europe, Asia/Pacific, Africa, Atlantic/Indian). Searchable by city name or timezone name. Displays current UTC offset and sample current time for the selected timezone. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Timezone | No timezone is selected | Timezone is required. Please select a timezone. | Inline below selection area |

### Validation Timing

- **On submit:** V-01 executes as a final gate

---

## Limits & Thresholds

No system-level limits apply to this story. Timezone configuration is a low-frequency admin operation with no rate-limiting concerns.

---

### State Transitions (If Applicable)

Not applicable — the timezone is a simple value, not a state machine. It is either the default (UTC), a detected value, or an admin-configured value. Every save replaces the current value.

---

## Notifications

No notifications in this story. Timezone changes are administrative settings, not events that warrant user notification.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Timezone configured | Admin saves a new or updated timezone (Main Flow step 8) | Actor (who made the change), previous timezone, new timezone, timestamp | No PII — timezone is organizational configuration data, not personal data |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Timezone configured | Admin saves a new or updated timezone | Platform setup progress — admin is actively configuring locale preferences | Platform setup completion rate, locale adoption rate |
| Locale settings viewed | Admin opens the locale settings area (Main Flow step 1) | Admin engagement with locale configuration | Settings page visit frequency, feature discovery rate |

---

## Data Lifecycle

No PII or sensitive data created by this story. The timezone is organizational configuration data, not personal data.

---

## Edge Cases & Handling

### Edge Case 1 — Concurrent Admin Edits

**Scenario:** Two Platform Admins open locale settings simultaneously and both update the timezone.

**System Behavior:** Last write wins. The second save overwrites the first. No merge conflict or locking mechanism.

**User Experience:** Each admin sees their own save confirmed. The admin who saved first will see the second admin's timezone on their next page load. No error is shown — both saves are valid operations.

### Edge Case 2 — Timezone Change and Historical Timestamps

**Scenario:** Admin changes the timezone from UTC to America/New_York. Existing records (incidents, audit entries) have timestamps created when the timezone was UTC.

**System Behavior:** All timestamps are stored in a timezone-independent format. Changing the timezone is a display preference, not a data mutation. All timestamps — past and future — are rendered in the newly configured timezone on their next display.

**User Experience:** After the timezone change, an incident created at "2026-03-01 14:00 UTC" now displays as "2026-03-01 09:00 EST". The underlying data is unchanged. This is expected behavior — the admin changed how times are displayed, not the times themselves.

### Edge Case 3 — DST Transition Display

**Scenario:** Admin selects a timezone that observes daylight saving time (e.g., America/New_York). The current date is near a DST transition.

**System Behavior:** The timezone selection uses IANA timezone identifiers, which inherently include DST rules. The displayed UTC offset reflects the current offset (e.g., UTC−05:00 for EST, UTC−04:00 for EDT). The sample current time reflects the actual current time in that timezone, including any DST adjustment.

**User Experience:** The UTC offset shown may differ from what the admin expects if they are thinking of the "other" offset (e.g., they expect −05:00 but it's currently −04:00 during summer). The timezone name and sample time help the admin confirm they selected the correct zone regardless of DST state.

---

## Accessibility Notes

- **Focus management:** After a successful save, focus remains on the timezone selection area with a visible success confirmation. After a validation error, focus moves to the error message below the selection area. When the timezone list is opened, focus moves to the search input or first group.
- **Screen reader announcements:** Success confirmation is announced ("Timezone saved successfully"). Validation errors are announced when they appear. When a timezone is selected, the UTC offset and sample time update are announced ("Selected: America/New_York, UTC−05:00, current time 2:30 PM").
- **Keyboard interaction:** Search input follows standard text input behavior. Timezone list is navigable by keyboard — arrow keys to move between options, Enter to select, Escape to close. Region groups are expandable/collapsible via keyboard.
- **Visual indicators:** Validation error state must not depend on color alone — error text and an icon or border change must accompany the red color indicator. The currently selected timezone must be visually distinguishable from other options without relying on color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can view the current timezone (default UTC, detected value, or previously configured)
- Platform Admin can search for a timezone by city name or timezone name
- Platform Admin can browse timezones grouped by region
- Platform Admin can select a timezone and save it
- The selected timezone displays its current UTC offset and a sample of the current time in that timezone
- The saved timezone replaces the previous value and is immediately the source of truth for all platform date/time rendering
- All timestamps (past and future) are displayed in the configured timezone
- An empty timezone selection is rejected with an inline error message
- A failed save preserves the previously saved timezone and the admin's selection in the form
- The timezone accepts a pre-filled value from locale detection without requiring the admin to re-select

## Non-Functional Acceptance Criteria

- Save action completes and confirms within 2 seconds (user-perceived)
- Timezone list loads and is searchable within 1 second
- Sample current time updates within 1 second of selecting a new timezone
- Screen reader users can search, browse, and select a timezone using keyboard only

---

## Test Scenarios

### TS-01: Set Timezone for First Time (Happy Path)

**Precondition:** Timezone is at default UTC. Admin is authenticated with Platform Admin role.

1. Admin opens locale settings
2. System displays UTC as the current timezone with offset UTC+00:00 and sample time
3. Admin searches for "New York"
4. System shows "America/New_York" in search results
5. Admin selects "America/New_York"
6. System displays UTC−05:00 offset and updated sample time
7. Admin saves

**Expected Result:** Timezone is now America/New_York. UTC replaced. Audit event recorded with previous (UTC) and new (America/New_York) values.

### TS-02: Update Existing Timezone

**Precondition:** Timezone is America/New_York. Admin is authenticated.

1. Admin opens locale settings
2. System displays America/New_York with current offset and sample time
3. Admin browses the Europe region group
4. Admin selects "Europe/London"
5. System displays UTC+00:00 (or UTC+01:00 during BST) and updated sample time
6. Admin saves

**Expected Result:** Timezone is now Europe/London. Audit event recorded with previous and new values.

### TS-03: Accept Pre-Filled Timezone

**Precondition:** Locale detection pre-filled America/Chicago. Admin is authenticated.

1. Admin opens locale settings
2. System displays America/Chicago with offset and sample time
3. Admin reviews and confirms — no changes needed
4. Admin saves

**Expected Result:** Timezone saved as America/Chicago. Audit event recorded. Zero-friction setup.

### TS-04: Override Pre-Filled Timezone

**Precondition:** Locale detection pre-filled Europe/Berlin (admin's browser locale). Organization operates in Asia/Tokyo. Admin is authenticated.

1. Admin opens locale settings
2. System displays Europe/Berlin
3. Admin searches for "Tokyo"
4. Admin selects "Asia/Tokyo"
5. Admin saves

**Expected Result:** Timezone saved as Asia/Tokyo, overriding the detected Europe/Berlin. Audit event recorded.

### TS-05: No Timezone Selected — Rejected

**Precondition:** Admin is authenticated.

1. Admin opens locale settings
2. Admin clears the timezone selection somehow
3. Admin attempts to save

**Expected Result:** Inline error "Timezone is required. Please select a timezone." displayed. Previous timezone remains in effect.

### TS-06: System Save Failure

**Precondition:** Admin is authenticated. System save mechanism is unavailable.

1. Admin opens locale settings
2. Admin selects a timezone
3. Admin saves
4. System fails to persist

**Expected Result:** Form-level banner "Unable to save timezone. Please try again." displayed. Selected timezone preserved in the form. Previous timezone still in effect.

### TS-07: Historical Timestamps Re-Rendered

**Precondition:** Timezone was UTC. An incident was created at 14:00 UTC. Admin changes timezone to America/New_York (UTC−05:00).

1. Admin opens locale settings
2. Admin changes timezone from UTC to America/New_York
3. Admin saves
4. Admin navigates to the incident

**Expected Result:** The incident timestamp now displays as 09:00 (EST) instead of 14:00 (UTC). The underlying data is unchanged — only the display changed.

### TS-08: Browse by Region

**Precondition:** Admin is authenticated.

1. Admin opens locale settings
2. Admin opens the Asia/Pacific region group
3. System displays timezones in that region (e.g., Asia/Tokyo, Asia/Shanghai, Australia/Sydney, etc.)
4. Admin selects "Asia/Tokyo"
5. System displays the UTC offset and sample time for Asia/Tokyo

**Expected Result:** Timezone selected successfully via regional browsing. UTC offset and sample time are accurate for the selected zone.

### TS-09: Navigate Away Without Saving

**Precondition:** Timezone is America/New_York. Admin is authenticated.

1. Admin opens locale settings
2. Admin views the current timezone but does not modify it
3. Admin navigates away

**Expected Result:** Timezone remains America/New_York. No audit event recorded.

### TS-10: DST-Aware UTC Offset Display

**Precondition:** Admin is authenticated. Current date is during daylight saving time in the US.

1. Admin opens locale settings
2. Admin selects "America/New_York"
3. System displays UTC−04:00 (EDT, not EST)

**Expected Result:** UTC offset reflects the current DST state (−04:00 during EDT, −05:00 during EST). Sample time is correct for the current DST state. Timezone identifier remains "America/New_York" regardless of DST.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| Platform initialization | Account entity with default timezone (UTC) must be seeded on startup | Yes |
| US-FND-07.2.04 | Locale detection may pre-fill the timezone value before admin opens locale settings | No — this story works with or without a pre-filled value (defaults to UTC if detection has not run) |

**Constraints:**

- Single-tenant prototype — one timezone for the entire platform
- Account-wide only — no per-user timezone overrides
- IANA timezone identifiers only — no custom or abbreviated timezone names
- Changing timezone is a display preference — stored timestamps are not mutated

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. Main flow: admin sets/updates timezone from a region-grouped, searchable list with UTC offset and sample time preview. Alternate flows: accept pre-filled value (zero-friction), override pre-filled value, first-time without detection (UTC default), no change (navigate away). Failure flows: no timezone selected, system save failure. 1 field (Timezone: selection, required, IANA identifiers grouped by region, default UTC). 1 validation rule, 1 audit event (with previous and new timezone), 2 analytics events, no PII, 3 edge cases (concurrent edits, historical timestamps re-rendering, DST transition display), 10 test scenarios. 16/16 quality checklist passed.
