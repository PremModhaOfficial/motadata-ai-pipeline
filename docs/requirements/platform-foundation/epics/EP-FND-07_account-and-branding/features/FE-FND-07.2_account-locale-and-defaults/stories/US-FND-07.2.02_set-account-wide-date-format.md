# Story Title & Metadata

**Story ID:** US-FND-07.2.02
**Epic:** Account & Branding (EP-FND-07)
**Feature:** Account Locale & Defaults (FE-FND-07.2)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (persists date format and exposes it as the single source of truth for platform date rendering)

---

# User Story

As a **Platform Admin**,
I want **to set and update the account-wide date format**,
So that **all date values across the platform — incident timestamps, audit logs, SLA displays, and any other date data — are rendered in our organization's preferred date convention**.

**Success Definition:**
The configured date format is persisted and immediately becomes the single source of truth for all date rendering across the platform. All dates (past and future) are displayed in the configured format.

---

# Preconditions

- Actor is authenticated with Platform Admin role (or equivalent permissions for account settings)
- Account entity exists with a default date format value (YYYY-MM-DD if locale detection has not run, or a detected value if the locale detection story has pre-filled it)

---

# Out of Scope / Not Covered

- Setting the timezone — handled by the sibling timezone story
- Time format (12-hour vs 24-hour) — deferred from prototype scope
- How individual platform modules apply the date format to their displays — handled by the locale application story
- Locale detection and pre-filling — handled by the locale detection story; this story receives the pre-filled value but does not perform detection
- Custom date format strings — admin selects from a curated list only

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin opens the locale settings area
2. System displays the current date format selection (pre-filled by locale detection, or default YYYY-MM-DD if detection has not run)
3. System shows each available format option with a sample date rendered in that format, using today's date as the reference
4. Admin selects a date format from the curated list
5. System highlights the selected format and its sample date
6. Admin saves the change
7. System persists the updated date format
8. System confirms the save was successful
9. The updated date format is immediately the source of truth for all platform date rendering — all dates (past and future) are displayed in the new format

**End State:**
- The date format is updated to the selected value
- The admin sees the confirmed, saved format with its sample date
- All platform modules render dates in the new format on their next render

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Accept Pre-Filled Value

**Trigger Condition:**
- Locale detection has pre-filled the date format and it matches the organization's preferred convention

**Flow:**
1. Admin opens locale settings
2. System displays the pre-filled date format with its sample date highlighted
3. Admin reviews the pre-filled value and confirms it is correct
4. Admin saves without making changes
5. Flow continues from Main Flow step 7

**End State:**
- Date format is saved as the pre-filled value
- Zero-friction setup — admin confirmed without browsing options
- Audit event records the save

### Alternate Flow B — Override Pre-Filled Value

**Trigger Condition:**
- Locale detection pre-filled a date format that does not match the organization's preferred convention

**Flow:**
1. Admin opens locale settings
2. System displays the pre-filled date format
3. Admin reviews the options and selects a different format
4. Flow continues from Main Flow step 5

**End State:**
- Date format is updated to the admin-selected value, overriding the detected value

### Alternate Flow C — First-Time Configuration Without Detection

**Trigger Condition:**
- Locale detection has not run or failed — date format is at the YYYY-MM-DD default

**Flow:**
1. Admin opens locale settings
2. System displays YYYY-MM-DD as the current date format with all options and sample dates visible
3. Admin selects the organization's preferred format
4. Flow continues from Main Flow step 5

**End State:**
- Date format is updated from the ISO default to the admin-selected value

### Alternate Flow D — No Change Made

**Trigger Condition:**
- Admin opens locale settings but does not modify the date format (or navigates away without saving)

**Flow:**
1. Admin opens locale settings
2. System displays the current date format
3. Admin navigates away or closes the settings without saving

**End State:**
- Date format remains unchanged
- No audit event is recorded (no state change occurred)

---

## Failure & Recovery Flows

### Failure Scenario — No Date Format Selected

**Trigger Condition:**
- Admin somehow deselects all format options and attempts to save

**System Behavior (Functional):**
- System rejects the save and retains the previously saved date format

**User Experience (User-Facing):**
- Message: "Date format is required. Please select a format."
- Displayed inline below the date format selection area

**Recovery / Retry Behavior:**
- Admin selects a format from the list and saves again
- No data is lost — previously saved format remains in effect

### Failure Scenario — System Save Failure

**Trigger Condition:**
- System is unable to persist the date format change (e.g., service unavailable, unexpected error)

**System Behavior (Functional):**
- System retains the previously saved date format — no partial update

**User Experience (User-Facing):**
- Message: "Unable to save date format. Please try again."
- Displayed as a form-level banner

**Recovery / Retry Behavior:**
- Admin can retry the save immediately
- The selected format is preserved in the form — admin does not need to re-select
- If the problem persists, admin should contact support

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Date Format | Selection | Yes | — | YYYY-MM-DD (or pre-filled by locale detection) | Curated list of 5 options (see below) | Each option displays a sample date using today's date as reference. Selected option is visually highlighted. |

### Curated Date Format Options

| Format Pattern | Sample (for March 15, 2026) | Convention |
|---|---|---|
| YYYY-MM-DD | 2026-03-15 | ISO 8601 (international) |
| MM/DD/YYYY | 03/15/2026 | US convention |
| DD/MM/YYYY | 15/03/2026 | European convention |
| DD-MMM-YYYY | 15-Mar-2026 | Abbreviated European |
| MMM DD, YYYY | Mar 15, 2026 | Abbreviated US |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Date Format | No date format is selected | Date format is required. Please select a format. | Inline below selection area |

### Validation Timing

- **On submit:** V-01 executes as a final gate

---

## Limits & Thresholds

No system-level limits apply to this story. Date format configuration is a low-frequency admin operation with no rate-limiting concerns.

---

### State Transitions (If Applicable)

Not applicable — the date format is a simple value, not a state machine. It is either the default (YYYY-MM-DD), a detected value, or an admin-configured value. Every save replaces the current value.

---

## Notifications

No notifications in this story. Date format changes are administrative settings, not events that warrant user notification.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Date format configured | Admin saves a new or updated date format (Main Flow step 7) | Actor (who made the change), previous date format, new date format, timestamp | No PII — date format is organizational configuration data, not personal data |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Date format configured | Admin saves a new or updated date format | Platform setup progress — admin is actively configuring locale preferences | Platform setup completion rate, locale adoption rate |

---

## Data Lifecycle

No PII or sensitive data created by this story. The date format is organizational configuration data, not personal data.

---

## Edge Cases & Handling

### Edge Case 1 — Concurrent Admin Edits

**Scenario:** Two Platform Admins open locale settings simultaneously and both update the date format.

**System Behavior:** Last write wins. The second save overwrites the first. No merge conflict or locking mechanism.

**User Experience:** Each admin sees their own save confirmed. The admin who saved first will see the second admin's format on their next page load. No error is shown — both saves are valid operations.

### Edge Case 2 — Date Format Change and Historical Records

**Scenario:** Admin changes the date format from YYYY-MM-DD to DD/MM/YYYY. Existing records (incidents, audit entries) have dates that were displayed in the previous format.

**System Behavior:** Dates are stored in a format-independent representation. Changing the date format is a display preference, not a data mutation. All dates — past and future — are rendered in the newly configured format on their next display.

**User Experience:** After the format change, a date previously displayed as "2026-03-15" now displays as "15/03/2026". The underlying data is unchanged. This is expected behavior.

### Edge Case 3 — Sample Date on Year Boundary

**Scenario:** Admin views the date format options on December 31 or January 1. The sample date uses "today's date."

**System Behavior:** Sample dates always use the actual current date. On December 31, the sample shows that day's date in each format. On January 1, the sample shows the new year's date.

**User Experience:** The sample accurately reflects how today's date looks in each format. No ambiguity — the admin sees real-time examples.

---

## Accessibility Notes

- **Focus management:** After a successful save, focus remains on the date format selection area with a visible success confirmation. After a validation error, focus moves to the error message below the selection area.
- **Screen reader announcements:** Success confirmation is announced ("Date format saved successfully"). Validation errors are announced when they appear. Each format option is announced with both its pattern and sample value (e.g., "DD/MM/YYYY — fifteen March twenty-twenty-six" or equivalent accessible description).
- **Keyboard interaction:** Format options are navigable by arrow keys. Enter or Space to select. Tab moves between the format selector and the save action. Standard keyboard patterns — no story-specific interactions.
- **Visual indicators:** The selected format must be visually distinguishable from unselected options without relying on color alone (e.g., border, check mark, or highlight pattern). Validation error state must not depend on color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can view the current date format (default YYYY-MM-DD, detected value, or previously configured)
- Platform Admin can select a date format from a curated list of 5 options
- Each format option displays a sample date using today's date as reference
- The saved date format replaces the previous value and is immediately the source of truth for all platform date rendering
- All dates (past and future) are displayed in the configured format
- An empty date format selection is rejected with an inline error message
- A failed save preserves the previously saved format and the admin's selection in the form
- The date format accepts a pre-filled value from locale detection without requiring the admin to re-select

## Non-Functional Acceptance Criteria

- Save action completes and confirms within 2 seconds (user-perceived)
- Format options and sample dates load within 1 second
- Screen reader users can navigate, compare, and select a date format using keyboard only

---

## Test Scenarios

### TS-01: Set Date Format for First Time (Happy Path)

**Precondition:** Date format is at default YYYY-MM-DD. Admin is authenticated with Platform Admin role.

1. Admin opens locale settings
2. System displays YYYY-MM-DD as the current format with all 5 options and sample dates
3. Admin selects DD/MM/YYYY
4. System highlights DD/MM/YYYY with its sample (e.g., "15/03/2026")
5. Admin saves

**Expected Result:** Date format is now DD/MM/YYYY. ISO default replaced. Audit event recorded with previous (YYYY-MM-DD) and new (DD/MM/YYYY) values.

### TS-02: Update Existing Date Format

**Precondition:** Date format is DD/MM/YYYY. Admin is authenticated.

1. Admin opens locale settings
2. System displays DD/MM/YYYY as the current selection
3. Admin selects MMM DD, YYYY
4. Admin saves

**Expected Result:** Date format is now MMM DD, YYYY. Audit event recorded with previous and new values.

### TS-03: Accept Pre-Filled Date Format

**Precondition:** Locale detection pre-filled MM/DD/YYYY. Admin is authenticated.

1. Admin opens locale settings
2. System displays MM/DD/YYYY as the pre-filled selection
3. Admin reviews and confirms — no changes needed
4. Admin saves

**Expected Result:** Date format saved as MM/DD/YYYY. Audit event recorded. Zero-friction setup.

### TS-04: Override Pre-Filled Date Format

**Precondition:** Locale detection pre-filled MM/DD/YYYY. Organization uses DD-MMM-YYYY. Admin is authenticated.

1. Admin opens locale settings
2. System displays MM/DD/YYYY as the pre-filled selection
3. Admin selects DD-MMM-YYYY
4. Admin saves

**Expected Result:** Date format saved as DD-MMM-YYYY, overriding the detected MM/DD/YYYY. Audit event recorded.

### TS-05: No Date Format Selected — Rejected

**Precondition:** Admin is authenticated.

1. Admin opens locale settings
2. Admin deselects the current format option somehow
3. Admin attempts to save

**Expected Result:** Inline error "Date format is required. Please select a format." displayed. Previous format remains in effect.

### TS-06: System Save Failure

**Precondition:** Admin is authenticated. System save mechanism is unavailable.

1. Admin opens locale settings
2. Admin selects a date format
3. Admin saves
4. System fails to persist

**Expected Result:** Form-level banner "Unable to save date format. Please try again." displayed. Selected format preserved in the form. Previous format still in effect.

### TS-07: Historical Dates Re-Rendered

**Precondition:** Date format was YYYY-MM-DD. An incident was created on March 15, 2026. Admin changes format to DD/MM/YYYY.

1. Admin changes date format to DD/MM/YYYY and saves
2. Admin navigates to the incident

**Expected Result:** The incident date now displays as "15/03/2026" instead of "2026-03-15". The underlying data is unchanged — only the display format changed.

### TS-08: Sample Dates Reflect Current Date

**Precondition:** Today is March 15, 2026. Admin is authenticated.

1. Admin opens locale settings
2. System displays all 5 format options with sample dates

**Expected Result:** All samples use March 15, 2026: "2026-03-15", "03/15/2026", "15/03/2026", "15-Mar-2026", "Mar 15, 2026".

### TS-09: Navigate Away Without Saving

**Precondition:** Date format is DD/MM/YYYY. Admin is authenticated.

1. Admin opens locale settings
2. Admin views the current format but does not modify it
3. Admin navigates away

**Expected Result:** Date format remains DD/MM/YYYY. No audit event recorded.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| Platform initialization | Account entity with default date format (YYYY-MM-DD) must be seeded on startup | Yes |
| US-FND-07.2.04 | Locale detection may pre-fill the date format value before admin opens locale settings | No — this story works with or without a pre-filled value (defaults to YYYY-MM-DD if detection has not run) |

**Constraints:**

- Single-tenant prototype — one date format for the entire platform
- Account-wide only — no per-user date format overrides
- Curated list only — no custom format strings
- 5 format options: YYYY-MM-DD, MM/DD/YYYY, DD/MM/YYYY, DD-MMM-YYYY, MMM DD, YYYY
- Changing date format is a display preference — stored dates are not mutated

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. Main flow: admin sets/updates date format from a curated list of 5 options with sample dates using today's date. Alternate flows: accept pre-filled value (zero-friction), override pre-filled value, first-time without detection (YYYY-MM-DD default), no change (navigate away). Failure flows: no format selected, system save failure. 1 field (Date Format: selection, required, 5 curated options, default YYYY-MM-DD). 1 validation rule, 1 audit event (with previous and new format), 1 analytics event, no PII, 3 edge cases (concurrent edits, historical dates re-rendering, sample date on year boundary), 9 test scenarios. 16/16 quality checklist passed.
