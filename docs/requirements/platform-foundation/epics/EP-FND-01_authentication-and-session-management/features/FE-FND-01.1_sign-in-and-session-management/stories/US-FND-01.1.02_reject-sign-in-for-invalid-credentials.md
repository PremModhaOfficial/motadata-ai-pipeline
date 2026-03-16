# Story Title & Metadata

**Story ID:** US-FND-01.1.02
**Epic:** Authentication & Session Management (EP-FND-01)
**Feature:** Sign-In & Session Management (FE-FND-01.1)

**Story Type:** System-Automation
**Primary Actor:** System
**Secondary Actors (if any):** All Users (indirect — experience the rejection when submitting invalid credentials)

---

# User Story

As the **System**,
I want **to reject sign-in attempts when the provided email does not match any user account or the password is incorrect**,
So that **only users with valid credentials can obtain an authenticated session — while revealing no information about whether the email exists or which credential was wrong**.

**Success Definition:**
When a user submits invalid credentials (wrong email or wrong password), the system denies the sign-in, displays a generic error that does not reveal which credential was wrong, preserves the email for retry convenience, and clears the password for security. No session is issued. No information about account existence is leaked.

---

# Preconditions

- Sign-in page is displayed with email and password fields (established by the sign-in story)
- User has submitted the sign-in form with field-level validation passing (fields are not empty, email format is valid)
- Credential verification is about to execute

---

# Out of Scope / Not Covered

- Field-level validation (empty fields, invalid email format) — handled by the sign-in story; this story begins after field-level validation passes
- Deactivated user denial — handled by the deactivated user story; this story covers only credential mismatch (wrong email or wrong password)
- System errors during authentication — handled by the sign-in story's system error flow
- Account lockout after repeated failed attempts — not in PRD scope
- Successful sign-in — handled by the sign-in story; this story covers only the rejection path

---

# Functional Description

## Main Flow (Happy Path)

1. User submits sign-in with email and password (field-level validation has passed)
2. System attempts to verify the credentials
3. Credentials are invalid — either the email does not match any user account, or the email matches a user account but the password is incorrect
4. System rejects the sign-in — no session is issued, no access is granted
5. System displays the generic error message "Invalid email or password." as a form-level message on the sign-in page
6. System preserves the email field value and clears the password field
7. Sign-in action is re-enabled for retry

**End State:**
- No session is issued
- The user remains on the sign-in page with the generic error displayed
- The email field retains the entered value for retry convenience
- The password field is cleared — user must re-enter the password
- The user can retry with corrected credentials, or navigate to "Forgot password?"
- No information is revealed about whether the email exists in the system or which credential was wrong

---

## Alternate Flows (Valid Variations)

No alternate flows. Both credential failure cases — email not found and incorrect password — produce identical system behavior and identical user experience. This is by design (epic-level security decision to prevent account enumeration). There is no functional variation between the two cases from the user's perspective.

---

## Failure & Recovery Flows

No failure flows specific to this story. System errors during credential verification are handled by the sign-in story's system error flow (form-level banner "Unable to sign in. Please try again."). This story defines only the credential rejection behavior for valid system operation.

---

## Field Definitions

No new fields introduced by this story. The sign-in form (email field, password field) is defined by the sign-in story. This story defines the system's response when credential verification fails within that form.

---

## Validation Rules

No validation rules in this story. Field-level validation (required fields, email format) is defined in the sign-in story and executes before credential verification. The credential rejection described in this story is not a validation rule — it is the system's response to a failed credential verification, displayed as a form-level message.

---

## Limits & Thresholds

No system-level limits apply to this story. Account lockout after repeated failed attempts is out of PRD scope. There is no rate limiting on sign-in attempts in prototype scope. Users can retry indefinitely.

---

### State Transitions (If Applicable)

Not applicable — no state change occurs. The user remains unauthenticated. No session is issued. The system state before and after credential rejection is identical.

---

## Notifications

No notifications in this story. Failed sign-in attempts do not trigger any notification to the user or to administrators.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Sign-in failed (invalid credentials) | System rejects sign-in due to credential mismatch (Main Flow step 4) | Email address attempted, timestamp, failure reason category ("invalid credentials" — not specifying whether email or password was wrong) | Email attempted may not correspond to an actual user — it is an input value, not necessarily a verified identity. Must NOT capture which credential was wrong (email vs. password) — same security principle as the generic error message. |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Sign-in failed | System rejects sign-in due to invalid credentials (Main Flow step 4) | Authentication failure — users are unable to sign in, indicating forgotten passwords, typos, or unauthorized access attempts | Sign-in failure rate, login funnel drop-off, forgot-password funnel entry correlation |

---

## Data Lifecycle

No PII or sensitive data created by this story. The audit event captures the attempted email address, which may or may not correspond to an actual user — its lifecycle is governed by the platform's audit retention policy, not by this story. No session data is created (sign-in was rejected).

---

## Edge Cases & Handling

### Edge Case 1 — Multiple Consecutive Failed Attempts

**Scenario:** User submits incorrect credentials multiple times in succession (e.g., 5, 10, or more attempts).

**System Behavior:** Each attempt is independently evaluated. The same generic error is displayed every time. No lockout, no escalating delay, no CAPTCHA, no warning about number of attempts. Each failed attempt generates an audit event.

**User Experience:** The user sees "Invalid email or password." on every failed attempt with no change in behavior. They can continue retrying or navigate to "Forgot password?" at any point. There is no indication of how many attempts have been made.

### Edge Case 2 — Retry After Failure with Corrected Credentials

**Scenario:** User fails to sign in, then re-enters the correct password (email was preserved) and submits again.

**System Behavior:** The new submission is processed as a fresh sign-in attempt. If credentials are now valid and the account is active, the sign-in story's happy path applies — session is issued, user enters the platform.

**User Experience:** Seamless transition from failure to success. The generic error disappears when the new submission is processed. The user enters the platform normally. No residual indication of the prior failure.

### Edge Case 3 — Email Case and Whitespace in Failed Attempt

**Scenario:** User enters " Admin@Example.COM " (mixed case, leading/trailing spaces) with an incorrect password.

**System Behavior:** Email is normalized (trimmed, lowercased to "admin@example.com") per the sign-in story's field behavior before credential verification. The normalized email is used for the verification attempt. The preserved email in the field after failure shows the original input as entered by the user (normalization is applied internally, not to the display value).

**User Experience:** The user sees their original input preserved in the email field. If they correct the password and resubmit, normalization is applied again and the sign-in succeeds (assuming credentials are valid).

---

## Accessibility Notes

- **Focus management:** After credential rejection, focus moves to the form-level error message "Invalid email or password." The email field retains its value. The password field is cleared and ready for input.
- **Screen reader announcements:** The generic error message is announced when it appears. No additional context is announced about which credential was wrong (consistent with the security principle).
- **Keyboard interaction:** After the error is displayed, Tab moves to the email field (which retains its value), then to the password field (which is empty and ready for input), then to the sign-in action. Standard form keyboard patterns — no story-specific interactions.
- **Visual indicators:** The form-level error must not depend on color alone — error text with an icon or border change must accompany any color indicator.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- When a user submits sign-in with an email that does not match any user account, the system displays "Invalid email or password." — no indication that the email was not found
- When a user submits sign-in with an email that matches a user account but an incorrect password, the system displays the same "Invalid email or password." — no indication that the password was wrong
- The error message is identical for both cases — wrong email and wrong password produce indistinguishable responses
- No session is issued when credentials are invalid
- The email field retains its value after credential rejection
- The password field is cleared after credential rejection
- The sign-in action is re-enabled after credential rejection, allowing retry
- The user can navigate to "Forgot password?" after credential rejection
- Multiple consecutive failed attempts each display the same generic error with no lockout or escalation
- An audit event is recorded for each failed sign-in attempt, capturing the attempted email and timestamp but NOT which credential was wrong
- Correcting credentials and resubmitting transitions to the sign-in story's successful flow seamlessly

## Non-Functional Acceptance Criteria

- Credential rejection response time is indistinguishable between "email not found" and "wrong password" cases — no timing-based information leakage
- The error message is displayed within 2 seconds of submission (user-perceived)
- Screen reader users receive the error announcement and can retry using keyboard only

---

## Test Scenarios

### TS-01: Wrong Email — User Does Not Exist

**Precondition:** No user account exists with email "nonexistent@example.com". User is on the sign-in page.

1. User enters "nonexistent@example.com" in the email field
2. User enters any password
3. User submits

**Expected Result:** Form-level error "Invalid email or password." displayed. Email "nonexistent@example.com" preserved in the field. Password cleared. No session issued. Audit event recorded.

### TS-02: Wrong Password — User Exists

**Precondition:** User account exists with email "agent@example.com" and a known password. User is on the sign-in page.

1. User enters "agent@example.com" in the email field
2. User enters an incorrect password
3. User submits

**Expected Result:** Form-level error "Invalid email or password." displayed. Email "agent@example.com" preserved. Password cleared. No session issued. Audit event recorded. Error is identical to TS-01 — no distinguishable difference.

### TS-03: Indistinguishable Responses

**Precondition:** User account exists with email "agent@example.com".

1. Observer submits sign-in with "nonexistent@example.com" and any password — notes the error message and response behavior
2. Observer submits sign-in with "agent@example.com" and a wrong password — notes the error message and response behavior

**Expected Result:** Both attempts produce identical error messages, identical field behavior (email preserved, password cleared), and no distinguishable timing difference. An observer cannot determine which case occurred.

### TS-04: Retry After Failure with Correct Credentials

**Precondition:** User account exists with email "agent@example.com" and a known correct password. User has just failed a sign-in attempt.

1. Error "Invalid email or password." is displayed. Email "agent@example.com" is preserved.
2. User enters the correct password in the (now empty) password field
3. User submits

**Expected Result:** Sign-in succeeds. Session issued. User enters the platform. Error message disappears. Seamless transition from failure to success.

### TS-05: Multiple Consecutive Failures

**Precondition:** User is on the sign-in page.

1. User submits incorrect credentials — error displayed
2. User submits incorrect credentials again — same error displayed
3. User submits incorrect credentials a third time — same error displayed
4. (Repeat as many times as desired)

**Expected Result:** Every attempt produces the same "Invalid email or password." error. No lockout, no delay, no CAPTCHA, no escalation. Each attempt generates a separate audit event. User can retry indefinitely.

### TS-06: Navigate to Forgot Password After Failure

**Precondition:** User has just received "Invalid email or password." error.

1. User clicks the "Forgot password?" link on the sign-in page

**Expected Result:** User navigates to the password reset flow (FE-FND-01.2). Sign-in page error state does not interfere with navigation.

### TS-07: Email Case Normalization in Failed Attempt

**Precondition:** User account exists with email "admin@example.com". User is on the sign-in page.

1. User enters "Admin@Example.COM" in the email field
2. User enters an incorrect password
3. User submits

**Expected Result:** Email is normalized to "admin@example.com" internally for credential verification. Error "Invalid email or password." displayed (password was wrong). Original input "Admin@Example.COM" preserved in the email field for user reference.

### TS-08: Focus Management After Rejection

**Precondition:** User is on the sign-in page using a screen reader.

1. User enters email and password
2. User submits with incorrect credentials

**Expected Result:** Focus moves to the form-level error message. Screen reader announces "Invalid email or password." Email field retains value. Password field is empty. User can Tab to the password field to retry.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-01.1.01 | Sign-in page with email field, password field, and form structure must exist — this story defines the rejection behavior within that form | Yes — cannot reject a sign-in without the sign-in form |
| EP-FND-02 (User Management) | User records with email and securely stored password must exist for credential verification | Yes — credential verification requires user data |

**Constraints:**

- Generic error message is mandatory — system must NEVER reveal whether the email exists or whether the password was wrong (epic-level security decision)
- No account lockout in prototype scope — repeated failures have no escalating consequences (PRD out of scope)
- Credential rejection response time must not leak information — both cases (email not found, wrong password) must respond in indistinguishable time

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. System-automation story: system rejects sign-in when credentials are invalid (wrong email or wrong password) with a generic error that reveals no information about which credential was wrong. Main flow: user submits credentials → credential verification fails → generic error "Invalid email or password." displayed → email preserved, password cleared → user can retry or use forgot password. No alternate flows (both failure cases produce identical behavior by security design). No failure flows specific to this story (system errors handled by sign-in story). No fields or validation rules (form defined by sign-in story). No state transition (user remains unauthenticated). 1 audit event (sign-in failed — must not capture which credential was wrong), 1 analytics event (sign-in failed). No PII created. 3 edge cases (multiple consecutive failures, retry with corrected credentials, email normalization). Non-functional: response time must be indistinguishable between email-not-found and wrong-password cases. 8 test scenarios including indistinguishability verification. 16/16 quality checklist passed.
