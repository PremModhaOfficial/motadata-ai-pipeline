# Story Title & Metadata

**Story ID:** US-FND-01.2.01
**Epic:** Authentication & Session Management (EP-FND-01)
**Feature:** Password Reset (FE-FND-01.2)

**Story Type:** User-Facing
**Primary Actor:** All Users (unauthenticated)
**Secondary Actors (if any):** None

---

# User Story

As an **unauthenticated user who cannot sign in**,
I want **to request a password reset link by providing my email address**,
So that **I can receive an email with a secure link to set a new password and recover access to my account — without needing to contact an administrator**.

**Success Definition:**
When a user submits their email on the reset request page, the system always shows the same confirmation message regardless of whether the email exists or is deactivated. For active accounts, a single-use time-limited reset token is generated and the password reset email is triggered. Prior tokens for the same user are invalidated. No information about email existence or account status is revealed.

---

# Preconditions

- The sign-in page is displayed with a "Forgot password?" link (established by the sign-in story)
- The user is unauthenticated — they cannot sign in (forgotten password, or navigated directly to the reset request page)

---

# Out of Scope / Not Covered

- Sending the password reset email — handled by the password reset email story; this story generates the token and triggers the send
- Token validation and new password entry — handled by the token validation story; this story generates the token, the validation story consumes it
- Token rejection (expired or used) — handled by the token rejection story
- Admin-initiated password reset — not in PRD scope
- Password change while authenticated — not in PRD scope

---

# Functional Description

## Main Flow (Happy Path)

1. User clicks "Forgot password?" on the sign-in page
2. System displays the password reset request page with account branding (logo, account name, primary color — same branding as the sign-in page) and an email field
3. User enters their email address
4. User submits the request
5. System normalizes the email (trims whitespace, converts to lowercase)
6. System looks up the email — the email matches an active user account
7. System invalidates any existing reset tokens for this user — only the new token will be valid
8. System generates a single-use reset token with a 1-hour expiry, associated with the user's account
9. System triggers the password reset email delivery (handed off to the password reset email story with the user's email address and the reset link containing the token)
10. System displays confirmation: "If an account exists with that email, a password reset link has been sent."
11. The confirmation page includes a link to return to the sign-in page

**End State:**
- The user sees the confirmation message — identical regardless of account status
- A reset token has been generated with a 1-hour expiry
- Any prior reset tokens for this user have been invalidated
- The password reset email has been triggered for delivery
- The user can return to the sign-in page or wait for the email
- An audit event records that a password reset was requested

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Unknown Email

**Trigger Condition:**
- The submitted email does not match any user account in the system

**Flow:**
1. User submits an email that does not match any user account
2. System normalizes the email and performs the lookup — no match found
3. System does NOT generate a token and does NOT trigger an email
4. System displays the same confirmation: "If an account exists with that email, a password reset link has been sent."

**End State:**
- The user sees the identical confirmation message — no indication that the email was not found
- No token generated, no email sent
- The user waits for an email that will never arrive — but the system has not revealed whether the email exists
- An audit event records the attempt with the reason "unknown email" (internal only — not user-facing)

### Alternate Flow B — Deactivated Account

**Trigger Condition:**
- The submitted email matches a user account that is in Deactivated status

**Flow:**
1. User submits an email that matches a deactivated user account
2. System normalizes the email, performs the lookup — match found, but account is deactivated
3. System does NOT generate a token and does NOT trigger an email
4. System displays the same confirmation: "If an account exists with that email, a password reset link has been sent."

**End State:**
- The user sees the identical confirmation message — no indication that the account is deactivated
- No token generated, no email sent
- Consistent with the deactivated user sign-in behavior — the system never reveals account status to unauthenticated users
- An audit event records the attempt with the reason "deactivated account" (internal only — not user-facing)

### Alternate Flow C — Multiple Reset Requests

**Trigger Condition:**
- The user requests a password reset, then requests another reset before using the first token

**Flow:**
1. User submits a reset request — token A is generated and email is triggered
2. User submits another reset request for the same email (before using token A)
3. System invalidates token A
4. System generates token B with a fresh 1-hour expiry
5. System triggers a new password reset email with token B
6. System displays the same confirmation message

**End State:**
- Token A is invalidated — clicking the link from the first email will be rejected (per the token rejection story)
- Token B is active — only the most recent email's link works
- The user should use the most recent email received
- Both reset requests generate separate audit events

---

## Failure & Recovery Flows

### Failure Scenario — System Error During Reset Request

**Trigger Condition:**
- System encounters a transient error during email lookup, token generation, or email trigger

**System Behavior (Functional):**
- No token is generated. No email is triggered. No prior tokens are invalidated.
- The system does not display the confirmation message — instead, it shows an error.

**User Experience (User-Facing):**
- Message: "Unable to process your request. Please try again."
- The user remains on the reset request page with the email field preserved
- The submit action is re-enabled for retry

**Recovery / Retry Behavior:**
- User retries the request. If the transient error has resolved, the request completes normally.
- No manual intervention required.

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Email | Email | Yes | Max 255 characters | Empty | Standard email characters (RFC 5322) | Auto-trimmed (leading/trailing whitespace removed). Normalized to lowercase for lookup. Original input preserved in field display after error. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Email | Field is empty on submission | "Email is required." | Inline below field |
| V-02 | Email | Value does not match email format (missing @, invalid domain structure) | "Enter a valid email address." | Inline below field |

### Validation Timing

- **On blur (client-side):** V-01 (required), V-02 (email format)
- **On submit:** All validation rules execute as a final gate

Note: There is no server-side email existence check — the system never reveals whether an email exists. Validation is limited to format checks.

---

## Limits & Thresholds

No system-level limits apply to this story. There is no rate limiting on reset requests in prototype scope. A user can request reset links indefinitely — each request invalidates prior tokens and generates a new one.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| No active reset token | Active reset token (1-hour expiry) | User requests password reset for an active account | User sees confirmation message; email is being delivered |
| Active reset token (prior) | Invalidated token | User requests a new password reset for the same account | Invisible — user sees the same confirmation. Prior token is silently invalidated. |

---

## Notifications

No notifications in this story. The password reset email is triggered by this story but owned and sent by the password reset email story (US-FND-01.2.04). This story generates the token and initiates the handoff — the email content, rendering, and delivery are defined in the email story.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Password reset requested (active account) | System generates a reset token for an active user account (Main Flow step 8) | Email address, timestamp, token generated (yes) | Email is an organizational identifier. Token value must NOT be captured in audit — it is a security-sensitive credential. |
| Password reset requested (no action taken) | System receives a reset request for an unknown email (Alternate Flow A) or deactivated account (Alternate Flow B) | Email address attempted, timestamp, reason ("unknown email" or "deactivated account") | The reason is recorded internally for security monitoring — not user-facing. The attempted email may not correspond to an actual user. |

Note: The audit event distinguishes between active account requests (token generated, email triggered) and no-action requests (unknown/deactivated — no token, no email). These are different security signals — repeated requests for unknown emails may indicate enumeration attempts, while requests for deactivated accounts may indicate a terminated employee trying to regain access.

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Password reset requested | User submits the reset request form (Main Flow step 4 — regardless of whether a token is generated) | Authentication recovery signal — a user cannot sign in and is attempting self-service recovery | Password reset request rate, reset-to-completion funnel (request → email opened → token used → password changed), correlation with sign-in failure events |

---

## Data Lifecycle

| Data Element | PII | Retention | Deletion Trigger | Compliance Basis |
|---|---|---|---|---|
| Reset token | No (system artifact, not user-provided data) | Valid for 1 hour from generation; invalidated on use, new request, or expiry | Expiry (1 hour), use (token consumed), or new request (prior token invalidated) | Security best practice — minimize the validity window of credential-equivalent artifacts |

Note: The reset token is transient — it exists only for the duration of the reset flow (max 1 hour). It is not PII but is security-sensitive. The user's email is already managed by EP-FND-02 (User Management) and is not newly created by this story.

---

## Edge Cases & Handling

### Edge Case 1 — Email Case and Whitespace Normalization

**Scenario:** User enters " Admin@Example.COM " (mixed case, leading/trailing spaces) on the reset request page.

**System Behavior:** Email is normalized (trimmed, lowercased to "admin@example.com") before lookup. The lookup uses the normalized value. If a match is found, the token is generated for the correct user.

**User Experience:** The user sees the standard confirmation message. The original input is preserved in the email field if the user needs to see what they entered. Normalization is applied internally, not to the display value.

### Edge Case 2 — Reset Request Page Accessed Directly

**Scenario:** User navigates directly to the reset request page (e.g., via a bookmarked URL) rather than clicking "Forgot password?" on the sign-in page.

**System Behavior:** The reset request page is accessible without requiring navigation from the sign-in page. No referrer check is performed. The page displays normally with branding and the email field.

**User Experience:** Identical to arriving via "Forgot password?". The user enters their email and submits normally.

### Edge Case 3 — Submit Reset Request Then Navigate Back to Sign-In

**Scenario:** User requests a password reset, sees the confirmation, then immediately navigates back to the sign-in page and signs in with their current (remembered) password.

**System Behavior:** The reset token remains valid for 1 hour. Signing in successfully does not invalidate the token. The user now has an active session AND a valid reset token. If the user later clicks the reset link, the token validation story handles it — the token is still valid.

**User Experience:** No conflict. The user signed in successfully and can continue working. The password reset email will still arrive (or has already arrived) — the user can ignore it.

### Edge Case 4 — Rapid Repeated Submissions

**Scenario:** User clicks the submit button multiple times in quick succession (e.g., double-click or impatient clicking).

**System Behavior:** Each submission is processed. The first generates a token and triggers an email. Subsequent submissions invalidate the prior token and generate a new one. The user may receive multiple emails — only the most recent link works.

**User Experience:** The user sees the confirmation message. They may receive multiple password reset emails. Only the link in the most recent email is valid. This is harmless but potentially confusing — the user should use the most recent email.

---

## Accessibility Notes

- **Focus management:** When the reset request page loads, focus moves to the email field — ready for input. After successful submission, focus moves to the confirmation message. After a validation error, focus moves to the first error message.
- **Screen reader announcements:** The confirmation message "If an account exists with that email, a password reset link has been sent." is announced when it appears. Validation error messages are announced inline. The system error message is announced as an alert.
- **Keyboard interaction:** Standard form keyboard patterns — Tab between email field and submit action, Enter to submit. "Return to sign-in" link is keyboard-accessible. No story-specific keyboard shortcuts.
- **Visual indicators:** Validation errors must not depend on color alone — error text with an icon or border change must accompany any color indicator. The confirmation message must be clearly visible and distinguishable from error states.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- User can access the reset request page via "Forgot password?" link on the sign-in page
- The reset request page displays account branding (logo, name, primary color) consistent with the sign-in page
- User submits their email address to request a password reset
- For an active user account: a single-use reset token with 1-hour expiry is generated, any prior tokens are invalidated, and the password reset email is triggered
- For an unknown email: no token is generated, no email is sent, the same confirmation message is displayed
- For a deactivated account: no token is generated, no email is sent, the same confirmation message is displayed
- The confirmation message "If an account exists with that email, a password reset link has been sent." is displayed in all cases — identical regardless of email existence or account status
- Email is normalized (trimmed, lowercased) before lookup
- The confirmation page includes a link to return to the sign-in page
- If the system encounters an error, the user sees "Unable to process your request. Please try again." and can retry
- A new reset request invalidates all prior reset tokens for the same user
- Audit events distinguish between active account requests and no-action requests (unknown/deactivated) — but the user-facing response is identical
- The email field validates for required and email format on blur and on submit

## Non-Functional Acceptance Criteria

- The confirmation message is displayed within 2 seconds of submission (user-perceived) — the email delivery happens asynchronously and does not delay the confirmation
- The reset request page is accessible via keyboard and screen reader
- Response timing is indistinguishable between active account, unknown email, and deactivated account — no timing-based information leakage

---

## Test Scenarios

### TS-01: Successful Reset Request — Active Account (Happy Path)

**Precondition:** Active user account exists with email "agent@example.com". User is on the sign-in page.

1. User clicks "Forgot password?"
2. Reset request page loads with branding and email field
3. User enters "agent@example.com"
4. User submits

**Expected Result:** Confirmation: "If an account exists with that email, a password reset link has been sent." Reset token generated with 1-hour expiry. Password reset email triggered. Audit event recorded. User can return to sign-in.

### TS-02: Unknown Email — Same Confirmation

**Precondition:** No user account exists with email "nobody@example.com".

1. User enters "nobody@example.com" on reset request page
2. User submits

**Expected Result:** Same confirmation message displayed. No token generated. No email sent. Audit event recorded with reason "unknown email." Response is indistinguishable from TS-01.

### TS-03: Deactivated Account — Same Confirmation

**Precondition:** Deactivated user account exists with email "former@example.com".

1. User enters "former@example.com" on reset request page
2. User submits

**Expected Result:** Same confirmation message displayed. No token generated. No email sent. Audit event recorded with reason "deactivated account." Response is indistinguishable from TS-01 and TS-02.

### TS-04: Indistinguishable Responses Across All Cases

**Precondition:** Active account "active@example.com", unknown "nobody@example.com", deactivated "former@example.com".

1. Submit reset for "active@example.com" — note response
2. Submit reset for "nobody@example.com" — note response
3. Submit reset for "former@example.com" — note response

**Expected Result:** All three produce identical user-facing behavior: same confirmation message, same timing, same page behavior. An observer cannot determine which case occurred.

### TS-05: Multiple Reset Requests — Prior Token Invalidated

**Precondition:** Active account "agent@example.com".

1. User submits reset request — Token A generated, Email A sent
2. User submits reset request again — Token A invalidated, Token B generated, Email B sent

**Expected Result:** Token A is no longer valid. Only Token B works. Both emails were sent, but only the link in the second email is functional.

### TS-06: Email Normalization

**Precondition:** Active account "admin@example.com".

1. User enters " Admin@Example.COM " (mixed case, spaces)
2. User submits

**Expected Result:** Email normalized to "admin@example.com" for lookup. Token generated. Confirmation displayed. Original input preserved in field display.

### TS-07: Empty Email — Validation Error

**Precondition:** User is on the reset request page.

1. User leaves email field empty
2. User submits (or tabs away from the field)

**Expected Result:** Inline error: "Email is required." No request sent to system.

### TS-08: Invalid Email Format — Validation Error

**Precondition:** User is on the reset request page.

1. User enters "not-an-email"
2. User submits (or tabs away from the field)

**Expected Result:** Inline error: "Enter a valid email address." No request sent to system.

### TS-09: System Error — Retry Available

**Precondition:** Token generation service is temporarily unavailable.

1. User enters a valid email and submits

**Expected Result:** Error: "Unable to process your request. Please try again." Email preserved in field. No token generated. User can retry.

### TS-10: Navigate Back to Sign-In After Confirmation

**Precondition:** User has just seen the confirmation message.

1. User clicks "Return to sign-in" link

**Expected Result:** User is on the sign-in page. Reset token (if generated) remains valid. No interruption to the reset flow.

### TS-11: Direct Access to Reset Request Page

**Precondition:** User navigates directly to the reset request page URL (not via "Forgot password?").

1. Reset request page loads

**Expected Result:** Page displays normally with branding and email field. Fully functional — no referrer check required.

### TS-12: Reset Request Then Successful Sign-In

**Precondition:** Active account "agent@example.com" with known password.

1. User requests password reset for "agent@example.com"
2. User navigates to sign-in page
3. User signs in with current password

**Expected Result:** Sign-in succeeds. Session issued. Reset token remains valid (not invalidated by sign-in). Password reset email will arrive — user can ignore it.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-01.1.01 | Sign-in page with "Forgot password?" link as the entry point to the reset request flow | Yes — primary navigation path to this story |
| US-FND-01.2.04 | Password reset email story receives the token and email address and handles email delivery | Yes — this story generates the token but does not send the email |
| EP-FND-02 (User Management) | User records with email addresses and account status to look up during the reset request | Yes — cannot verify email or determine account status without user data |
| EP-FND-07 (Account & Branding) | Account branding data for reset request page display | No — page is functional without branding; defaults apply |

**Constraints:**

- Same confirmation message for all cases — system must NEVER reveal whether the email exists or the account is deactivated (epic-level security decision)
- 1-hour token expiry — not configurable (epic decision)
- Single-use tokens — a token can be used only once (feature constraint)
- New request invalidates prior tokens — only the most recent token is valid (feature decision)
- No rate limiting on reset requests — prototype scope (feature constraint)
- Response timing must be indistinguishable between active, unknown, and deactivated cases — no timing-based information leakage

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: unauthenticated user requests a password reset link by providing their email address. Main flow: user clicks "Forgot password?" → enters email on branded reset request page → system generates single-use 1-hour token for active accounts, invalidates prior tokens, triggers email delivery → displays confirmation "If an account exists with that email, a password reset link has been sent." 3 alternate flows: unknown email (same confirmation, no token/email), deactivated account (same confirmation, no token/email), multiple requests (prior token invalidated, new token generated). 1 failure flow (system error with retry). 1 field (Email — same spec as sign-in), 2 validation rules (required, email format), on-blur + on-submit timing. 2 state transitions (no token → active token, active token → invalidated on new request). 2 audit events (active account request vs. no-action request with internal reason), 1 analytics event. 1 data lifecycle entry (reset token — 1 hour, security-sensitive). 4 edge cases (email normalization, direct page access, reset then sign-in, rapid repeated submissions). 12 test scenarios including indistinguishability verification. 16/16 quality checklist passed.
