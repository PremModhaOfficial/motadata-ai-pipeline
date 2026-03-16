# Story Title & Metadata

**Story ID:** US-FND-07.1.03
**Epic:** Account & Branding (EP-FND-07)
**Feature:** Account Identity & Branding (FE-FND-07.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (persists and exposes color value for downstream consumption)

---

# User Story

As a **Platform Admin**,
I want **to set and update the platform's primary brand color**,
So that **the platform applies our organization's brand color across the support portal, email notifications, and UI elements — ensuring a consistent branded experience for all users**.

**Success Definition:**
The configured primary brand color is persisted and immediately reflected wherever the platform renders branded elements — portal accents, email template highlights, and agent UI. The platform ships with a neutral default color so it is visually coherent before any admin configuration.

---

# Preconditions

- Actor is authenticated with Platform Admin role (or equivalent permissions for account settings)
- Account entity exists with default branding values (seeded during platform initialization — default primary color: #333333)

---

# Out of Scope / Not Covered

- Secondary colors, custom fonts, or theme engine — PRD limits to primary color only
- How email templates or portal apply the color — those are the responsibility of the email infrastructure and support portal epics respectively
- Configuring account name or uploading logo — handled by sibling stories within this feature
- Viewing all branding settings together — handled by the branding settings view story
- Contrast checking or accessibility warnings for color choices — admin previews the color swatch and judges suitability

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin opens the branding settings area
2. System displays the current primary brand color as both a color swatch and its hex value (default #333333 if never configured, or the previously saved value)
3. Admin enters a hex color code in the text input
4. System auto-formats the input: adds `#` prefix if missing, expands 3-digit shorthand to 6-digit (e.g., `F00` → `#FF0000`), normalizes letters to uppercase
5. System updates the color swatch to reflect the entered value in real time
6. Admin saves the change
7. System validates the color value (see Validation Rules)
8. System persists the updated primary brand color
9. System confirms the save was successful
10. The updated primary brand color is immediately available to all consumers (portal accents, email template highlights, agent UI elements)

**End State:**
- The primary brand color is updated to the new value
- The admin sees the confirmed, saved color displayed as both swatch and hex value
- All downstream consumers reflect the new color on their next render

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — First-Time Configuration

**Trigger Condition:**
- Primary brand color has never been changed from the default (#333333)

**Flow:**
1. Admin opens branding settings for the first time
2. System displays #333333 (neutral dark gray) as the pre-filled default — shown as swatch and hex value
3. Admin replaces the default with their organization's brand color
4. Flow continues from Main Flow step 4

**End State:**
- Primary brand color is updated from default to the organization's brand color
- Default value is replaced

### Alternate Flow B — Color Picker Selection

**Trigger Condition:**
- Admin uses the visual color picker instead of typing a hex code

**Flow:**
1. Admin opens branding settings
2. System displays the current color as swatch and hex value
3. Admin opens the color picker and selects a color visually
4. System updates the hex input field to reflect the selected color (auto-populated, normalized to uppercase #RRGGBB)
5. Hex input and color picker remain in sync — changing either updates the other
6. Admin saves the change
7. Flow continues from Main Flow step 7

**End State:**
- Primary brand color is updated to the picker-selected value
- Hex input displays the normalized value matching the visual selection

### Alternate Flow C — No Change Made

**Trigger Condition:**
- Admin opens branding settings but does not modify the primary brand color (or navigates away without saving)

**Flow:**
1. Admin opens branding settings
2. System displays the current primary brand color
3. Admin navigates away or closes the settings without saving

**End State:**
- Primary brand color remains unchanged
- No audit event is recorded (no state change occurred)

---

## Failure & Recovery Flows

### Failure Scenario — Empty Color Value

**Trigger Condition:**
- Admin clears the hex input field entirely (or enters only whitespace, which is trimmed to empty)

**System Behavior (Functional):**
- System rejects the save and retains the previously saved primary brand color

**User Experience (User-Facing):**
- Message: "Primary brand color is required."
- Displayed inline below the color input field

**Recovery / Retry Behavior:**
- Admin enters a valid hex color code and saves again
- No data is lost — previously saved color remains in effect

### Failure Scenario — Invalid Hex Format

**Trigger Condition:**
- Admin enters a value that is not a valid hex color code after normalization (e.g., "red", "ZZZ123", "#GGHHII", "#12345")

**System Behavior (Functional):**
- System rejects the save and retains the previously saved primary brand color

**User Experience (User-Facing):**
- Message: "Enter a valid hex color code (e.g., #FF5500)."
- Displayed inline below the color input field

**Recovery / Retry Behavior:**
- Admin enters a valid hex color code and saves again
- The color swatch does not update for invalid input — it continues showing the last valid color

### Failure Scenario — System Save Failure

**Trigger Condition:**
- System is unable to persist the color change (e.g., service unavailable, unexpected error)

**System Behavior (Functional):**
- System retains the previously saved primary brand color — no partial update

**User Experience (User-Facing):**
- Message: "Unable to save primary brand color. Please try again."
- Displayed as a form-level banner

**Recovery / Retry Behavior:**
- Admin can retry the save immediately
- The entered value is preserved in the form — admin does not need to re-enter
- If the problem persists, admin should contact support

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Primary Brand Color | Text | Yes | 7 characters (including #) | #333333 | # prefix, hexadecimal digits (0–9, A–F) | Auto-formatted: `#` prefix added if missing, 3-digit shorthand expanded to 6-digit (e.g., `F00` → `#FF0000`), letters normalized to uppercase. Stored as `#RRGGBB`. Color swatch updates in real time as valid input is entered. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Primary Brand Color | Field is empty after trimming | Primary brand color is required. | Inline below field |
| V-02 | Primary Brand Color | Value is not a valid 3-digit or 6-digit hex color code after removing `#` prefix (characters outside 0–9, A–F, or length is not 3 or 6 digits) | Enter a valid hex color code (e.g., #FF5500). | Inline below field |

### Validation Timing

- **On blur (client-side):** V-01 (required check), V-02 (hex format check)
- **On submit:** All rules (V-01, V-02) execute as a final gate

---

## Limits & Thresholds

No system-level limits apply to this story. Primary brand color configuration is a low-frequency admin operation with no rate-limiting concerns.

---

### State Transitions (If Applicable)

Not applicable — the primary brand color is a simple value, not a state machine. It is either the default (#333333) or a configured value. Every save replaces the current value.

---

## Notifications

No notifications in this story. Color changes are administrative settings, not events that warrant user notification.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Primary brand color configured | Admin saves a new or updated primary brand color (Main Flow step 8) | Actor (who made the change), previous color value, new color value, timestamp | No PII — color is organizational branding data, not personal data |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Primary brand color configured | Admin saves a new or updated primary brand color | Platform setup progress — admin is actively configuring the platform's visual identity | Platform setup completion rate, branding adoption rate |

---

## Data Lifecycle

No PII or sensitive data created by this story. The primary brand color is organizational branding data, not personal data.

---

## Edge Cases & Handling

### Edge Case 1 — Concurrent Admin Edits

**Scenario:** Two Platform Admins open branding settings simultaneously and both update the primary brand color.

**System Behavior:** Last write wins. The second save overwrites the first. No merge conflict or locking mechanism.

**User Experience:** Each admin sees their own save confirmed. The admin who saved first will see the second admin's color on their next page load. No error is shown — both saves are valid operations.

### Edge Case 2 — 3-Digit Hex Shorthand

**Scenario:** Admin enters `F00` or `#F00` (3-digit shorthand for red).

**System Behavior:** System expands to `#FF0000` before validation and storage. The expanded value is displayed in the hex input field and used for the color swatch.

**User Experience:** Admin sees the input auto-expand to `#FF0000`. The swatch updates to show the resulting color. No error.

### Edge Case 3 — Partial Hex Input While Typing

**Scenario:** Admin types a hex value character by character (e.g., `#FF` — incomplete).

**System Behavior:** The color swatch does not update until the input forms a valid 3-digit or 6-digit hex code. No validation error is shown while the admin is actively typing — validation triggers on blur or submit only.

**User Experience:** Swatch shows the last valid color until the new input is complete and valid. No flicker or error during typing.

---

## Accessibility Notes

- **Focus management:** After a successful save, focus remains on the color input field with a visible success confirmation. After a validation error, focus moves to the first field with an error.
- **Screen reader announcements:** Success confirmation is announced ("Primary brand color saved successfully"). Validation errors are announced when they appear (e.g., "Error: Enter a valid hex color code"). Color swatch changes are not announced during typing — only the final saved value is announced.
- **Keyboard interaction:** Hex input follows standard text input behavior (tab/enter/escape). Color picker must be keyboard-accessible — admin can open, navigate, and select a color using keyboard. Enter submits the save action from the hex input.
- **Visual indicators:** Validation error state must not depend on color alone — error text and an icon or border change must accompany the red color indicator. The color swatch provides a visual preview, but the hex value is always displayed alongside it as a text-accessible representation.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can view the current primary brand color (default or previously configured) as both swatch and hex value
- Platform Admin can enter a hex color code and save it
- Platform Admin can select a color using the visual color picker and save it
- The hex input and color picker remain synchronized — changing either updates the other
- 3-digit hex shorthand is accepted and expanded to 6-digit (e.g., #F00 → #FF0000)
- Input is auto-formatted: # prefix added if missing, letters normalized to uppercase
- The saved color replaces the previous value and is immediately reflected in branding settings
- An empty color value is rejected with an inline error message
- An invalid hex format is rejected with an inline error message
- A failed save preserves the previously saved color and the admin's entered value in the form
- The color is available to downstream consumers (email templates, portal, UI) after save
- The platform ships with #333333 as the default primary brand color

## Non-Functional Acceptance Criteria

- Save action completes and confirms within 2 seconds (user-perceived)
- Validation errors appear within 1 second of blur or submit
- Color swatch updates in real time as valid hex input is entered
- Screen reader users receive confirmation of successful save and notification of validation errors
- Color picker is fully keyboard-accessible

---

## Test Scenarios

### TS-01: Set Primary Brand Color for First Time (Happy Path)

**Precondition:** Primary brand color is at default (#333333). Admin is authenticated with Platform Admin role.

1. Admin opens branding settings
2. System displays #333333 as the current color (swatch and hex value)
3. Admin clears the field and enters "FF5500"
4. System auto-formats to "#FF5500" and updates swatch to orange
5. Admin saves the change
6. System validates — no errors
7. System confirms save success

**Expected Result:** Primary brand color is now #FF5500. Default value replaced. Swatch shows orange.

### TS-02: Update Existing Primary Brand Color

**Precondition:** Primary brand color is #FF5500. Admin is authenticated.

1. Admin opens branding settings
2. System displays #FF5500 with orange swatch
3. Admin changes the hex value to "#0066CC"
4. Swatch updates to blue
5. Admin saves

**Expected Result:** Primary brand color is now #0066CC. Audit event recorded with previous (#FF5500) and new (#0066CC) values.

### TS-03: Select Color via Color Picker

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin opens the color picker
3. Admin selects a green color visually
4. Hex input auto-populates with the selected color (e.g., #00AA44)
5. Admin saves

**Expected Result:** Primary brand color saved as the picker-selected value. Hex input and swatch are in sync.

### TS-04: Empty Color Value Rejected

**Precondition:** Primary brand color is #0066CC. Admin is authenticated.

1. Admin opens branding settings
2. Admin clears the color field entirely
3. Admin saves (or tabs away from the field)

**Expected Result:** Inline error "Primary brand color is required." displayed below the field. Color remains #0066CC.

### TS-05: Invalid Hex Format Rejected

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin enters "GGHHII"
3. Admin saves

**Expected Result:** Inline error "Enter a valid hex color code (e.g., #FF5500)." displayed. Color not saved.

### TS-06: 3-Digit Hex Shorthand Accepted

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin enters "F00"
3. System auto-formats to "#FF0000"
4. Swatch updates to red
5. Admin saves

**Expected Result:** Primary brand color saved as #FF0000. Shorthand expanded correctly.

### TS-07: Hash Prefix Auto-Added

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin enters "FF5500" (without # prefix)
3. System auto-formats to "#FF5500"
4. Admin saves

**Expected Result:** Primary brand color saved as #FF5500. Hash prefix added automatically.

### TS-08: Lowercase Input Normalized

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin enters "#ff5500" (lowercase)
3. System normalizes to "#FF5500" (uppercase)
4. Admin saves

**Expected Result:** Primary brand color saved as #FF5500. Uppercase normalization applied.

### TS-09: System Save Failure

**Precondition:** Admin is authenticated. System save mechanism is unavailable.

1. Admin opens branding settings
2. Admin enters "#FF5500"
3. Admin saves
4. System fails to persist

**Expected Result:** Form-level banner "Unable to save primary brand color. Please try again." displayed. "#FF5500" remains in the form field. Previous color still in effect.

### TS-10: Color Picker and Hex Input Sync

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin enters "#FF0000" in hex input
3. Color swatch and picker update to red
4. Admin opens picker and selects blue
5. Hex input auto-updates to the selected blue hex value

**Expected Result:** Hex input and color picker remain synchronized throughout. Both reflect the same color at all times.

### TS-11: Navigate Away Without Saving

**Precondition:** Primary brand color is #0066CC. Admin is authenticated.

1. Admin opens branding settings
2. Admin views the current color but does not modify it
3. Admin navigates away

**Expected Result:** Primary brand color remains #0066CC. No audit event recorded.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| Platform initialization | Account entity with default primary brand color (#333333) must be seeded on startup | Yes |

**Constraints:**

- Single-tenant prototype — one primary brand color for the entire platform
- Primary color only — no secondary colors, gradients, or theme engine
- Color is applied to key brand elements by consumers (portal, email, UI) — this story defines the setting, not the application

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. Main flow: admin sets/updates primary brand color via hex input with auto-formatting and real-time swatch preview. Alternate flows: first-time configuration (replace default #333333), color picker selection (synced with hex input), no change (navigate away). Failure flows: empty value, invalid hex format, system save failure. 1 field (Primary Brand Color: text, required, 7 chars #RRGGBB, default #333333, auto-formatted with # prefix, 3-digit expansion, uppercase normalization). 2 validation rules with timing, 1 audit event (with previous and new values), 1 analytics event, no PII, 3 edge cases (concurrent edits, 3-digit shorthand, partial input while typing), 11 test scenarios. 16/16 quality checklist passed.
