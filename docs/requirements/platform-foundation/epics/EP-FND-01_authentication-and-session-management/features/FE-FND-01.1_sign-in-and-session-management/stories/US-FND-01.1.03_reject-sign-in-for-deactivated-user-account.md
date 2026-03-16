# Story Title & Metadata

**Story ID:** US-FND-01.1.03
**Epic:** Authentication & Session Management (EP-FND-01)
**Feature:** Sign-In & Session Management (FE-FND-01.1)

**Story Type:** System-Automation
**Primary Actor:** System
**Secondary Actors (if any):** Deactivated User (indirect — experiences the denial when attempting to sign in)

---

# User Story

As the **System**,
I want **to reject sign-in attempts when the user account is deactivated — even when the provided email and password are correct**,
So that **deactivated users cannot obtain an authenticated session or access the platform, while the denial is indistinguishable from an invalid credentials rejection to prevent information leakage about account status**.

**Success Definition:**
When a user submits correct credentials for a deactivated account, the system denies the sign-in with the same generic error used for invalid credentials. No session is issued. No information about the account's deactivated status is revealed. The denial is a distinct security signal in audit records, enabling monitoring of access attempts by deactivated users.

---

# Preconditions

- Sign-in page is displayed with email and password fields (established by the sign-in story)
- User has submitted the sign-in form with field-level validation passing (fields are not empty, email format is valid)
- The email matches a user account and the password is correct
- The user account is in Deactivated status (soft-deleted via user management)

---

# Out of Scope / Not Covered

- Invalid credentials rejection (wrong email or wrong password) — handled by the invalid credentials story; this story covers only deactivated account denial where credentials are correct
- Deactivating a user account — handled by EP-FND-02 (User Management); this story defines the sign-in gate behavior for already-deactivated accounts
- Invalidating existing sessions after deactivation — handled by the force logout story; this story prevents new sessions only
- Field-level validation and sign-in page display — handled by the sign-in story
- Password reset for deactivated accounts — handled by the password reset feature (FE-FND-01.2)

---

# Functional Description

## Main Flow (Happy Path)

1. User submits sign-in with email and password (field-level validation has passed)
2. System verifies the credentials — the email matches a user account and the password is correct
3. System checks the account status — the account is Deactivated
4. System rejects the sign-in — no session is issued, no access is granted
5. System displays the generic error message "Invalid email or password." as a form-level message on the sign-in page
6. System preserves the email field value and clears the password field
7. Sign-in action is re-enabled

**End State:**
- No session is issued
- The user remains on the sign-in page with the generic error displayed
- The response is indistinguishable from an invalid credentials rejection — same error message, same field behavior, same timing
- The user has no indication that their account is deactivated
- The user can retry (will fail again with the same error) or navigate to "Forgot password?" (will not help — but the system does not reveal why)
- An audit event records that a deactivated user attempted to sign in (internal signal, not user-facing)

---

## Alternate Flows (Valid Variations)

No alternate flows. The behavior is identical regardless of when the account was deactivated, who deactivated it, or how many times the deactivated user attempts to sign in. There is no functional variation — the system always produces the same generic denial.

---

## Failure & Recovery Flows

No failure flows specific to this story. System errors during credential verification or account status checks are handled by the sign-in story's system error flow. This story defines only the deactivated account denial behavior for valid system operation.

---

## Field Definitions

No new fields introduced by this story. The sign-in form is defined by the sign-in story. This story defines the system's response when a deactivated user submits correct credentials within that form.

---

## Validation Rules

No validation rules in this story. The deactivated account denial is not a validation rule — it is a business rule enforced during authentication. The user-facing response is the same generic error message used by the invalid credentials story.

---

## Limits & Thresholds

No system-level limits apply to this story. A deactivated user can attempt to sign in indefinitely — each attempt is rejected with the same generic error. No lockout or escalation.

---

### State Transitions (If Applicable)

Not applicable — no state change occurs. The user remains unauthenticated. The account remains Deactivated. No session is issued. The system state is unchanged.

---

## Notifications

No notifications in this story. Deactivated user sign-in attempts do not trigger notifications to the user or to administrators. The attempt is recorded in audit for security monitoring purposes.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Deactivated user sign-in attempt | System rejects sign-in because the account is deactivated (Main Flow step 4) | Email address of the deactivated account, timestamp, denial reason ("deactivated account") | The denial reason ("deactivated account") is recorded in the audit event because audit records are internal compliance artifacts — not user-facing. The user sees only the generic error. Email is an organizational identity, not sensitive personal data in this context. |

Note: The audit event for deactivated user denial is intentionally distinct from the invalid credentials audit event. "Deactivated account" vs. "invalid credentials" are different security signals — the former may indicate a terminated employee attempting access, which has different monitoring implications.

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Deactivated user sign-in attempt | System rejects sign-in for a deactivated account (Main Flow step 4) | Security signal — a user whose account was intentionally deactivated is still attempting to access the platform | Deactivated user access attempt frequency, time between deactivation and last sign-in attempt, security posture dashboard |

---

## Data Lifecycle

No PII or sensitive data created by this story. The audit event captures the email of the deactivated account — its lifecycle is governed by the platform's audit retention policy. No session data is created (sign-in was rejected).

---

## Edge Cases & Handling

### Edge Case 1 — Account Deactivated While User Has Active Sessions

**Scenario:** A Platform Admin deactivates a user account (via user management), but the user currently has one or more active sessions from prior sign-ins.

**System Behavior:** This story only governs the sign-in gate — it prevents new sessions for deactivated accounts. Existing active sessions are NOT automatically invalidated by this story. The force logout story provides the mechanism for an admin to invalidate existing sessions after deactivation.

**User Experience:** The deactivated user continues working in their existing session until it expires (inactivity timeout) or is force-logged-out by an admin. If they try to start a new session (e.g., on a different device), they receive the generic error. The admin should use force logout after deactivation to ensure no active sessions remain.

### Edge Case 2 — Deactivated User Requests Password Reset

**Scenario:** A deactivated user, after seeing the generic sign-in error, navigates to "Forgot password?" and requests a password reset.

**System Behavior:** This story does not cover password reset. The password reset feature (FE-FND-01.2) defines how it handles reset requests for deactivated accounts. This story only governs the sign-in gate.

**User Experience:** From the sign-in page, the user can navigate to "Forgot password?" — the sign-in page does not prevent this navigation. What happens in the password reset flow is determined by that feature's stories.

### Edge Case 3 — Recently Deactivated Account — Timing

**Scenario:** Admin deactivates a user account. Within seconds, the user (on another device) submits a sign-in attempt with correct credentials.

**System Behavior:** The account status check occurs during the sign-in attempt. If the deactivation has been persisted by the time the sign-in attempt processes, the sign-in is rejected. The system uses the current account status at the time of the sign-in attempt — no delay or propagation window is guaranteed from a product perspective.

**User Experience:** The user sees the generic error. They may not know their account was just deactivated. The experience is identical to any other deactivated account denial.

---

## Accessibility Notes

No user-facing interaction specific to this story — the system's response (generic error, email preserved, password cleared, focus management) is identical to the invalid credentials story. The same accessibility behaviors apply: focus moves to the error message, screen reader announces the error, standard keyboard navigation. No additional accessibility behaviors are needed beyond what the invalid credentials story establishes.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- When a user submits correct credentials (matching email and correct password) for a deactivated account, the system displays "Invalid email or password." — the same error as invalid credentials
- No session is issued for a deactivated account, regardless of credential correctness
- The denial is indistinguishable from invalid credentials rejection — same error message, same field behavior (email preserved, password cleared), same response timing
- The user receives no indication that their account is deactivated — no special message, no different error, no status hint
- The audit event records "deactivated account" as the denial reason (internal record, not user-facing), distinct from the invalid credentials audit event
- Multiple sign-in attempts by a deactivated user each produce the same generic error with no lockout or escalation
- The user can navigate to "Forgot password?" after the denial (password reset behavior is determined by that feature)

## Non-Functional Acceptance Criteria

- Response time for deactivated account denial is indistinguishable from both successful sign-in and invalid credentials rejection — no timing-based information leakage
- The error message is displayed within 2 seconds of submission (user-perceived)

---

## Test Scenarios

### TS-01: Deactivated User Signs In with Correct Credentials

**Precondition:** User account "former@example.com" exists with a known password. Account status is Deactivated.

1. User enters "former@example.com" in the email field
2. User enters the correct password
3. User submits

**Expected Result:** Form-level error "Invalid email or password." displayed. Email preserved. Password cleared. No session issued. Audit event recorded with denial reason "deactivated account."

### TS-02: Indistinguishable from Invalid Credentials

**Precondition:** Active user "active@example.com" exists. Deactivated user "deactivated@example.com" exists with a known correct password. Non-existent email "nobody@example.com".

1. Submit sign-in with "nobody@example.com" and any password — note response
2. Submit sign-in with "active@example.com" and wrong password — note response
3. Submit sign-in with "deactivated@example.com" and correct password — note response

**Expected Result:** All three produce identical user-facing behavior: same "Invalid email or password." error, same field behavior (email preserved, password cleared), no distinguishable timing difference. An observer cannot determine which case occurred. Audit events differ internally (invalid credentials vs. deactivated account), but this distinction is not user-visible.

### TS-03: Multiple Attempts by Deactivated User

**Precondition:** Deactivated user "former@example.com" exists with a known correct password.

1. User submits correct credentials — error displayed
2. User re-enters password and submits again — same error displayed
3. User submits a third time — same error displayed

**Expected Result:** Every attempt produces the same generic error. No lockout, no escalation, no additional information revealed. Each attempt generates a separate audit event with "deactivated account" reason.

### TS-04: Deactivated User Navigates to Forgot Password

**Precondition:** Deactivated user has just received the generic error on the sign-in page.

1. User clicks the "Forgot password?" link

**Expected Result:** User navigates to the password reset flow. Sign-in page does not block navigation. Password reset behavior for deactivated accounts is determined by that feature's stories, not this story.

### TS-05: Recently Deactivated Account — Immediate Attempt

**Precondition:** User "recent@example.com" was Active with a known password. Admin has just deactivated the account.

1. User (on another device) enters "recent@example.com" and correct password
2. User submits

**Expected Result:** Sign-in rejected with "Invalid email or password." No session issued. The system checks current account status at the time of the attempt — deactivation is effective immediately.

### TS-06: Deactivated User with Wrong Password

**Precondition:** Deactivated user "former@example.com" exists.

1. User enters "former@example.com" and an incorrect password
2. User submits

**Expected Result:** Sign-in rejected with "Invalid email or password." The result is identical whether the rejection is due to invalid credentials or deactivated status — no information leakage. Audit event may record "invalid credentials" (password didn't match) — the deactivation check may or may not execute depending on verification order, but the user-facing result is always the same generic error.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-01.1.01 | Sign-in page and form must exist — this story defines the deactivated account denial within that form | Yes |
| US-FND-01.1.02 | Invalid credentials story establishes the generic error pattern that this story must match identically | Yes — this story's user-facing behavior must be indistinguishable from invalid credentials |
| EP-FND-02 (User Management) | User records with account status (Active/Deactivated) must exist — deactivation is performed via user management | Yes — cannot check account status without user data |

**Constraints:**

- Same generic error as invalid credentials — system must NEVER reveal that the account is deactivated (epic-level security decision)
- Deactivation is one-way in prototype scope — no reactivation workflow (PRD out of scope)
- This story governs the sign-in gate only — existing active sessions for a deactivated user are handled by the force logout story
- Response timing must be indistinguishable from both invalid credentials and successful sign-in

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. System-automation story: system rejects sign-in when user account is deactivated, even with correct credentials. Same generic error "Invalid email or password." as invalid credentials — indistinguishable response to prevent account status leakage. Main flow: credentials verified correct → account status checked → deactivated → rejection with generic error → email preserved, password cleared. No alternate flows (identical behavior regardless of deactivation timing). No failure flows specific to this story. Distinct audit event ("deactivated account" reason) separate from invalid credentials audit — different security signal for monitoring terminated employee access attempts. 1 analytics event. No PII created. 3 edge cases (active sessions after deactivation, password reset navigation, recently deactivated timing). 6 test scenarios including indistinguishability across all three rejection types. 16/16 quality checklist passed.
