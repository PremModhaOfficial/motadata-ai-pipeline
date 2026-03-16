# Story Title & Metadata

**Story ID:** US-FND-02.1.01
**Epic:** User Management (EP-FND-02)
**Feature:** User CRUD & Profile (FE-FND-02.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (validates input, enforces email uniqueness, creates user record, triggers welcome email)

---

# User Story

As a **Platform Admin**,
I want **to create a new user account with profile details, an initial password, and at least one role assignment**,
So that **the new user exists as a functional identity on the platform — able to sign in, access capabilities according to their assigned role(s), and be referenced by downstream modules (incidents, assets, groups)**.

**Success Definition:**
The admin provides the required profile information and role selection, the system creates an Active user with a unique email, and the admin sees the new user's profile — confirming the user is ready to sign in and participate on the platform.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to create users
- At least one active role exists in the system (seed roles — Admin, Agent, End-User — established via EP-FND-03)
- Email infrastructure is available for welcome email delivery (non-blocking — creation succeeds without it)

---

# Out of Scope / Not Covered

- Email uniqueness enforcement behavior (duplicate detection, error characteristics) — specified in the email uniqueness story; this story triggers the check and handles the result
- Role and group assignment changes after creation — handled by the role and group assignment feature (FE-FND-02.2); this story handles only initial role selection at creation time
- Welcome email template content, rendering, and delivery mechanics — handled by email infrastructure (EP-FND-06); this story triggers the notification request
- Location and department assignment — handled by organizational structure (EP-FND-05, FE-FND-05.3); not part of user creation

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin navigates to create a new user
2. System displays the user creation form with required fields (first name, last name, email, password, confirm password, role selection) and optional fields (phone, avatar upload)
3. Admin enters the user's first name and last name
4. Admin enters the user's email address
5. Admin enters an initial password and confirms it in the confirmation field
6. Admin selects at least one role from the list of available active roles
7. Admin optionally enters a phone number
8. Admin optionally uploads an avatar image
9. Admin submits the creation request
10. System validates all fields: required presence, format, length, password requirements, password confirmation match
11. System checks email uniqueness across all users (active and deactivated) — per the email uniqueness story
12. All validations pass — system creates the user record with Active status
13. System triggers a welcome email notification with the new user's profile data (fire-and-forget — creation is already complete regardless of email delivery)
14. System redirects the admin to the new user's profile page with a success confirmation indicating the user was created

**End State:**
- A new user record exists with Active status, the provided profile details, a securely stored password, and at least one role assigned
- The admin is viewing the new user's profile and can proceed to assign groups (via the role and group assignment feature) or return to the directory
- A welcome email notification has been triggered (delivery is asynchronous and non-blocking)
- The new user can sign in with their email and initial password

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Minimal Creation (Required Fields Only)

**Trigger Condition:**
- Admin provides only required fields — no phone, no avatar

**Flow:**
1. Admin enters first name, last name, email, password, confirm password
2. Admin selects at least one role
3. Admin leaves phone empty and does not upload an avatar
4. Admin submits
5. Flow continues from Main Flow step 10

**End State:**
- User created with Active status. Phone is empty, avatar displays a default placeholder (initials or generic icon). All other behavior identical to Main Flow.

### Alternate Flow B — Multiple Roles Selected

**Trigger Condition:**
- Admin selects more than one role for the new user

**Flow:**
1. Admin fills in all required profile fields
2. Admin selects two or more roles from the available active roles (e.g., Agent + a custom role)
3. Admin submits
4. Flow continues from Main Flow step 10

**End State:**
- User created with all selected roles assigned. The user's effective permissions are the union of all assigned roles (resolved by permission resolution in EP-FND-03). Profile page reflects all assigned roles.

### Alternate Flow C — Avatar Uploaded

**Trigger Condition:**
- Admin uploads an avatar image during creation

**Flow:**
1. Admin fills in required fields and selects role(s)
2. Admin selects an avatar image file (JPEG or PNG, up to 2 MB)
3. System shows a preview of the selected image
4. Admin submits
5. Flow continues from Main Flow step 10

**End State:**
- User created with the uploaded avatar displayed in their profile. Avatar replaces the default placeholder.

---

## Failure & Recovery Flows

### Failure Scenario — Missing Required Fields

**Trigger Condition:**
- Admin submits the form with one or more required fields empty (first name, last name, email, password, confirm password, or role selection)

**System Behavior (Functional):**
- System rejects the submission without creating any record
- All previously entered values are preserved (except password fields, which are preserved for missing-field errors)

**User Experience (User-Facing):**
- Message (per empty field):
  - First name empty: "First name is required."
  - Last name empty: "Last name is required."
  - Email empty: "Email is required."
  - Password empty: "Password is required."
  - Confirm password empty: "Please confirm the password."
  - No role selected: "Select at least one role."
- Displayed inline below the respective field(s)

**Recovery / Retry Behavior:**
- Admin fills in the missing field(s) and submits again
- No limit on retry attempts

### Failure Scenario — Invalid Email Format

**Trigger Condition:**
- Admin enters text in the email field that does not match a valid email format

**System Behavior (Functional):**
- System rejects the submission without contacting the uniqueness check
- The entered email value is preserved

**User Experience (User-Facing):**
- Message: "Enter a valid email address."
- Displayed inline below the email field

**Recovery / Retry Behavior:**
- Admin corrects the email format and submits again

### Failure Scenario — Duplicate Email

**Trigger Condition:**
- Admin submits an email address that already belongs to an existing user (active or deactivated)

**System Behavior (Functional):**
- System rejects the creation — no user record is created
- All entered values are preserved (passwords cleared for security)

**User Experience (User-Facing):**
- Message: "A user with this email address already exists."
- Displayed inline below the email field

**Recovery / Retry Behavior:**
- Admin enters a different email address and submits again
- Alternatively, admin can search the user directory to locate the existing user

### Failure Scenario — Password Does Not Meet Requirements

**Trigger Condition:**
- Admin enters a password that does not meet the minimum requirements (fewer than 8 characters, or missing uppercase letter, lowercase letter, or digit)

**System Behavior (Functional):**
- System rejects the submission without creating any record
- All entered values are preserved except password fields (both cleared)

**User Experience (User-Facing):**
- Message: "Password must be at least 8 characters and include an uppercase letter, a lowercase letter, and a digit."
- Displayed inline below the password field

**Recovery / Retry Behavior:**
- Admin enters a compliant password in both password fields and submits again

### Failure Scenario — Password Confirmation Mismatch

**Trigger Condition:**
- Admin enters different values in the password and confirm password fields

**System Behavior (Functional):**
- System rejects the submission without creating any record
- All entered values are preserved except both password fields (cleared)

**User Experience (User-Facing):**
- Message: "Passwords do not match."
- Displayed inline below the confirm password field

**Recovery / Retry Behavior:**
- Admin re-enters matching passwords and submits again

### Failure Scenario — Invalid Avatar File

**Trigger Condition:**
- Admin uploads a file that is not JPEG or PNG format, or exceeds 2 MB

**System Behavior (Functional):**
- System rejects the file upload immediately (before form submission)
- The invalid file is not retained — the avatar field returns to its empty/default state
- All other form fields are preserved

**User Experience (User-Facing):**
- Message (wrong format): "Avatar must be a JPEG or PNG image."
- Message (too large): "Avatar must be 2 MB or smaller."
- Displayed inline below the avatar upload area

**Recovery / Retry Behavior:**
- Admin selects a valid image file, or proceeds without an avatar

### Failure Scenario — System Error During Creation

**Trigger Condition:**
- System encounters an unexpected error while creating the user record (e.g., service unavailable, internal error)

**System Behavior (Functional):**
- No user record is created
- No welcome email is triggered

**User Experience (User-Facing):**
- Message: "Unable to create user. Please try again."
- Displayed as a form-level banner above the creation form
- All entered values are preserved except password fields (cleared for security)

**Recovery / Retry Behavior:**
- Admin re-enters passwords and submits again
- If the problem persists, admin should contact system support

### Failure Scenario — Welcome Email Delivery Fails

**Trigger Condition:**
- User creation succeeds, but the welcome email notification fails to send (SMTP unavailable, email infrastructure not configured)

**System Behavior (Functional):**
- User creation is already complete — the user record is not affected
- The welcome email failure is logged but does not produce a user-facing error

**User Experience (User-Facing):**
- Admin sees the success confirmation and the new user's profile (identical to the happy path)
- No error is displayed — the admin communicates the initial password out-of-band regardless
- If email infrastructure is not configured, the admin may notice no welcome email was received by the user, but this does not affect platform functionality

**Recovery / Retry Behavior:**
- No recovery needed — the user is fully created. Welcome email can be investigated separately by checking email infrastructure configuration.

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| First Name | Text | Yes | 1–100 characters | — | Letters, spaces, hyphens, apostrophes | Auto-trimmed. |
| Last Name | Text | Yes | 1–100 characters | — | Letters, spaces, hyphens, apostrophes | Auto-trimmed. |
| Email | Email | Yes | Max 254 characters | — | RFC 5322 email format | Auto-trimmed. Normalized to lowercase before validation and storage. |
| Password | Text | Yes | 8–128 characters | — | Any characters | Masked input by default. Show/hide toggle available. Not trimmed, not normalized — exact value as entered. Cleared on system error and duplicate email error. |
| Confirm Password | Text | Yes | — | — | Any characters | Masked input by default. Show/hide toggle matches password field. Cleared whenever password field is cleared. Not stored — used only for client-side match validation. |
| Phone | Text | No | 7–20 characters | Empty | Digits, spaces, hyphens, plus sign, parentheses | Auto-trimmed. |
| Avatar | File | No | Max 2 MB file size | Default placeholder (initials-based or generic icon) | JPEG (.jpg, .jpeg) and PNG (.png) formats only | Preview displayed after file selection. Cleared if file is invalid. |
| Role(s) | Selection | Yes (min 1) | — | No default selection | — | Multi-select from available active roles. At least one role must be selected. Deactivated roles are not displayed in the selection list. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | First Name | Field is empty | First name is required. | Inline below first name field |
| V-02 | Last Name | Field is empty | Last name is required. | Inline below last name field |
| V-03 | Email | Field is empty | Email is required. | Inline below email field |
| V-04 | Email | Value does not match a valid email format | Enter a valid email address. | Inline below email field |
| V-05 | Email | Email already exists in the system (active or deactivated user) | A user with this email address already exists. | Inline below email field |
| V-06 | Password | Field is empty | Password is required. | Inline below password field |
| V-07 | Password | Fewer than 8 characters, or missing an uppercase letter, a lowercase letter, or a digit | Password must be at least 8 characters and include an uppercase letter, a lowercase letter, and a digit. | Inline below password field |
| V-08 | Confirm Password | Field is empty | Please confirm the password. | Inline below confirm password field |
| V-09 | Confirm Password | Value does not match the password field | Passwords do not match. | Inline below confirm password field |
| V-10 | Phone | Value is outside 7–20 characters or contains characters other than digits, spaces, hyphens, plus sign, or parentheses | Enter a valid phone number. | Inline below phone field |
| V-11 | Avatar | File is not JPEG or PNG format | Avatar must be a JPEG or PNG image. | Inline below avatar upload area |
| V-12 | Avatar | File exceeds 2 MB | Avatar must be 2 MB or smaller. | Inline below avatar upload area |
| V-13 | Role(s) | No role selected | Select at least one role. | Inline below role selection |
| V-14 | First Name | Contains characters other than letters, spaces, hyphens, or apostrophes | First name can only contain letters, spaces, hyphens, and apostrophes. | Inline below first name field |
| V-15 | Last Name | Contains characters other than letters, spaces, hyphens, or apostrophes | Last name can only contain letters, spaces, hyphens, and apostrophes. | Inline below last name field |

### Validation Timing

- **On blur (client-side):** V-01 (first name required), V-02 (last name required), V-03 (email required), V-04 (email format), V-06 (password required), V-07 (password requirements), V-08 (confirm password required), V-09 (password match), V-10 (phone format), V-13 (role required), V-14 (first name characters), V-15 (last name characters)
- **On blur (server-side):** V-05 (email uniqueness)
- **On file selection (client-side):** V-11 (avatar format), V-12 (avatar size)
- **On submit:** All rules (V-01 through V-15) execute as a final gate

---

## Limits & Thresholds

No system-level limits apply to this story. User creation is restricted to authenticated Platform Admins — no public-facing surface. No rate limiting for prototype scope.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| No user record | Active | Admin submits valid creation form and system creates the user | Admin sees success confirmation and is redirected to the new user's profile page |

---

## Notifications

**Content Ownership:**
- **Owner:** Product (content) / UX Writing (copy refinement)
- Welcome email template is managed via email infrastructure (EP-FND-06). This story defines the trigger and required data; the template content is owned by the email template management feature.

### Notification 1: Welcome Email

- **Channel:** Email
- **Trigger:** Successful user creation (Main Flow step 13)
- **Recipient:** The newly created user (at their email address)
- **Purpose:** Inform the new user that their account has been created and they can sign in to the platform

---

### Plain Text Content

```
Welcome to {{account.name}}!

Hi {{user.firstName}},

Your account has been created on {{account.name}}. You can now sign in to the platform.

Your sign-in email: {{user.email}}

Your administrator will provide your initial password. If you need to reset your password, use the "Forgot password?" link on the sign-in page.

Sign in at: {{platform.signInUrl}}

— The {{account.name}} Team
```

---

### HTML Content

- Heading: "Welcome to {{account.name}}!" with account branding (logo and primary color)
- Greeting: personalized with user's first name
- Body paragraph: account creation confirmation and sign-in instructions
- Highlighted field: user's sign-in email address
- Note: administrator provides initial password; password reset available via sign-in page
- Call-to-action: link to the platform sign-in page
- Footer: account name, branding

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| User created | Admin submits valid creation form and user record is created (Main Flow step 12) | Actor (admin who created the user), new user identity, assigned role(s), timestamp | Email protected (organizational identity — logged for attribution) |
| User creation failed — duplicate email | Email uniqueness check fails (duplicate email failure flow) | Actor (admin who attempted creation), attempted email, reason (duplicate), timestamp | Attempted email protected |
| User creation failed — validation error | Form submission rejected due to validation failure | Actor (admin), reason (which validations failed), timestamp | No PII in validation failure events — field values not captured |
| User creation failed — system error | System error during user record creation | Actor (admin), error context (system error), timestamp | No PII — error context does not include user input |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| User creation form viewed | Admin navigates to the create user form (Main Flow step 1) | Admin engagement with user management — measures how often admins initiate user creation | User management adoption, creation funnel entry |
| User creation submitted | Admin submits the creation form (Main Flow step 9) | Creation attempt — tracks submission volume vs. completion | Creation funnel, submission-to-success rate |
| User creation succeeded | User record created successfully (Main Flow step 12) | Successful user provisioning — platform growth signal | Total users created, creation success rate, users per admin, role distribution at creation |
| User creation failed | Validation or system error prevents creation | Creation friction — identifies common blockers (duplicate emails, password issues) | Creation failure rate, failure reason breakdown |

---

## Data Lifecycle

| Data Element | PII | Retention | Deletion Trigger | Compliance Basis |
|---|---|---|---|---|
| First Name | Yes | Retained while user record exists (including deactivated state — INV-2 soft-delete) | Right-to-erasure request (anonymize, do not hard-delete — maintain referential integrity) | GDPR Art. 5 (purpose limitation), Art. 17 (right to erasure) |
| Last Name | Yes | Same as First Name | Same as First Name | Same as First Name |
| Email | Yes | Same as First Name | Same as First Name (anonymize email to break identity link while preserving uniqueness constraint) | GDPR Art. 5, Art. 17 |
| Phone | Yes | Same as First Name | Same as First Name (clear field value) | GDPR Art. 5, Art. 17 |
| Avatar | Yes (likeness) | Same as First Name | Same as First Name (replace with default placeholder) | GDPR Art. 5, Art. 17 |
| Password | Yes (credential) | Retained while user record exists. Stored securely (never plaintext). | User password change (replaced) or right-to-erasure (cleared) | GDPR Art. 5, Art. 32 (security of processing) |

Confirm Password field is not stored — used only for client-side match validation during creation.

---

## Edge Cases & Handling

### Edge Case 1 — Double-Click on Submit

**Scenario:** Admin clicks the submit action twice in rapid succession, potentially triggering duplicate user creation attempts.

**System Behavior:** The submit action is disabled after the first click to prevent duplicate processing. Only one creation attempt is processed.

**User Experience:** The submit action becomes non-interactive after the first click and shows a processing indicator. If creation succeeds, admin is redirected to the new user's profile. If it fails, the submit action is re-enabled and the error is displayed.

### Edge Case 2 — Email Uniqueness Race Condition

**Scenario:** Two admins simultaneously attempt to create users with the same email address. The on-blur uniqueness check passes for both because neither record exists yet.

**System Behavior:** The system enforces email uniqueness at record creation time (not only at the blur check). The first submission that completes creation succeeds. The second submission receives the duplicate email error.

**User Experience:** The second admin sees "A user with this email address already exists." after submitting, even though the on-blur check passed. The admin enters a different email and resubmits.

### Edge Case 3 — Role Deactivated Between Form Load and Submit

**Scenario:** Admin loads the creation form, selects a role, but between form load and submission an administrator deactivates that role.

**System Behavior:** The system validates that all selected roles are still active at submission time. If a selected role has been deactivated, submission is rejected.

**User Experience:** Message: "One or more selected roles are no longer available. Please update your selection." displayed as a form-level banner. The role selection is refreshed to show only currently active roles. All other form values are preserved.

### Edge Case 4 — Browser Navigation Away from Unsaved Form

**Scenario:** Admin has partially filled the creation form and navigates away (browser back, closes tab, clicks a navigation link).

**System Behavior:** The system prompts the admin with a confirmation to prevent accidental loss of entered data.

**User Experience:** Browser-standard confirmation dialog: "You have unsaved changes. Are you sure you want to leave?" Admin can stay and continue editing, or leave and lose the entered data. No data is saved until the form is submitted.

---

## Accessibility Notes

- **Focus management:** When the creation form loads, focus is placed on the first name field. After a successful creation, focus moves to the success confirmation on the new user's profile page. After a validation error, focus moves to the first field with an error. After a form-level error (system error, role deactivation), focus moves to the error banner.
- **Screen reader announcements:** Validation errors are announced as they appear on blur and on submit (inline errors). Form-level errors (system error banner) are announced when they appear. Success confirmation is announced after redirect to the profile page. Avatar preview change is announced ("Avatar preview updated" / "Avatar removed"). The processing state after submit is announced ("Creating user...").
- **Keyboard interaction:** Tab moves through all form fields in order: first name, last name, email, password, show/hide toggle, confirm password, show/hide toggle, phone, avatar upload, role selection, submit action. Enter submits the form from any text field. Role multi-select supports keyboard navigation (arrow keys to browse, space to toggle selection). Avatar upload activates via Enter or Space. Standard form keyboard patterns — no story-specific custom interactions.
- **Visual indicators:** Validation error state on fields must not depend on color alone — error text and a border or icon change accompany the color indicator. Required fields are indicated by a visible marker (not color alone). The processing state of the submit action is visually distinguishable without relying on color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can access the user creation form and see all required and optional fields
- Submitting with valid required fields (first name, last name, email, password, confirm password, at least one role) creates a new user with Active status
- Newly created user appears with the provided profile details, assigned role(s), and Active status on their profile page
- Email is auto-trimmed and normalized to lowercase before validation and storage
- First name and last name are auto-trimmed before storage
- Phone is auto-trimmed before storage
- Email uniqueness is checked across all users (active and deactivated) — duplicate email is rejected with "A user with this email address already exists."
- Password must be at least 8 characters and include an uppercase letter, a lowercase letter, and a digit — non-compliant password is rejected with the requirements message
- Password confirmation must match the password field — mismatch is rejected with "Passwords do not match."
- At least one active role must be selected — no-role submission is rejected with "Select at least one role."
- Avatar upload accepts JPEG and PNG up to 2 MB — invalid format or oversized file is rejected with the appropriate message
- Phone field accepts digits, spaces, hyphens, plus sign, and parentheses (7–20 characters) — invalid input is rejected
- First name and last name accept letters, spaces, hyphens, and apostrophes (1–100 characters) — invalid characters are rejected
- After successful creation, admin is redirected to the new user's profile page with a success confirmation
- Welcome email is triggered on successful creation — creation succeeds regardless of email delivery outcome
- All previously entered values are preserved after a validation failure (except password fields, which are cleared on system error and duplicate email failure)
- Double-clicking submit does not create duplicate users
- Submitting with an empty required field displays the appropriate inline error message

## Non-Functional Acceptance Criteria

- Creation form loads within 1 second
- User creation completes within 3 seconds (user-perceived, from submit to profile page display)
- Email uniqueness check on blur completes within 1 second (user-perceived)
- Avatar preview displays within 1 second of file selection
- Focus management follows accessibility notes — first name field on form load, first error field on validation failure
- Screen reader users can complete the entire creation flow using keyboard only

---

## Test Scenarios

### TS-01: Successful Creation with All Fields (Happy Path)

**Precondition:** Platform Admin is signed in. Seed roles exist (Admin, Agent, End-User). No user exists with email "newagent@example.com".

1. Admin navigates to create user
2. Admin enters "Jane" in first name, "Smith" in last name
3. Admin enters "newagent@example.com" in email
4. Admin enters "SecurePass1" in password and confirm password
5. Admin enters "+1 (555) 123-4567" in phone
6. Admin selects "Agent" role
7. Admin submits

**Expected Result:** User "Jane Smith" created with Active status, Agent role, phone "+1 (555) 123-4567". Admin redirected to Jane Smith's profile page. Success confirmation displayed. Welcome email triggered. Audit event recorded for user creation.

### TS-02: Minimal Creation (Required Fields Only)

**Precondition:** Platform Admin is signed in. Seed roles exist.

1. Admin enters "John" in first name, "Doe" in last name
2. Admin enters "johndoe@example.com" in email
3. Admin enters "MyPass123" in password and confirm password
4. Admin selects "End-User" role
5. Admin leaves phone empty, does not upload avatar
6. Admin submits

**Expected Result:** User "John Doe" created with Active status, End-User role, empty phone, default avatar placeholder. Admin redirected to profile page.

### TS-03: Multiple Roles Selected

**Precondition:** Platform Admin is signed in. Roles "Agent" and a custom role "Senior Agent" exist and are active.

1. Admin fills in required profile fields
2. Admin selects both "Agent" and "Senior Agent" roles
3. Admin submits

**Expected Result:** User created with both roles assigned. Profile page shows both roles.

### TS-04: Avatar Upload

**Precondition:** Platform Admin is signed in. Admin has a valid JPEG file (500 KB).

1. Admin fills in required profile fields and selects a role
2. Admin uploads the JPEG avatar file
3. Preview of the avatar is displayed
4. Admin submits

**Expected Result:** User created with the uploaded avatar displayed on their profile page.

### TS-05: Email Normalization

**Precondition:** No user exists with email "admin@example.com".

1. Admin enters "  Admin@Example.COM  " in the email field (leading/trailing spaces, mixed case)
2. Admin fills in other required fields and submits

**Expected Result:** Email is trimmed and normalized to "admin@example.com". User created successfully with the normalized email.

### TS-06: Missing Required Fields

**Precondition:** Platform Admin is on the create user form.

1. Admin submits the form without entering any fields

**Expected Result:** Inline errors displayed for all required fields: "First name is required.", "Last name is required.", "Email is required.", "Password is required.", "Please confirm the password.", "Select at least one role." Focus moves to the first name field.

### TS-07: Duplicate Email — Active User

**Precondition:** An active user exists with email "existing@example.com".

1. Admin enters "existing@example.com" in the email field
2. Admin fills in other required fields and submits

**Expected Result:** Inline error "A user with this email address already exists." below the email field. No user created. Password fields cleared.

### TS-08: Duplicate Email — Deactivated User

**Precondition:** A deactivated user exists with email "deactivated@example.com".

1. Admin enters "deactivated@example.com" in the email field
2. Admin fills in other required fields and submits

**Expected Result:** Same inline error "A user with this email address already exists." — globally unique enforcement applies regardless of user status. No user created.

### TS-09: Password Does Not Meet Requirements

**Precondition:** Platform Admin is on the create user form.

1. Admin enters "short" in the password field (too short, no uppercase, no digit)
2. Admin enters "short" in confirm password
3. Admin fills in other required fields and submits

**Expected Result:** Inline error "Password must be at least 8 characters and include an uppercase letter, a lowercase letter, and a digit." below password field. Both password fields cleared.

### TS-10: Password Confirmation Mismatch

**Precondition:** Platform Admin is on the create user form.

1. Admin enters "SecurePass1" in password
2. Admin enters "DifferentPass2" in confirm password
3. Admin fills in other required fields and submits

**Expected Result:** Inline error "Passwords do not match." below confirm password field. Both password fields cleared.

### TS-11: Invalid Avatar — Wrong Format

**Precondition:** Platform Admin is on the create user form. Admin has a .gif file.

1. Admin attempts to upload the .gif file as avatar

**Expected Result:** Inline error "Avatar must be a JPEG or PNG image." below avatar area. File not retained. Other form fields unaffected.

### TS-12: Invalid Avatar — File Too Large

**Precondition:** Platform Admin is on the create user form. Admin has a 5 MB PNG file.

1. Admin attempts to upload the 5 MB file as avatar

**Expected Result:** Inline error "Avatar must be 2 MB or smaller." below avatar area. File not retained.

### TS-13: Invalid Email Format

**Precondition:** Platform Admin is on the create user form.

1. Admin enters "not-an-email" in the email field
2. Admin tabs out of the email field

**Expected Result:** Inline error "Enter a valid email address." appears on blur. No server-side check triggered.

### TS-14: Invalid Phone Format

**Precondition:** Platform Admin is on the create user form.

1. Admin enters "abc" in the phone field
2. Admin fills in other required fields and submits

**Expected Result:** Inline error "Enter a valid phone number." below phone field.

### TS-15: System Error During Creation

**Precondition:** System encounters an error during user record creation.

1. Admin fills in all required fields with valid values
2. Admin submits
3. System fails during record creation

**Expected Result:** Form-level banner "Unable to create user. Please try again." displayed. All values preserved except password fields (cleared). Submit action re-enabled. No user record created. No welcome email triggered.

### TS-16: On-Blur Email Uniqueness Check

**Precondition:** An active user exists with email "taken@example.com".

1. Admin enters "taken@example.com" in the email field
2. Admin tabs out of the email field

**Expected Result:** On-blur server-side check triggers. Inline error "A user with this email address already exists." appears before form submission.

### TS-17: Double-Click Prevention

**Precondition:** Platform Admin has filled in all required fields with valid values.

1. Admin clicks the submit action twice rapidly

**Expected Result:** Only one creation attempt is processed. One user is created. Admin is redirected to the profile page. No duplicate user.

### TS-18: Role Deactivated Between Form Load and Submit

**Precondition:** Admin loads the form. Role "Custom Role" is active and selected. Another admin deactivates "Custom Role" before submission.

1. Admin submits with the now-deactivated role selected

**Expected Result:** Form-level banner "One or more selected roles are no longer available. Please update your selection." Role selection refreshed. Other form values preserved.

### TS-19: Invalid First Name Characters

**Precondition:** Platform Admin is on the create user form.

1. Admin enters "Jane123" in the first name field
2. Admin tabs out

**Expected Result:** Inline error "First name can only contain letters, spaces, hyphens, and apostrophes." on blur.

### TS-20: Welcome Email Failure (Non-Blocking)

**Precondition:** Email infrastructure is not configured. Admin fills in valid creation fields.

1. Admin submits the creation form

**Expected Result:** User created successfully. Admin redirected to profile page with success confirmation. No error displayed about email. Welcome email was attempted but failed silently.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| EP-FND-03 (Role & Permission Management, FE-FND-03.0) | Seed roles (Admin, Agent, End-User) must exist for role selection | Yes — creation requires at least one available role |
| US-FND-02.1.02 | Email uniqueness enforcement story defines the system behavior for duplicate email detection | No — this story triggers the uniqueness check; the enforcement behavior is specified in the sibling story |
| EP-FND-06 (Email Infrastructure) | SMTP configuration and welcome email template for notification delivery | No — welcome email is fire-and-forget; creation succeeds without it |
| EP-FND-07 (Account & Branding) | Account name and branding data for welcome email personalization | No — welcome email can use defaults |

**Constraints:**

- Admin-provisioned users only — no self-registration or invitation flows (PRD constraint)
- Soft-delete only — user records are never hard-deleted (INV-2)
- Email uniqueness is global and permanent — includes deactivated users (INV-1 + INV-2)
- At least one role required at creation — no roleless users (epic decision)
- Admin sets initial password — communicated out-of-band (epic decision)
- Welcome email is non-blocking — creation succeeds regardless of email delivery (epic decision)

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin creates a new user with profile details, initial password, and role assignment. Main flow: admin provides first name, last name, email, password (with confirmation), selects role(s), optionally provides phone and avatar → system validates all inputs and checks email uniqueness → creates user with Active status → triggers welcome email (fire-and-forget) → redirects admin to new user's profile. 3 alternate flows (minimal creation, multiple roles, avatar upload). 8 failure flows (missing fields, invalid email, duplicate email, password requirements, password mismatch, invalid avatar format/size, system error, welcome email failure). 8 fields with detailed definitions (first name, last name, email, password, confirm password, phone, avatar, roles). 15 validation rules with timing (on blur client/server, on file selection, on submit). 1 state transition (no record → Active). 1 notification (welcome email with full plain text and HTML structure). 4 audit events (creation succeeded, duplicate email failure, validation failure, system error). 4 analytics events (form viewed, submitted, succeeded, failed). 6 PII data lifecycle entries (first name, last name, email, phone, avatar, password). 4 edge cases (double-click, email race condition, role deactivated between load and submit, browser navigation away). 20 test scenarios. 16/16 quality checklist passed.
