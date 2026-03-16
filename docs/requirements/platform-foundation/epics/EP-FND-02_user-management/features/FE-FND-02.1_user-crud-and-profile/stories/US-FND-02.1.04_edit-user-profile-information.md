# Story Title & Metadata

**Story ID:** US-FND-02.1.04
**Epic:** User Management (EP-FND-02)
**Feature:** User CRUD & Profile (FE-FND-02.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (validates input, enforces email uniqueness with self-exclusion, persists changes, checks deactivated-user restriction)

---

# User Story

As a **Platform Admin**,
I want **to edit a user's profile information — name, email, phone, and avatar — from their profile page**,
So that **user records stay accurate and up-to-date as personnel details change, ensuring correct identity across authentication, notifications, directory listings, and downstream module references**.

**Success Definition:**
The admin modifies one or more profile fields for an active user, the system validates all changes (including email uniqueness re-validation if email changed), saves the updates, and the admin sees the refreshed profile reflecting the new information.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to edit users
- The user record exists and is in Active status (deactivated users cannot be edited — per the deactivated-user prevention story)
- The admin is viewing the user's profile (per the view profile story)

---

# Out of Scope / Not Covered

- Password changes — users change their own password via the password reset feature (FE-FND-01.2); admin sets the initial password only at creation
- Role and group assignment changes — handled by the role and group assignment feature (FE-FND-02.2); the edit profile form does not include role or group fields
- Location and department assignment changes — handled by organizational structure (EP-FND-05, FE-FND-05.3)
- User status changes (deactivation) — handled by the deactivation story; the edit form does not include a status field
- Deactivated user editing — blocked by the deactivated-user prevention story before this story's flow begins

---

# Functional Description

## Main Flow (Happy Path)

1. Admin initiates edit from the user's profile view (per the view profile story)
2. System displays the edit form with all editable fields pre-populated with the user's current values: first name, last name, email, phone, and avatar (showing current image or default placeholder)
3. Admin modifies one or more fields
4. Admin submits the changes
5. System validates all fields using the same rules as creation: required presence (first name, last name, email), format, length, and allowed characters
6. If the email was changed, system presents a confirmation: "Changing this user's email will affect their sign-in credentials. Continue?"
7. Admin confirms the email change
8. System checks email uniqueness across all users, excluding the user being edited (per the email uniqueness story with self-exclusion)
9. All validations pass — system saves the changes to the user record
10. System redirects the admin to the user's profile view with a success confirmation indicating the profile was updated

**End State:**
- The user record reflects the updated profile fields
- The admin is viewing the refreshed profile with the new information
- If the email was changed, the user's sign-in credential is updated — they must use the new email to sign in
- All downstream references to this user (directory listings, incident assignments, asset ownership) reflect the updated data

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Edit Without Email Change

**Trigger Condition:**
- Admin modifies name, phone, or avatar fields but does not change the email address

**Flow:**
1. Admin modifies non-email fields
2. Admin submits
3. System validates all fields (email uniqueness check still runs but passes immediately due to self-exclusion — email is unchanged)
4. No email change confirmation dialog is presented
5. System saves changes
6. Admin is redirected to the updated profile view with success confirmation

**End State:**
- Profile updated. No email-related confirmation needed. Same success experience as main flow.

### Alternate Flow B — Replace Avatar

**Trigger Condition:**
- Admin uploads a new avatar image to replace the current one

**Flow:**
1. Admin selects a new avatar file (JPEG or PNG, up to 2 MB)
2. System shows a preview of the new image replacing the current avatar
3. Admin submits
4. System validates the avatar file and all other fields
5. Changes saved — new avatar replaces the previous one

**End State:**
- User profile displays the new avatar. Previous avatar is replaced (not retained).

### Alternate Flow C — Remove Avatar

**Trigger Condition:**
- Admin removes the current avatar (reverts to default placeholder)

**Flow:**
1. Admin selects the remove avatar action on the current avatar
2. System shows the default placeholder (initials-based or generic icon) as preview
3. Admin submits
4. System saves — avatar cleared, default placeholder applied

**End State:**
- User profile displays the default avatar placeholder. The removed image is no longer associated with the user.

### Alternate Flow D — No Changes Submitted

**Trigger Condition:**
- Admin opens the edit form and submits without modifying any fields

**Flow:**
1. Admin opens the edit form — fields pre-populated with current values
2. Admin submits without making any changes
3. System detects no modifications — performs a no-op save
4. Admin is redirected to the profile view

**End State:**
- No changes to the user record. Admin returns to the profile view. No error, no special message — same flow as a successful save.

### Alternate Flow E — Cancel Edit

**Trigger Condition:**
- Admin decides to discard changes and return to the profile view without saving

**Flow:**
1. Admin opens the edit form and optionally modifies fields
2. Admin selects the cancel action
3. If any fields were modified, system displays a confirmation: "You have unsaved changes. Are you sure you want to discard them?"
4. Admin confirms cancellation
5. Admin is returned to the profile view with no changes applied

**End State:**
- No changes saved. User record unchanged. Admin is back on the profile view.

---

## Failure & Recovery Flows

### Failure Scenario — Missing Required Fields

**Trigger Condition:**
- Admin clears a required field (first name, last name, or email) and submits

**System Behavior (Functional):**
- System rejects the submission without saving
- All entered values are preserved

**User Experience (User-Facing):**
- Message (per empty field):
  - First name empty: "First name is required."
  - Last name empty: "Last name is required."
  - Email empty: "Email is required."
- Displayed inline below the respective field(s)

**Recovery / Retry Behavior:**
- Admin restores the field value and submits again

### Failure Scenario — Invalid Email Format

**Trigger Condition:**
- Admin changes the email to a value that does not match a valid email format

**System Behavior (Functional):**
- System rejects the submission
- All entered values are preserved

**User Experience (User-Facing):**
- Message: "Enter a valid email address."
- Displayed inline below the email field

**Recovery / Retry Behavior:**
- Admin corrects the email format and submits again

### Failure Scenario — Duplicate Email

**Trigger Condition:**
- Admin changes the email to a value that belongs to another user (active or deactivated)

**System Behavior (Functional):**
- Email uniqueness check (with self-exclusion) detects a conflict with another user
- System rejects the submission — no changes saved

**User Experience (User-Facing):**
- Message: "A user with this email address already exists."
- Displayed inline below the email field

**Recovery / Retry Behavior:**
- Admin enters a different email or reverts to the original email and submits again

### Failure Scenario — Invalid Name Characters

**Trigger Condition:**
- Admin enters characters in first name or last name that are not letters, spaces, hyphens, or apostrophes

**System Behavior (Functional):**
- System rejects the submission
- All entered values are preserved

**User Experience (User-Facing):**
- Message (first name): "First name can only contain letters, spaces, hyphens, and apostrophes."
- Message (last name): "Last name can only contain letters, spaces, hyphens, and apostrophes."
- Displayed inline below the respective field

**Recovery / Retry Behavior:**
- Admin corrects the name and submits again

### Failure Scenario — Invalid Phone Format

**Trigger Condition:**
- Admin enters a phone value outside 7–20 characters or containing characters other than digits, spaces, hyphens, plus sign, or parentheses

**System Behavior (Functional):**
- System rejects the submission
- All entered values are preserved

**User Experience (User-Facing):**
- Message: "Enter a valid phone number."
- Displayed inline below the phone field

**Recovery / Retry Behavior:**
- Admin corrects the phone number or clears the field (phone is optional) and submits again

### Failure Scenario — Invalid Avatar File

**Trigger Condition:**
- Admin uploads a file that is not JPEG or PNG, or exceeds 2 MB

**System Behavior (Functional):**
- System rejects the file immediately (before form submission)
- The invalid file is not retained — the avatar reverts to the previous image (or default placeholder if no previous avatar)
- All other form fields are preserved

**User Experience (User-Facing):**
- Message (wrong format): "Avatar must be a JPEG or PNG image."
- Message (too large): "Avatar must be 2 MB or smaller."
- Displayed inline below the avatar upload area

**Recovery / Retry Behavior:**
- Admin selects a valid image file, removes the avatar, or keeps the current avatar

### Failure Scenario — Email Change Confirmation Declined

**Trigger Condition:**
- Admin changes the email, submits, and the email change confirmation dialog appears, but admin declines

**System Behavior (Functional):**
- No changes are saved
- Admin returns to the edit form with all entered values preserved (including the changed email)

**User Experience (User-Facing):**
- The confirmation dialog closes
- The edit form is still displayed with all modifications intact
- Admin can adjust the email, submit again, or cancel the edit

**Recovery / Retry Behavior:**
- Admin can revert the email to its original value and submit (no confirmation needed for non-email changes), or change to a different email and submit again

### Failure Scenario — User Deactivated Between Form Load and Submit

**Trigger Condition:**
- Admin loads the edit form for an Active user, but another admin deactivates that user before the first admin submits

**System Behavior (Functional):**
- System checks user status at submission time (per the deactivated-user prevention story)
- The user is now Deactivated — the edit is rejected
- No changes are saved

**User Experience (User-Facing):**
- Message: "This user has been deactivated and can no longer be edited."
- Displayed as a form-level banner

**Recovery / Retry Behavior:**
- Admin is returned to the user's profile view (which now shows the deactivated state)
- No further edits possible for this user

### Failure Scenario — System Error During Save

**Trigger Condition:**
- System encounters an unexpected error while saving the profile changes

**System Behavior (Functional):**
- No changes are saved to the user record
- The user's profile remains in its previous state

**User Experience (User-Facing):**
- Message: "Unable to save changes. Please try again."
- Displayed as a form-level banner above the edit form
- All entered values are preserved

**Recovery / Retry Behavior:**
- Admin submits again
- If the problem persists, admin should contact system support

---

## Field Definitions

All editable fields reuse the definitions from the creation story. The edit form displays the same fields with identical validation constraints:

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| First Name | Text | Yes | 1–100 characters | Pre-populated with current value | Letters, spaces, hyphens, apostrophes | Auto-trimmed. |
| Last Name | Text | Yes | 1–100 characters | Pre-populated with current value | Letters, spaces, hyphens, apostrophes | Auto-trimmed. |
| Email | Email | Yes | Max 254 characters | Pre-populated with current value | RFC 5322 email format | Auto-trimmed. Normalized to lowercase before validation and storage. Email change triggers confirmation dialog before save. |
| Phone | Text | No | 7–20 characters | Pre-populated with current value (or empty) | Digits, spaces, hyphens, plus sign, parentheses | Auto-trimmed. Can be cleared (reverts to empty). |
| Avatar | File | No | Max 2 MB file size | Shows current avatar or default placeholder | JPEG (.jpg, .jpeg) and PNG (.png) formats only | Preview shows current or newly selected image. Remove action reverts to default placeholder. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | First Name | Field is empty | First name is required. | Inline below first name field |
| V-02 | Last Name | Field is empty | Last name is required. | Inline below last name field |
| V-03 | Email | Field is empty | Email is required. | Inline below email field |
| V-04 | Email | Value does not match a valid email format | Enter a valid email address. | Inline below email field |
| V-05 | Email | Email belongs to another user (self-exclusion applied per the email uniqueness story) | A user with this email address already exists. | Inline below email field |
| V-06 | Phone | Value is outside 7–20 characters or contains invalid characters | Enter a valid phone number. | Inline below phone field |
| V-07 | Avatar | File is not JPEG or PNG format | Avatar must be a JPEG or PNG image. | Inline below avatar upload area |
| V-08 | Avatar | File exceeds 2 MB | Avatar must be 2 MB or smaller. | Inline below avatar upload area |
| V-09 | First Name | Contains characters other than letters, spaces, hyphens, or apostrophes | First name can only contain letters, spaces, hyphens, and apostrophes. | Inline below first name field |
| V-10 | Last Name | Contains characters other than letters, spaces, hyphens, or apostrophes | Last name can only contain letters, spaces, hyphens, and apostrophes. | Inline below last name field |

### Validation Timing

- **On blur (client-side):** V-01 (first name required), V-02 (last name required), V-03 (email required), V-04 (email format), V-06 (phone format), V-09 (first name characters), V-10 (last name characters)
- **On blur (server-side):** V-05 (email uniqueness with self-exclusion)
- **On file selection (client-side):** V-07 (avatar format), V-08 (avatar size)
- **On submit:** All rules (V-01 through V-10) execute as a final gate

---

## Limits & Thresholds

No system-level limits apply to this story. Profile editing is restricted to authenticated Platform Admins — no public-facing surface. No rate limiting for prototype scope.

---

### State Transitions (If Applicable)

This story does not change user status. It modifies profile field values within the Active state.

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| Active (current profile values) | Active (updated profile values) | Admin submits valid edits and system saves changes | Admin sees refreshed profile with updated values and success confirmation |

---

## Notifications

No notifications in this story. Profile edits do not trigger a notification to the affected user. The admin communicates changes out-of-band if needed (e.g., informing a user their email has been changed).

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| User profile edited | Admin submits valid changes and system saves the updated record (Main Flow step 9) | Actor (admin who made the edit), edited user identity, which fields were changed (field names, not values), previous and new values for changed fields, timestamp | Email values protected (organizational identity). Previous and new values captured for audit trail — PII fields (name, email, phone) protected per data privacy requirements. |
| User profile edit failed — duplicate email | Email uniqueness check fails during edit (duplicate email failure flow) | Actor (admin), edited user identity, attempted email, reason (duplicate), timestamp | Attempted email protected |
| User profile edit failed — user deactivated | User found to be deactivated at submission time | Actor (admin), edited user identity, reason (user deactivated), timestamp | No PII in status-check failure |
| User profile edit failed — validation error | Form submission rejected due to validation failure | Actor (admin), reason (which validations failed), timestamp | No PII in validation failure events |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Profile edit initiated | Admin opens the edit form from the profile view (Main Flow step 1) | Admin engagement with user profile editing — how often admins modify user data | User management adoption, edit frequency |
| Profile edit submitted | Admin submits the edit form (Main Flow step 4) | Edit attempt — tracks how often edits are submitted vs. cancelled | Edit completion rate, submission-to-success rate |
| Profile edit succeeded | Changes saved successfully (Main Flow step 9) | Successful profile maintenance — which fields are most commonly changed | Edit success rate, field change frequency breakdown, edits per admin |
| Profile edit cancelled | Admin cancels the edit (Alternate Flow E) | Edit abandonment — admin decided not to save changes | Edit cancellation rate, edit funnel drop-off |
| Email change confirmed | Admin confirms the email change dialog (Main Flow step 7) | Email change frequency — how often admins change user emails | Email change rate, email change confirmation rate |

---

## Data Lifecycle

This story modifies existing PII data elements — it does not create new data elements. Data lifecycle (retention, deletion triggers, compliance basis) is defined in the creation story for all profile fields. The following applies specifically to edits:

| Data Element | PII | Edit Behavior | Audit Implication |
|---|---|---|---|
| First Name | Yes | Previous value overwritten with new value | Previous value captured in audit trail for change tracking |
| Last Name | Yes | Same as First Name | Same as First Name |
| Email | Yes | Previous value overwritten; new value checked for uniqueness | Previous and new email captured in audit trail. Previous email is released (but not made available — the user record is the same, email just changed). |
| Phone | Yes | Previous value overwritten (or cleared if removed) | Previous value captured in audit trail |
| Avatar | Yes (likeness) | Previous image replaced with new image (or default placeholder if removed) | Change recorded in audit trail (avatar changed/removed) — image content not captured in audit |

---

## Edge Cases & Handling

### Edge Case 1 — Double-Click on Save

**Scenario:** Admin clicks the save action twice rapidly, potentially triggering duplicate save attempts.

**System Behavior:** The save action is disabled after the first click to prevent duplicate processing. Only one save attempt is processed.

**User Experience:** The save action becomes non-interactive after the first click and shows a processing indicator. If save succeeds, admin is redirected to the profile view. If it fails, the action is re-enabled and the error is displayed.

### Edge Case 2 — Browser Navigation Away from Unsaved Edit

**Scenario:** Admin has modified fields in the edit form and navigates away (browser back, closes tab, clicks a navigation link).

**System Behavior:** If any fields were modified, the system prompts the admin with a confirmation to prevent accidental loss of changes.

**User Experience:** Browser-standard confirmation dialog: "You have unsaved changes. Are you sure you want to leave?" Admin can stay and continue editing, or leave and lose the changes. No data is saved until the form is submitted.

### Edge Case 3 — Concurrent Edit by Two Admins

**Scenario:** Admin A and Admin B both open the edit form for the same user at the same time. Admin A saves first. Admin B then saves.

**System Behavior:** Last write wins. Admin B's save overwrites Admin A's changes for any fields that both admins modified. If they modified different fields, Admin B's save includes Admin A's changes for the fields Admin B didn't modify (since Admin B's form was pre-populated before Admin A's save) — this means Admin A's changes to fields Admin B also edited are lost.

**User Experience:** Neither admin sees a conflict error. Both saves succeed. The final state reflects Admin B's submission (the last write). This is an accepted prototype limitation — conflict detection can be added in a future iteration.

### Edge Case 4 — Email Changed to Same Value with Different Case

**Scenario:** User's current email is "jane@example.com". Admin opens edit and changes email to "Jane@Example.com" (different case but same normalized value).

**System Behavior:** After normalization (lowercase), the new email is "jane@example.com" — identical to the current email. The system treats this as unchanged (self-exclusion applies). No email change confirmation is presented. Save proceeds as a no-op for the email field.

**User Experience:** Admin submits without seeing the email confirmation dialog. The email remains "jane@example.com" in the profile (lowercase normalized form).

### Edge Case 5 — Phone Field Cleared

**Scenario:** Admin clears the phone field (previously had a value) to remove the user's phone number.

**System Behavior:** Phone is optional. An empty phone field is valid. The system saves the empty value, replacing the previous phone number.

**User Experience:** Save succeeds. The profile view now shows "No phone number" for this user.

---

## Accessibility Notes

- **Focus management:** When the edit form loads, focus is placed on the first name field. After a successful save, focus moves to the success confirmation on the profile view. After a validation error, focus moves to the first field with an error. After a form-level error (system error, user deactivated), focus moves to the error banner. After dismissing the email change confirmation dialog (confirm or decline), focus returns to the email field or the form.
- **Screen reader announcements:** Validation errors are announced as they appear on blur and on submit. Form-level errors are announced when they appear. The email change confirmation dialog is announced when it opens ("Changing this user's email will affect their sign-in credentials. Continue?"). Success confirmation is announced after redirect to the profile view. Avatar preview changes and removal are announced ("Avatar preview updated" / "Avatar removed").
- **Keyboard interaction:** Tab moves through all form fields in order: first name, last name, email, phone, avatar upload, avatar remove action (if avatar exists), save action, cancel action. Enter submits the form from any text field. The email change confirmation dialog is keyboard-navigable (Tab between confirm and cancel, Enter to activate, Escape to cancel). Standard form keyboard patterns — no story-specific custom interactions.
- **Visual indicators:** Validation error state on fields must not depend on color alone — error text and a border or icon change accompany the color indicator. The save action's disabled state (during processing) is visually distinguishable without relying on color alone. Modified fields do not require a dirty-state visual indicator for prototype.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can open the edit form from an active user's profile, with all editable fields pre-populated with current values
- Admin can modify first name, last name, email, phone, and avatar fields
- Submitting valid changes saves the updates and redirects to the refreshed profile view with a success confirmation
- First name and last name are required, auto-trimmed, and accept only letters, spaces, hyphens, and apostrophes (1–100 characters)
- Email is required, auto-trimmed, normalized to lowercase, validated for format, and checked for uniqueness with self-exclusion
- Changing the email triggers a confirmation dialog before saving — admin must confirm to proceed
- Declining the email change confirmation returns to the edit form without saving
- Phone is optional and validates for digits, spaces, hyphens, plus sign, and parentheses (7–20 characters); clearing the phone field is valid
- Avatar accepts JPEG and PNG up to 2 MB; admin can replace or remove the current avatar
- Removing the avatar reverts to the default placeholder
- Submitting without changes is a no-op — admin returns to the profile view with no error
- Cancelling the edit discards all changes and returns to the profile view; if fields were modified, a confirmation dialog is shown before discarding
- Deactivated users cannot be edited — if the user is deactivated between form load and submit, the edit is rejected with "This user has been deactivated and can no longer be edited."
- Same validation rules and error messages as the creation story apply to all shared fields
- Email uniqueness uses self-exclusion — submitting the user's own unchanged email does not trigger a duplicate error
- Double-clicking save does not create duplicate saves
- All entered values are preserved after validation failures
- System error displays "Unable to save changes. Please try again." as a form-level banner

## Non-Functional Acceptance Criteria

- Edit form loads within 1 second (user-perceived, pre-populated with current values)
- Profile save completes within 2 seconds (user-perceived, from submit to profile view display)
- Email uniqueness check on blur completes within 1 second (user-perceived)
- Focus management follows accessibility notes — first name field on form load, first error field on validation failure
- Screen reader users can complete the entire edit flow using keyboard only

---

## Test Scenarios

### TS-01: Edit Name Fields (Happy Path)

**Precondition:** Active user "Jane Smith" with email "jane@example.com".

1. Admin opens edit form from Jane's profile
2. Admin changes last name to "Johnson"
3. Admin submits

**Expected Result:** No email confirmation (email unchanged). Save succeeds. Profile shows "Jane Johnson". Success confirmation displayed. Audit event recorded with field change (last name: "Smith" → "Johnson").

### TS-02: Edit Email with Confirmation

**Precondition:** Active user "Jane Johnson" with email "jane@example.com". No other user has "jane.johnson@example.com".

1. Admin opens edit form
2. Admin changes email to "jane.johnson@example.com"
3. Admin submits
4. System presents email change confirmation dialog
5. Admin confirms

**Expected Result:** Email uniqueness check passes. Save succeeds. Profile shows new email. User must now sign in with "jane.johnson@example.com".

### TS-03: Decline Email Change Confirmation

**Precondition:** Active user with current email. Admin has changed the email in the form.

1. Admin changes email and submits
2. Confirmation dialog appears
3. Admin declines

**Expected Result:** No changes saved. Edit form still displayed with all modifications intact (including the changed email). Admin can adjust and resubmit or cancel.

### TS-04: Edit Email — Duplicate Detected

**Precondition:** Active user "Jane" with email "jane@example.com". Another user exists with email "john@example.com".

1. Admin changes Jane's email to "john@example.com"
2. Admin submits
3. Confirmation dialog appears, admin confirms
4. Uniqueness check runs (self-exclusion: Jane excluded, John's record matched)

**Expected Result:** "A user with this email address already exists." inline below email field. No changes saved.

### TS-05: Replace Avatar

**Precondition:** Active user with an existing avatar. Admin has a valid 500 KB PNG file.

1. Admin opens edit form
2. Admin selects the new PNG file
3. Preview shows the new image
4. Admin submits

**Expected Result:** Save succeeds. Profile displays the new avatar. Previous avatar replaced.

### TS-06: Remove Avatar

**Precondition:** Active user with an existing avatar.

1. Admin opens edit form
2. Admin selects remove avatar action
3. Preview shows default placeholder
4. Admin submits

**Expected Result:** Save succeeds. Profile displays default avatar placeholder. "Avatar removed" announced for screen readers.

### TS-07: Clear Phone Field

**Precondition:** Active user with phone "+1 555-1234".

1. Admin opens edit form
2. Admin clears the phone field
3. Admin submits

**Expected Result:** Save succeeds. Profile shows "No phone number". Phone value removed from user record.

### TS-08: No Changes Submitted

**Precondition:** Active user "Jane Johnson".

1. Admin opens edit form
2. Admin submits without modifying any fields

**Expected Result:** No-op save. Admin redirected to profile view. No error. Profile unchanged.

### TS-09: Cancel Edit with Unsaved Changes

**Precondition:** Active user. Admin has modified the first name field.

1. Admin modifies first name
2. Admin selects cancel
3. Confirmation: "You have unsaved changes. Are you sure you want to discard them?"
4. Admin confirms cancellation

**Expected Result:** No changes saved. Admin returned to profile view with original data.

### TS-10: Cancel Edit without Changes

**Precondition:** Active user. Admin opens edit form but makes no changes.

1. Admin selects cancel

**Expected Result:** No confirmation dialog (no changes to discard). Admin returned to profile view immediately.

### TS-11: Missing Required Field

**Precondition:** Active user. Admin opens edit form.

1. Admin clears the first name field
2. Admin submits

**Expected Result:** "First name is required." inline below first name field. No changes saved. All other values preserved.

### TS-12: Invalid Avatar — Wrong Format

**Precondition:** Admin opens edit form. Has a .gif file.

1. Admin attempts to upload the .gif file

**Expected Result:** "Avatar must be a JPEG or PNG image." inline. File not retained. Current avatar (or placeholder) remains.

### TS-13: User Deactivated Between Load and Submit

**Precondition:** Admin loads edit form for active user "Jane". Another admin deactivates Jane before first admin submits.

1. Admin modifies name and submits

**Expected Result:** "This user has been deactivated and can no longer be edited." form-level banner. No changes saved. Admin returned to profile view showing deactivated state.

### TS-14: System Error During Save

**Precondition:** System encounters an error during save.

1. Admin modifies fields and submits
2. System fails during save

**Expected Result:** "Unable to save changes. Please try again." form-level banner. All values preserved. Save action re-enabled.

### TS-15: Email Case Normalization — Same Email Different Case

**Precondition:** User's current email is "jane@example.com".

1. Admin changes email to "Jane@Example.COM"
2. Admin submits

**Expected Result:** After normalization, email is "jane@example.com" (unchanged). No email confirmation dialog. Save proceeds. No uniqueness error.

### TS-16: On-Blur Email Uniqueness During Edit

**Precondition:** Active user "Jane". Another user has email "taken@example.com".

1. Admin changes email to "taken@example.com"
2. Admin tabs out of the email field

**Expected Result:** On-blur uniqueness check detects duplicate (self-exclusion applied — Jane excluded, other user matched). "A user with this email address already exists." displayed inline before form submission.

### TS-17: Double-Click Save Prevention

**Precondition:** Admin has valid changes in the edit form.

1. Admin clicks save twice rapidly

**Expected Result:** Only one save processed. Changes saved once. Admin redirected to profile view. No duplicate operation.

### TS-18: Invalid Phone Format

**Precondition:** Active user. Admin opens edit form.

1. Admin enters "abc123" in the phone field
2. Admin submits

**Expected Result:** "Enter a valid phone number." inline below phone field. No changes saved.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-02.1.01 | User records with profile fields must exist to edit | Yes — no profile to edit without user data |
| US-FND-02.1.02 | Email uniqueness enforcement with self-exclusion for edit operations | Yes — email changes must be validated for uniqueness |
| US-FND-02.1.03 | Profile view from which the edit is initiated | Yes — edit is accessed from the profile view |
| US-FND-02.1.06 | Deactivated-user prevention story blocks edits for deactivated users | No — edit functions without the prevention gate, but deactivated users should be blocked |

**Constraints:**

- Only Active users can be edited — deactivated users are locked (epic/feature decision)
- Email changes require confirmation before saving (story decision)
- Email uniqueness uses self-exclusion during edit (per the email uniqueness story)
- Password is not editable via this story — password changes are user-initiated via password reset (FE-FND-01.2)
- Last write wins for concurrent edits — no conflict detection in prototype scope (story decision)
- All field validation rules match the creation story exactly — same constraints, same error messages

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin edits a user's profile fields (first name, last name, email, phone, avatar) from the profile view. Main flow: admin opens edit form pre-populated with current values → modifies fields → submits → email change triggers confirmation dialog → validates with same rules as creation + email uniqueness with self-exclusion → saves → redirects to profile with success confirmation. 5 alternate flows (edit without email change, replace avatar, remove avatar, no-changes no-op, cancel edit with discard confirmation). 9 failure flows (missing required, invalid email, duplicate email, invalid name characters, invalid phone, invalid avatar format/size, email confirmation declined, user deactivated mid-edit, system error). 5 editable fields reusing creation definitions. 10 validation rules with on-blur/on-submit timing. 5 key decisions: save all at once, email change confirmation, avatar removal allowed, no-changes is no-op, last write wins for concurrent edits. 4 audit events (edit succeeded with field-level change tracking, duplicate email, user deactivated, validation error). 5 analytics events (edit initiated, submitted, succeeded, cancelled, email change confirmed). 5 edge cases (double-click, browser navigation, concurrent edit, email case normalization, phone cleared). 18 test scenarios. 16/16 quality checklist passed.
