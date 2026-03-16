# Story Title & Metadata

**Story ID:** US-FND-07.1.02
**Epic:** Account & Branding (EP-FND-07)
**Feature:** Account Identity & Branding (FE-FND-07.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (stores logo and exposes it for downstream consumption; sanitizes SVG content)

---

# User Story

As a **Platform Admin**,
I want **to upload, replace, and remove the platform's logo**,
So that **the platform displays our organization's visual mark across the support portal, email notifications, and anywhere the logo appears — providing a branded experience for all users**.

**Success Definition:**
The uploaded logo is persisted and immediately available wherever the platform renders branding — portal header, email templates, and agent UI. When no logo is present, the platform gracefully falls back to displaying the account name as text.

---

# Preconditions

- Actor is authenticated with Platform Admin role (or equivalent permissions for account settings)
- Account entity exists with default branding values (seeded during platform initialization — no logo by default; text fallback using account name is active)

---

# Out of Scope / Not Covered

- Logo cropping, resizing, or image editing — admin uploads the image as-is within format, size, and dimension constraints
- How email templates or portal render the logo — those are the responsibility of the email infrastructure and support portal epics respectively
- Setting primary brand color or configuring account name — handled by sibling stories within this feature
- Viewing all branding settings together — handled by the branding settings view story

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin opens the branding settings area
2. System displays the current logo state: either the previously uploaded logo, or a text fallback showing the account name (if no logo has been uploaded)
3. Admin selects a logo file from their device
4. System validates the file (see Validation Rules)
5. System displays a preview of the selected logo within the branding settings area
6. Admin saves the change
7. System sanitizes the file if it is an SVG (removes embedded scripts and external references)
8. System stores the logo and confirms the save was successful
9. The uploaded logo is immediately available to all consumers (portal header, email templates, agent UI) — text fallback is replaced by the logo

**End State:**
- The logo is stored and displayed in the branding settings area
- The admin sees the confirmed, saved logo
- All downstream consumers render the logo on their next render (text fallback is no longer used)

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — First-Time Logo Upload

**Trigger Condition:**
- No logo has ever been uploaded (platform is using text fallback with account name)

**Flow:**
1. Admin opens branding settings for the first time
2. System displays the text fallback (account name displayed in place of a logo)
3. Admin selects a logo file
4. Flow continues from Main Flow step 4

**End State:**
- Logo is uploaded and replaces the text fallback
- Platform transitions from text-only branding to logo-based branding

### Alternate Flow B — Replace Existing Logo

**Trigger Condition:**
- A logo is already uploaded and admin wants to replace it

**Flow:**
1. Admin opens branding settings
2. System displays the current logo
3. Admin selects a new logo file
4. System validates the new file (see Validation Rules)
5. System displays a preview of the new logo
6. Admin saves the change
7. System replaces the previous logo with the new one (previous logo is discarded — no versioning or history)
8. System confirms the save was successful

**End State:**
- New logo replaces the previous logo
- Previous logo is permanently discarded
- All downstream consumers render the new logo on their next render

### Alternate Flow C — Remove Logo (Without Replacement)

**Trigger Condition:**
- A logo is currently uploaded and admin wants to remove it without uploading a replacement

**Flow:**
1. Admin opens branding settings
2. System displays the current logo with a remove action
3. Admin removes the logo
4. System removes the stored logo and reverts to text fallback using the account name
5. System confirms the removal was successful

**End State:**
- Logo is removed from storage
- Platform reverts to text fallback — the account name is displayed wherever the logo would appear
- No broken UI state — all consumers gracefully render the text fallback

### Alternate Flow D — No Change Made

**Trigger Condition:**
- Admin opens branding settings but does not upload, replace, or remove the logo (or navigates away without saving)

**Flow:**
1. Admin opens branding settings
2. System displays the current logo state (logo or text fallback)
3. Admin navigates away or closes the settings without making changes

**End State:**
- Logo state remains unchanged
- No audit event is recorded (no state change occurred)

---

## Failure & Recovery Flows

### Failure Scenario — Invalid File Type

**Trigger Condition:**
- Admin selects a file that is not PNG, JPG, or SVG (e.g., PDF, BMP, GIF, TIFF, WebP)

**System Behavior (Functional):**
- System rejects the file immediately after selection — no preview is shown, no save occurs

**User Experience (User-Facing):**
- Message: "Logo must be a PNG, JPG, or SVG file."
- Displayed inline below the logo upload area

**Recovery / Retry Behavior:**
- Admin selects a file in an accepted format
- No data is lost — current logo state (existing logo or text fallback) remains in effect

### Failure Scenario — File Too Large

**Trigger Condition:**
- Admin selects a file that exceeds 2 MB

**System Behavior (Functional):**
- System rejects the file immediately after selection — no preview is shown, no save occurs

**User Experience (User-Facing):**
- Message: "Logo file must be 2 MB or smaller."
- Displayed inline below the logo upload area

**Recovery / Retry Behavior:**
- Admin selects a smaller file or compresses the original
- No data is lost — current logo state remains in effect

### Failure Scenario — Invalid Dimensions

**Trigger Condition:**
- Admin selects an image where height exceeds width (portrait orientation), or dimensions fall outside the accepted range (below 100 × 50 px or above 1024 × 512 px)

**System Behavior (Functional):**
- System rejects the file after dimension check — no preview is shown, no save occurs

**User Experience (User-Facing):**
- If portrait orientation: "Logo must be landscape or square (width must be equal to or greater than height)."
- If below minimum: "Logo must be at least 100 pixels wide and 50 pixels tall."
- If above maximum: "Logo must be no larger than 1024 pixels wide and 512 pixels tall."
- Displayed inline below the logo upload area

**Recovery / Retry Behavior:**
- Admin selects an image that meets the dimension requirements
- No data is lost — current logo state remains in effect

### Failure Scenario — System Save Failure

**Trigger Condition:**
- System is unable to store the logo file (e.g., storage unavailable, unexpected error)

**System Behavior (Functional):**
- System retains the previous logo state — no partial update (previous logo or text fallback remains in effect)

**User Experience (User-Facing):**
- Message: "Unable to save logo. Please try again."
- Displayed as a form-level banner

**Recovery / Retry Behavior:**
- Admin can retry the save immediately
- The selected file and preview are preserved — admin does not need to re-select the file
- If the problem persists, admin should contact support

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Logo File | File | No | Max 2 MB file size | None (text fallback active) | File formats: PNG, JPG, SVG only | Dimensions: landscape or square (width ≥ height), min 100 × 50 px, max 1024 × 512 px. SVG files are sanitized (embedded scripts and external references removed) before storage. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Logo File | File type is not PNG, JPG, or SVG | Logo must be a PNG, JPG, or SVG file. | Inline below upload area |
| V-02 | Logo File | File size exceeds 2 MB | Logo file must be 2 MB or smaller. | Inline below upload area |
| V-03 | Logo File | Image height exceeds width (portrait orientation) | Logo must be landscape or square (width must be equal to or greater than height). | Inline below upload area |
| V-04a | Logo File | Image width < 100 px or height < 50 px | Logo must be at least 100 pixels wide and 50 pixels tall. | Inline below upload area |
| V-04b | Logo File | Image width > 1024 px or height > 512 px | Logo must be no larger than 1024 pixels wide and 512 pixels tall. | Inline below upload area |

### Validation Timing

- **On file selection (client-side):** V-01 (file type check), V-02 (file size check), V-03 (orientation check), V-04a/V-04b (dimension checks) — all validated immediately after file selection, before preview
- **On submit:** All rules (V-01 through V-04b) execute as a final gate

---

## Limits & Thresholds

No system-level limits apply to this story. Logo upload is a low-frequency admin operation with no rate-limiting concerns.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| No logo (text fallback) | Logo uploaded | Admin uploads and saves a logo | Logo displayed; text fallback replaced |
| Logo uploaded | Logo replaced | Admin uploads and saves a new logo | New logo displayed; previous logo discarded |
| Logo uploaded | No logo (text fallback) | Admin removes the logo | Text fallback restored; logo no longer displayed |

---

## Notifications

No notifications in this story. Logo changes are administrative settings, not events that warrant user notification.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Logo uploaded | Admin saves a logo for the first time (Main Flow step 8) | Actor (who uploaded), timestamp | No PII — logo is organizational data, not personal data |
| Logo replaced | Admin saves a new logo over an existing one (Alternate Flow B step 8) | Actor (who replaced), timestamp | No PII |
| Logo removed | Admin removes the logo without replacement (Alternate Flow C step 4) | Actor (who removed), timestamp | No PII |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Logo uploaded | Admin saves a logo (first-time or replacement) | Platform setup progress — admin is actively configuring the platform's visual identity | Platform setup completion rate, branding adoption rate |
| Logo removed | Admin removes the logo | Branding change — admin reverted to text-only branding | Branding configuration changes, feature usage patterns |

---

## Data Lifecycle

No PII or sensitive data created by this story. The logo is organizational branding data, not personal data. The logo file is retained as long as the account exists or until replaced/removed by an admin.

---

## Edge Cases & Handling

### Edge Case 1 — Double-Click Save

**Scenario:** Admin rapidly clicks the save action twice during logo upload.

**System Behavior:** System processes the first save and ignores the duplicate. Only one logo is stored; only one audit event is recorded.

**User Experience:** Admin sees a single success confirmation. No error or duplicate behavior.

### Edge Case 2 — File Selected but Not Saved

**Scenario:** Admin selects a valid logo file, sees the preview, but navigates away without saving.

**System Behavior:** The selected file is discarded. No change to stored logo state.

**User Experience:** On next visit, admin sees the previous logo state (existing logo or text fallback). The unsaved selection is not preserved.

### Edge Case 3 — Concurrent Admin Uploads

**Scenario:** Two Platform Admins open branding settings simultaneously and both upload different logos.

**System Behavior:** Last write wins. The second save overwrites the first. No merge conflict or locking mechanism.

**User Experience:** Each admin sees their own save confirmed. The admin who saved first will see the second admin's logo on their next page load. No error is shown — both saves are valid operations.

---

## Accessibility Notes

- **Focus management:** After a successful upload or removal, focus remains on the logo area with a visible success confirmation. After a validation error, focus moves to the error message below the upload area.
- **Screen reader announcements:** Success confirmation is announced ("Logo uploaded successfully" or "Logo removed successfully"). Validation errors are announced when they appear (e.g., "Error: Logo must be a PNG, JPG, or SVG file"). Logo preview state is announced ("Logo preview displayed" after valid file selection).
- **Keyboard interaction:** File selection must be keyboard-accessible (standard file picker trigger via Enter or Space). The remove action must be keyboard-accessible. No story-specific keyboard patterns beyond standard tab/enter/escape.
- **Visual indicators:** Validation error state must not depend on color alone — error text and an icon or border change must accompany the red color indicator. The distinction between "logo uploaded" and "text fallback active" must be visually clear without relying on color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can upload a logo file (PNG, JPG, or SVG) and see it displayed in the branding settings
- The uploaded logo replaces the text fallback and is immediately available to downstream consumers (portal, email, UI)
- Platform Admin can replace an existing logo with a new one — previous logo is discarded
- Platform Admin can remove the current logo — platform reverts to text fallback using the account name
- A file that is not PNG, JPG, or SVG is rejected with an inline error message
- A file exceeding 2 MB is rejected with an inline error message
- A portrait-oriented image (height > width) is rejected with an inline error message
- An image with dimensions outside the accepted range (below 100 × 50 px or above 1024 × 512 px) is rejected with an inline error message
- SVG files are sanitized (embedded scripts and external references removed) before storage
- A valid file is previewed before the admin confirms the save
- A failed save preserves the previous logo state and the admin's selected file in the form
- When no logo is uploaded, the platform displays the account name as a text fallback — no broken UI state

## Non-Functional Acceptance Criteria

- Upload and save completes and confirms within 3 seconds (user-perceived, accounting for file transfer)
- Validation errors appear within 1 second of file selection
- Logo preview renders within 2 seconds of valid file selection
- Screen reader users receive confirmation of successful upload/removal and notification of validation errors

---

## Test Scenarios

### TS-01: Upload Logo for First Time (Happy Path)

**Precondition:** No logo uploaded (text fallback active). Admin is authenticated with Platform Admin role.

1. Admin opens branding settings
2. System displays text fallback (account name in place of logo)
3. Admin selects a valid PNG file (200 × 100 px, 500 KB)
4. System validates — no errors
5. System displays a preview of the selected logo
6. Admin saves the change
7. System confirms save success

**Expected Result:** Logo is uploaded and displayed. Text fallback is replaced. Audit event "Logo uploaded" recorded.

### TS-02: Replace Existing Logo

**Precondition:** Logo "logo-v1.png" is currently uploaded. Admin is authenticated.

1. Admin opens branding settings
2. System displays the current logo
3. Admin selects a new valid JPG file
4. System validates — no errors
5. System displays a preview of the new logo
6. Admin saves
7. System confirms save success

**Expected Result:** New logo replaces the previous one. Previous logo discarded. Audit event "Logo replaced" recorded.

### TS-03: Remove Logo

**Precondition:** A logo is currently uploaded. Admin is authenticated.

1. Admin opens branding settings
2. System displays the current logo with a remove action
3. Admin removes the logo
4. System confirms removal

**Expected Result:** Logo is removed. Text fallback using account name is displayed. Audit event "Logo removed" recorded.

### TS-04: Invalid File Type Rejected

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin selects a PDF file
3. System validates the file

**Expected Result:** Inline error "Logo must be a PNG, JPG, or SVG file." displayed. No preview shown. Current logo state unchanged.

### TS-05: File Too Large Rejected

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin selects a valid PNG file that is 3 MB

**Expected Result:** Inline error "Logo file must be 2 MB or smaller." displayed. No preview shown. Current logo state unchanged.

### TS-06: Portrait Image Rejected

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin selects a PNG file with dimensions 200 × 400 px (portrait — height > width)

**Expected Result:** Inline error "Logo must be landscape or square (width must be equal to or greater than height)." displayed. No preview shown. Current logo state unchanged.

### TS-07: Image Below Minimum Dimensions Rejected

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin selects a PNG file with dimensions 50 × 25 px

**Expected Result:** Inline error "Logo must be at least 100 pixels wide and 50 pixels tall." displayed. No preview shown. Current logo state unchanged.

### TS-08: Image Above Maximum Dimensions Rejected

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin selects a PNG file with dimensions 2048 × 1024 px

**Expected Result:** Inline error "Logo must be no larger than 1024 pixels wide and 512 pixels tall." displayed. No preview shown. Current logo state unchanged.

### TS-09: SVG File Sanitized

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin selects a valid SVG file that contains embedded script elements
3. System validates format, size, and dimensions — passes
4. System displays preview
5. Admin saves
6. System sanitizes the SVG (removes scripts and external references) and stores the sanitized version

**Expected Result:** Logo saved successfully. Stored SVG does not contain embedded scripts or external references. Logo renders correctly in consumers.

### TS-10: System Save Failure

**Precondition:** Admin is authenticated. System storage is unavailable.

1. Admin opens branding settings
2. Admin selects a valid logo file
3. System displays preview
4. Admin saves
5. System fails to persist

**Expected Result:** Form-level banner "Unable to save logo. Please try again." displayed. Selected file and preview preserved in the form. Previous logo state remains in effect.

### TS-11: Square Logo Accepted

**Precondition:** Admin is authenticated.

1. Admin opens branding settings
2. Admin selects a PNG file with dimensions 256 × 256 px (square — width = height)
3. System validates — no errors
4. Admin saves

**Expected Result:** Logo uploaded successfully. Square orientation accepted (width ≥ height condition met).

### TS-12: Navigate Away Without Saving

**Precondition:** A logo is currently uploaded. Admin is authenticated.

1. Admin opens branding settings
2. Admin views the current logo but does not modify it
3. Admin navigates away

**Expected Result:** Logo remains unchanged. No audit event recorded.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| Platform initialization | Account entity with default branding values must exist (no logo by default, text fallback active) | Yes |
| US-FND-07.1.01 | Account name must be configured (provides the text fallback value when no logo is present) | No — text fallback uses the account name, but the default "ITSM Platform" name works if account name has not been configured yet |

**Constraints:**

- Single-tenant prototype — one logo for the entire platform
- Logo serves as the visual mark across portal, email, and agent UI — consumers render it at their own constrained size
- No logo versioning or history — replacing or removing a logo is permanent
- SVG files must be sanitized to prevent script injection — this is a business-level security requirement, not an implementation choice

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. Main flow: admin uploads logo with validation, preview, and persistence. Alternate flows: first-time upload (replaces text fallback), replace existing logo (previous discarded), remove logo (revert to text fallback), no change (navigate away). Failure flows: invalid file type, file too large, invalid dimensions (portrait/too small/too large), system save failure. 1 field (Logo File: file, optional, max 2 MB, PNG/JPG/SVG, landscape or square, 100×50 to 1024×512 px, SVG sanitized). 5 validation rules with timing, 3 state transitions, 3 audit events, 2 analytics events, no PII, 3 edge cases (double-click save, file selected but not saved, concurrent uploads), 12 test scenarios. 16/16 quality checklist passed.
