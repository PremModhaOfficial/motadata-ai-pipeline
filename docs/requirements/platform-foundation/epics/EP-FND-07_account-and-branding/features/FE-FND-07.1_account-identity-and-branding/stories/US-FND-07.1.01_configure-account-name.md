# Story Title & Metadata

**Story ID:** US-FND-07.1.01
**Epic:** Account & Branding (EP-FND-07)
**Feature:** Account Identity & Branding (FE-FND-07.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (persists and exposes name for downstream consumption)

---

# User Story

As a **Platform Admin**,
I want **to set and update the platform's account name**,
So that **the platform displays our organization's identity across email notifications, the support portal, and anywhere the account name appears — including as a text fallback when no logo is uploaded**.

**Success Definition:**
The configured account name is persisted and immediately reflected wherever the platform displays it — branding settings, email templates, portal header, and logo text fallback.

---

# Preconditions

- Actor is authenticated with Platform Admin role (or equivalent permissions for account settings)
- Account entity exists with default branding values (seeded during platform initialization — default name: "ITSM Platform")

---

# Out of Scope / Not Covered

- Logo upload and primary color configuration — handled by sibling stories within this feature
- Viewing all branding settings together — handled by the branding settings view story
- How email templates or portal consume the account name — those are the responsibility of the email infrastructure and support portal epics respectively

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin opens the branding settings area
2. System displays the current account name (default "ITSM Platform" if never configured, or the previously saved value)
3. Admin enters or modifies the account name
4. System trims leading and trailing whitespace from the input
5. Admin saves the change
6. System validates the account name (see Validation Rules)
7. System persists the updated account name
8. System confirms the save was successful
9. The updated account name is immediately available to all consumers (email templates, portal, logo text fallback, branding settings view)

**End State:**
- The account name is updated to the new value
- The admin sees the confirmed, saved account name
- All downstream consumers reflect the new name on their next render

---

## Alternate Flows (Valid Variations)

### Alternate Flow A – First-Time Configuration

**Trigger Condition:**
- Account name has never been changed from the default ("ITSM Platform")

**Flow:**
1. Admin opens branding settings for the first time
2. System displays "ITSM Platform" as the pre-filled default value
3. Admin replaces the default with their organization's name
4. Flow continues from Main Flow step 4

**End State:**
- Account name is updated from default to the organization's name
- Default value is replaced — no trace of "ITSM Platform" remains in the setting

### Alternate Flow B – No Change Made

**Trigger Condition:**
- Admin opens branding settings but does not modify the account name (or navigates away without saving)

**Flow:**
1. Admin opens branding settings
2. System displays the current account name
3. Admin navigates away or closes the settings without saving

**End State:**
- Account name remains unchanged
- No audit event is recorded (no state change occurred)

---

## Failure & Recovery Flows

### Failure Scenario – Empty Account Name

**Trigger Condition:**
- Admin clears the account name field entirely (or enters only whitespace, which is trimmed to empty)

**System Behavior (Functional):**
- System rejects the save and retains the previously saved account name

**User Experience (User-Facing):**
- Message: "Account name is required."
- Displayed inline below the account name field

**Recovery / Retry Behavior:**
- Admin enters a valid account name and saves again
- No data is lost — previously saved value remains in effect

### Failure Scenario – Name Exceeds Maximum Length

**Trigger Condition:**
- Admin enters an account name longer than 100 characters

**System Behavior (Functional):**
- System rejects the save and retains the previously saved account name

**User Experience (User-Facing):**
- Message: "Account name must be 100 characters or fewer."
- Displayed inline below the account name field

**Recovery / Retry Behavior:**
- Admin shortens the name and saves again

### Failure Scenario – Invalid Characters

**Trigger Condition:**
- Admin enters characters not in the allowed set (e.g., angle brackets, semicolons, script content)

**System Behavior (Functional):**
- System rejects the save and retains the previously saved account name

**User Experience (User-Facing):**
- Message: "Account name contains invalid characters. Only letters, numbers, spaces, hyphens, periods, ampersands, apostrophes, and parentheses are allowed."
- Displayed inline below the account name field

**Recovery / Retry Behavior:**
- Admin removes invalid characters and saves again

### Failure Scenario – System Save Failure

**Trigger Condition:**
- System is unable to persist the account name change (e.g., service unavailable, unexpected error)

**System Behavior (Functional):**
- System retains the previously saved account name — no partial update

**User Experience (User-Facing):**
- Message: "Unable to save account name. Please try again."
- Displayed as a form-level banner

**Recovery / Retry Behavior:**
- Admin can retry the save immediately
- The entered value is preserved in the form — admin does not need to re-enter
- If the problem persists, admin should contact support

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Account Name | Text | Yes | 1–100 characters | ITSM Platform | Letters (any script), numbers, spaces, hyphens (-), periods (.), ampersands (&), apostrophes ('), parentheses (()) | Auto-trimmed (leading/trailing whitespace removed before validation and save) |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Account Name | Field is empty after trimming | Account name is required. | Inline below field |
| V-02 | Account Name | Length exceeds 100 characters after trimming | Account name must be 100 characters or fewer. | Inline below field |
| V-03 | Account Name | Contains characters outside the allowed set | Account name contains invalid characters. Only letters, numbers, spaces, hyphens, periods, ampersands, apostrophes, and parentheses are allowed. | Inline below field |

### Validation Timing

- **On blur (client-side):** V-01 (required check), V-02 (length check), V-03 (character check)
- **On submit:** All rules (V-01, V-02, V-03) execute as a final gate

---

## Limits & Thresholds

No system-level limits apply to this story. Account name configuration is a low-frequency admin operation with no rate-limiting concerns.

---

### State Transitions (If Applicable)

Not applicable — the account name is a simple value, not a state machine. It is either the default or a configured value.

---

## Notifications

No notifications in this story. Account name changes are administrative settings, not events that warrant user notification.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Account name configured | Admin saves a new or updated account name (Main Flow step 7) | Actor (who made the change), previous account name, new account name, timestamp | No PII — account name is organizational data, not personal data |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Account name configured | Admin saves a new or updated account name | Platform setup progress — admin is actively configuring the platform identity | Platform setup completion rate, time-to-first-configuration dashboard |
| Branding settings viewed | Admin opens branding settings (Main Flow step 1) | Admin engagement with branding configuration | Settings page visit frequency, feature discovery rate |

---

## Data Lifecycle

No PII or sensitive data created by this story. The account name is organizational identity data, not personal data.

---

## Edge Cases & Handling

### Edge Case 1 — Concurrent Admin Edits

**Scenario:** Two Platform Admins open branding settings simultaneously and both update the account name.

**System Behavior:** Last write wins. The second save overwrites the first. No merge conflict or locking mechanism.

**User Experience:** Each admin sees their own save confirmed. The admin who saved first will see the second admin's value on their next page load. No error is shown — both saves are valid operations.

### Edge Case 2 — Whitespace-Only Input

**Scenario:** Admin enters only spaces, tabs, or other whitespace characters in the account name field.

**System Behavior:** Input is auto-trimmed, resulting in an empty string. Validation rule V-01 triggers.

**User Experience:** Admin sees "Account name is required." inline error. The previously saved name remains in effect.

---

## Accessibility Notes

- **Focus management:** After a successful save, focus remains on the account name field with a visible success confirmation. After a validation error, focus moves to the first field with an error.
- **Screen reader announcements:** Success confirmation is announced ("Account name saved successfully"). Validation errors are announced when they appear ("Error: Account name is required").
- **Keyboard interaction:** Standard tab/enter/escape — no story-specific keyboard patterns. Enter submits the save action.
- **Visual indicators:** Validation error state must not depend on color alone — error text and an icon or border change must accompany the red color indicator.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can view the current account name (default or previously configured)
- Platform Admin can enter a new account name and save it
- The saved account name replaces the previous value and is immediately reflected in the branding settings
- An empty or whitespace-only account name is rejected with an inline error message
- An account name exceeding 100 characters is rejected with an inline error message
- An account name with invalid characters is rejected with an inline error message
- A failed save preserves the previously saved account name and the admin's entered value in the form
- The account name is available to downstream consumers (email templates, portal, logo text fallback) after save

## Non-Functional Acceptance Criteria

- Save action completes and confirms within 2 seconds (user-perceived)
- Validation errors appear within 1 second of blur or submit
- Screen reader users receive confirmation of successful save and notification of validation errors

---

## Test Scenarios

### TS-01: Configure Account Name for First Time (Happy Path)

**Precondition:** Account name is at default value ("ITSM Platform"). Admin is authenticated with Platform Admin role.

1. Admin opens branding settings
2. System displays "ITSM Platform" as the current account name
3. Admin clears the field and enters "Acme Corporation"
4. Admin saves the change
5. System validates — no errors
6. System confirms save success

**Expected Result:** Account name is now "Acme Corporation". Default value is replaced.

### TS-02: Update Existing Account Name

**Precondition:** Account name is "Acme Corporation". Admin is authenticated.

1. Admin opens branding settings
2. System displays "Acme Corporation"
3. Admin changes the name to "Acme Corp"
4. Admin saves

**Expected Result:** Account name is now "Acme Corp". Previous value replaced. Audit event recorded with previous and new values.

### TS-03: Empty Account Name Rejected

**Precondition:** Account name is "Acme Corp". Admin is authenticated.

1. Admin opens branding settings
2. Admin clears the account name field entirely
3. Admin saves (or tabs away from the field)

**Expected Result:** Inline error "Account name is required." displayed below the field. Account name remains "Acme Corp".

### TS-04: Whitespace-Only Account Name Rejected

**Precondition:** Account name is "Acme Corp". Admin is authenticated.

1. Admin opens branding settings
2. Admin clears the field and enters "   " (spaces only)
3. Admin saves

**Expected Result:** Input is trimmed to empty. Inline error "Account name is required." displayed. Account name remains "Acme Corp".

### TS-05: Name Exceeding Maximum Length Rejected

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin enters a name that is 101 characters long
3. Admin saves

**Expected Result:** Inline error "Account name must be 100 characters or fewer." displayed. Name not saved.

### TS-06: Invalid Characters Rejected

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin enters "Acme <Corp>"
3. Admin saves

**Expected Result:** Inline error about invalid characters displayed. Name not saved.

### TS-07: System Save Failure

**Precondition:** Admin is authenticated. System save mechanism is unavailable.

1. Admin opens branding settings
2. Admin enters "New Name"
3. Admin saves
4. System fails to persist

**Expected Result:** Form-level banner "Unable to save account name. Please try again." displayed. "New Name" remains in the form field. Previous account name is still in effect.

### TS-08: No Change — Navigate Away

**Precondition:** Account name is "Acme Corp". Admin is authenticated.

1. Admin opens branding settings
2. Admin views the current name but does not modify it
3. Admin navigates away

**Expected Result:** Account name remains "Acme Corp". No audit event recorded.

### TS-09: Leading and Trailing Whitespace Trimmed

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin enters "  Acme Corp  " (leading and trailing spaces)
3. Admin saves

**Expected Result:** Account name saved as "Acme Corp" (trimmed). No validation error. Audit event shows "Acme Corp" as the new value.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| Platform initialization | Account entity with default name "ITSM Platform" must be seeded on startup | Yes |

**Constraints:**

- Single-tenant prototype — one account name for the entire platform
- Account name serves dual purpose: identity display and logo text fallback (when no logo is uploaded)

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. Main flow: admin sets/updates account name with validation and persistence. Alternate flows: first-time configuration (replace default), no change (navigate away). Failure flows: empty name, exceeds length, invalid characters, system save failure. 1 field (Account Name: text, required, 1–100 chars, auto-trimmed), 3 validation rules with timing, 1 audit event, 2 analytics events, no PII, 2 edge cases (concurrent edits, whitespace-only input), 9 test scenarios. 16/16 quality checklist passed.
