# Story Title & Metadata

**Story ID:** US-FND-01.2.03
**Epic:** Authentication & Session Management (EP-FND-01)
**Feature:** Password Reset (FE-FND-01.2)

**Story Type:** System-Automation
**Primary Actor:** System
**Secondary Actors (if any):** All Users (indirect — experience the rejection when clicking an invalid reset link)

---

# User Story

As the **System**,
I want **to reject password reset links that contain expired, already-used, invalidated, or unrecognized tokens — displaying a single generic rejection message that does not reveal the specific reason**,
So that **users are informed that the link is no longer valid and are guided to request a new reset link or sign in, while the system reveals no information that could be exploited (such as whether a token existed, when it expired, or whether it was used)**.

**Success Definition:**
When a user clicks a reset link with an invalid token (any reason), the system displays a generic rejection message without revealing the specific cause. The user is offered clear paths forward: request a new reset link or return to sign-in. The rejection reason is captured in audit for security monitoring but is never user-facing.

---

# Preconditions

- User has clicked a link that contains a reset token (from a password reset email or a manually constructed URL)
- The token validation step (performed by the token validation story on page load) has determined the token is invalid

---

# Out of Scope / Not Covered

- Token generation — handled by the reset request story; this story handles tokens after they fail validation
- Token validation for valid tokens — handled by the token validation story; this story handles only the rejection path
- Password update — handled by the token validation story's happy path; this story is the failure path
- Distinguishing between invalidity reasons in the user-facing message — intentionally excluded; the message is generic for all cases

---

# Functional Description

## Main Flow (Happy Path)

1. User clicks a password reset link containing a token
2. System validates the token — the token is invalid (expired, already used, invalidated by a newer request, not found, or associated with a deactivated account)
3. System does NOT display the new password form — the user cannot enter a password
4. System displays the token rejection page with account branding (logo, account name, primary color — consistent with sign-in, reset request, and new password pages)
5. System displays the message: "This password reset link is no longer valid. It may have expired or already been used."
6. The page provides two navigation options:
   - "Request a new reset link" — navigates to the reset request page
   - "Return to sign-in" — navigates to the sign-in page

**End State:**
- The user sees a clear, generic rejection message — no indication of whether the token was expired, used, invalidated, not found, or associated with a deactivated account
- The user has two clear paths forward: request a new link or sign in
- No password form is displayed — the user cannot attempt to set a password with an invalid token
- An audit event records the rejection with the specific reason (internal only — not user-facing)

---

## Alternate Flows (Valid Variations)

No alternate flows. All token invalidity reasons produce identical user-facing behavior. This is by design — consistent with the platform's no-information-leakage principle established in the sign-in stories (generic error for invalid credentials and deactivated accounts). The five invalidity cases are:

1. **Token expired** — more than 1 hour has elapsed since the token was generated
2. **Token already used** — the user already completed a password reset with this token
3. **Token invalidated** — the user requested a new reset link, which invalidated this token
4. **Token not found** — the token in the URL does not match any generated token (malformed, tampered, or fabricated)
5. **Account deactivated** — the token itself is valid but the associated account was deactivated after the token was generated

All five cases produce the same rejection page with the same message.

---

## Failure & Recovery Flows

No failure flows specific to this story. The token rejection page is a static informational page with navigation links. It does not perform any system operation that could fail — the token validation failure has already occurred (in the token validation story), and this story displays the resulting rejection experience.

---

## Field Definitions

No user-facing fields. The token rejection page displays a message and navigation links — no user input.

---

## Validation Rules

No validation rules. No user input to validate.

---

## Limits & Thresholds

No system-level limits apply to this story. There is no limit on how many times a user can view the rejection page or attempt invalid tokens.

---

### State Transitions (If Applicable)

Not applicable — no state change occurs. The token was already invalid before the user arrived at this page. The user remains unauthenticated. No data is modified.

---

## Notifications

No notifications in this story. Token rejection does not trigger email or in-app notifications to the user or to administrators. The user's path forward is self-service: request a new link or sign in.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Password reset token rejected | System determines a token is invalid during validation (Main Flow step 2) | Token reference (not the actual token value), rejection reason ("expired", "already used", "invalidated by new request", "not found", or "deactivated account"), timestamp, associated user identity (if the token matched a user — not available for "not found" tokens) | The rejection reason is recorded internally for security monitoring — not user-facing. Token value must NOT be captured (security-sensitive). User identity is an organizational identifier when available. |

Note: The audit event distinguishes between rejection reasons because they are different security signals:
- **Expired** — normal user behavior (checked email too late)
- **Already used** — normal user behavior (clicked old link from email history)
- **Invalidated by new request** — normal user behavior (requested reset twice, used old link)
- **Not found** — potential attack signal (fabricated or tampered token)
- **Deactivated account** — potential terminated employee signal (similar to deactivated user sign-in attempt)

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Password reset token rejected | System rejects a token (Main Flow step 2) | Recovery funnel drop-off — user attempted to complete password reset but the token was no longer valid | Token rejection rate, rejection reason distribution (internal), time between token generation and rejection attempt, reset funnel drop-off analysis (request → email → click → rejection vs. completion) |

---

## Data Lifecycle

No PII or sensitive data created by this story. The audit event captures a token reference and optional user identity — its lifecycle is governed by the platform's audit retention policy. No new data elements are introduced.

---

## Edge Cases & Handling

### Edge Case 1 — Fabricated or Tampered Token

**Scenario:** Someone manually constructs a URL with a random or fabricated token value that was never generated by the system.

**System Behavior:** The token is not found — it does not match any generated token. The system treats this identically to any other invalid token. The rejection page is displayed with the generic message.

**User Experience:** The user sees the same "This password reset link is no longer valid" message. No indication that the token was fabricated. No information about what tokens exist or what format they take.

### Edge Case 2 — Repeated Visits to Rejection Page

**Scenario:** User bookmarks the invalid reset link or clicks it multiple times from their email.

**System Behavior:** Each visit triggers token validation. The token remains invalid on every attempt. The rejection page is displayed every time.

**User Experience:** The user sees the same rejection page on every visit. No change in behavior — the page is idempotent. Each visit generates an audit event.

### Edge Case 3 — User Requests New Link from Rejection Page Then Clicks Old Link Again

**Scenario:** User sees the rejection page, clicks "Request a new reset link", completes a new request (generating a new token), then goes back to their email and clicks the original (old) link.

**System Behavior:** The old token was already invalid (that's why the user saw the rejection page). Clicking it again produces the same rejection. The new token (from the new request) is valid and is in a different email.

**User Experience:** The user must use the link from the most recent email. Clicking old links always shows the rejection page. This is consistent with the feature decision that new requests invalidate prior tokens.

### Edge Case 4 — Rejection Page Branding

**Scenario:** Account branding has not been configured (no logo, no custom color).

**System Behavior:** The rejection page displays with default branding (text fallback for logo, default color) — consistent with how the sign-in page and reset request page handle missing branding.

**User Experience:** The page is fully functional with default styling. The message and navigation options are unaffected by branding configuration.

---

## Accessibility Notes

- **Focus management:** When the rejection page loads, focus moves to the rejection message — ensuring screen readers announce the status immediately.
- **Screen reader announcements:** The rejection message "This password reset link is no longer valid. It may have expired or already been used." is announced when the page loads. The two navigation options ("Request a new reset link" and "Return to sign-in") are announced as links.
- **Keyboard interaction:** Both navigation links are keyboard-accessible (Tab to focus, Enter to activate). Standard navigation — no story-specific keyboard patterns.
- **Visual indicators:** The rejection message must not depend on color alone — text content is sufficient to convey meaning. Navigation links must be visually distinguishable as interactive elements.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- When a user clicks a reset link with an expired token, the system displays the generic rejection message — no indication that the token was expired
- When a user clicks a reset link with an already-used token, the system displays the same generic rejection message — no indication that it was already used
- When a user clicks a reset link with a token invalidated by a newer request, the system displays the same generic rejection message
- When a user clicks a reset link with a fabricated or unrecognized token, the system displays the same generic rejection message
- When a user clicks a reset link for a token associated with a deactivated account, the system displays the same generic rejection message — no indication of account status
- The rejection message is identical for all five invalidity cases — an observer cannot determine the reason from the user-facing experience
- The new password form is NOT displayed for any invalid token — the user cannot attempt to set a password
- The rejection page provides "Request a new reset link" navigation to the reset request page
- The rejection page provides "Return to sign-in" navigation to the sign-in page
- The rejection page displays account branding consistent with other unauthenticated pages
- An audit event is recorded for each token rejection, capturing the specific reason internally (not user-facing)

## Non-Functional Acceptance Criteria

- The rejection page is displayed within 2 seconds of clicking the reset link (user-perceived)
- The rejection page is accessible via keyboard and screen reader
- The rejection message is announced to screen readers on page load

---

## Test Scenarios

### TS-01: Expired Token — Rejected

**Precondition:** Token was generated more than 1 hour ago for "agent@example.com".

1. User clicks the reset link in the email

**Expected Result:** Rejection page displayed: "This password reset link is no longer valid. It may have expired or already been used." Options to request new link or return to sign-in. No password form. Audit event: reason "expired."

### TS-02: Already-Used Token — Rejected

**Precondition:** User already reset their password using this token.

1. User clicks the same reset link again (from email history)

**Expected Result:** Same rejection page and message. No password form. Audit event: reason "already used."

### TS-03: Token Invalidated by Newer Request — Rejected

**Precondition:** User requested reset twice. First token was invalidated by the second request.

1. User clicks the link from the FIRST email

**Expected Result:** Same rejection page and message. No password form. Audit event: reason "invalidated by new request."

### TS-04: Fabricated Token — Rejected

**Precondition:** Someone manually constructs a reset URL with a random token value.

1. User navigates to the fabricated URL

**Expected Result:** Same rejection page and message. No password form. Audit event: reason "not found."

### TS-05: Token for Deactivated Account — Rejected

**Precondition:** Token was generated for an active account. Account was then deactivated by admin.

1. User clicks the reset link

**Expected Result:** Same rejection page and message. No indication of account deactivation. No password form. Audit event: reason "deactivated account."

### TS-06: Indistinguishable Rejection Across All Cases

**Precondition:** Five different invalid tokens — one for each invalidity reason.

1. Click link with expired token — note response
2. Click link with used token — note response
3. Click link with invalidated token — note response
4. Navigate to fabricated token URL — note response
5. Click link for deactivated account token — note response

**Expected Result:** All five produce identical user-facing behavior: same page, same message, same navigation options. An observer cannot determine which case occurred.

### TS-07: Navigate to Request New Link

**Precondition:** User is on the rejection page.

1. User clicks "Request a new reset link"

**Expected Result:** User navigates to the reset request page. Reset request page loads with branding and email field. User can submit a new request.

### TS-08: Navigate to Sign-In

**Precondition:** User is on the rejection page.

1. User clicks "Return to sign-in"

**Expected Result:** User navigates to the sign-in page. Sign-in page loads normally with branding.

### TS-09: Repeated Visits to Same Invalid Link

**Precondition:** Token is expired.

1. User clicks the link — sees rejection page
2. User clicks the same link again — sees rejection page
3. User clicks the same link a third time — sees rejection page

**Expected Result:** Same rejection page every time. Each visit generates an audit event. Behavior is idempotent.

### TS-10: Rejection Page Keyboard Accessibility

**Precondition:** User arrived at the rejection page.

1. Focus is on the rejection message
2. User tabs to "Request a new reset link" — link is focused
3. User tabs to "Return to sign-in" — link is focused
4. User presses Enter on either link

**Expected Result:** Both links are keyboard-accessible. Navigation works via keyboard. Full flow accomplished without mouse.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-01.2.01 | Tokens are generated by the reset request story — this story handles the rejection when those tokens are no longer valid | Yes — no tokens to reject without the request story |
| US-FND-01.2.02 | The token validation story validates the token on page load and directs invalid tokens to this story's experience | Yes — this story is reached via the validation story's invalid token path |
| EP-FND-07 (Account & Branding) | Account branding data for rejection page display | No — page is functional without branding; defaults apply |

**Constraints:**

- Generic rejection message for all invalidity reasons — system must NEVER reveal why the token is invalid (consistent with the platform's no-information-leakage principle)
- The new password form is never displayed for invalid tokens — rejection is absolute
- Audit events CAN and SHOULD distinguish between rejection reasons internally — these are different security signals for monitoring
- The rejection page is static and informational — no system operations that could fail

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. System-automation story: system rejects password reset links with invalid tokens — expired, already used, invalidated by new request, not found, or associated with deactivated account. Single generic message for all cases: "This password reset link is no longer valid. It may have expired or already been used." No password form displayed. Two navigation options: request new link or return to sign-in. No alternate flows (all invalidity reasons produce identical behavior). No failure flows (static informational page). No fields, no validation rules. No state transitions (token was already invalid). 1 audit event (captures specific rejection reason internally — 5 distinct security signals), 1 analytics event. No PII created. 4 edge cases (fabricated token, repeated visits, old link after new request, default branding). 10 test scenarios including indistinguishability across all 5 invalidity cases. 16/16 quality checklist passed.
