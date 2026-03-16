# Epic

## Epic Identification

**Epic ID:** EP-FND-01
**Epic Name:** Authentication & Session Management
**PRD Reference:** PRD-FND (Platform Foundation) v1.1

---

## Purpose

This epic delivers the platform's authentication foundation — the ability for every user to securely sign in with email and password, maintain an authenticated session across requests, sign out, and recover access via password reset. It also provides Platform Admins with forced logout capability and ensures deactivated users are denied access at the authentication gate.

It implements PRD capability C1 (Authentication): authenticate users via email and password credentials, issue and validate sessions, enforce session expiry and forced logout, enable password reset via emailed link, and deny access for deactivated users.

Without this epic, no user can access any part of the platform — no incidents can be created, no assets can be managed, and no administrative configuration can be performed.

---

## Scope Boundaries

### In Scope

- Email and password sign-in (the only authentication method in prototype scope)
- Session lifecycle: issuance upon successful authentication, validation across requests, inactivity-based expiry, user-initiated logout
- Admin-initiated forced logout of all active sessions for a specific user
- Deactivated user denial at sign-in — no access, no session issued
- Password reset: request reset link via email, validate single-use time-limited token, set new password
- Password reset email delivery via the email infrastructure epic
- Security behaviors: secure password storage (never plaintext), session protection, single-use time-limited reset tokens

---

### Out of Scope

- SSO / SAML / OAuth / MFA — prototype uses password-only authentication (PRD out of scope)
- Self-registration or invitation flows — Platform Admin creates all user accounts (PRD constraint)
- User creation, profile management, role assignment — owned by EP-FND-02 (User Management)
- Permission resolution — owned by EP-FND-03 (Role & Permission Management); authentication issues the session, permission resolution is a separate lifecycle
- SMTP configuration and template management — owned by EP-FND-06 (Email Infrastructure); authentication triggers the password reset email, email infrastructure owns rendering and delivery
- Remember-me or persistent sessions — not in PRD scope
- Account lockout after failed attempts — not in PRD scope; can be added in a future iteration

---

## Personas & Actors

- **All Users** (primary) — sign in with email and password, maintain an authenticated session, sign out, request and complete password reset
- **Platform Admin** (secondary) — force logout of another user's active sessions for security or post-deactivation cleanup
- **System** — validates credentials, issues and validates sessions, enforces inactivity timeout, generates and validates password reset tokens, triggers password reset email via email infrastructure, denies access for deactivated users

---

## Key Design Decisions

| Decision | Options Considered | Chosen Approach | Rationale |
|---|---|---|---|
| Error message for invalid credentials | A) Specific messages: "Email not found" or "Incorrect password"; B) Generic message: "Invalid email or password" for all failure cases | B) Generic message for all credential failures | Security best practice — specific messages reveal whether an email exists in the system. The same generic message is shown for wrong email, wrong password, and deactivated user sign-in attempts. Prevents account enumeration. |
| Session inactivity timeout | A) Fixed 30 minutes; B) Fixed 8 hours; C) Admin-configurable | A) Fixed 30 minutes | Reasonable default for an ITSM platform where users handle sensitive operational data. Admin-configurable adds complexity without prototype value. Can be extended in a future iteration. |
| Password reset token expiry | A) 1 hour; B) 24 hours; C) Admin-configurable | A) 1 hour | Security best practice — reset tokens should be short-lived to limit the window of exposure. One hour provides sufficient time for a user to check email and complete the reset. Users can request a new link if the token expires. Resolves the PRD open decision for this epic. |
| Force logout scope | A) Force logout all sessions for a specific user; B) Force logout a single selected session | A) All sessions for a user | The primary admin use case is revoking all access for a user whose account may be compromised or who has been deactivated. Selecting individual sessions adds complexity with minimal value in prototype scope. |
| Deactivated user sign-in behavior | A) Same generic "Invalid email or password" as other failures; B) Specific "Your account has been deactivated" message | A) Same generic message | Consistent with the credential error decision — do not reveal account state to unauthenticated users. Whether an account exists, has wrong credentials, or is deactivated, the response is identical. Prevents information leakage. |
| Password reset request for unknown email | A) Show error "Email not found"; B) Show "If an account exists, a reset link has been sent" regardless | B) Same confirmation message regardless | Prevents email enumeration. Whether the email exists or not, the user sees the same "check your email" confirmation. If the email doesn't exist, no email is sent — but the user experience is identical. |

---

## Feature Overview

| Feature ID | Feature Name | Brief Description |
|---|---|---|
| FE-FND-01.1 | Sign-In & Session Management | Email + password sign-in, session validation across requests, inactivity-based session expiry, user-initiated sign-out, admin-initiated force logout, and deactivated user denial |
| FE-FND-01.2 | Password Reset | Request password reset link via email, validate single-use time-limited token, set new password, and send reset email via email infrastructure |

---

## Epic-Level User Journeys

### Journey 1: Any User — Sign In and Work

*User arrives at the platform, authenticates with email and password, works within an authenticated session, and eventually signs out or the session expires.*

**Path:** Sign in (FE-FND-01.1) → Session maintained across requests → [work in other modules] → Sign out or session expires after inactivity

**Actor variants:**
- *Successful sign-in:* User enters email and password → credentials validated → session issued → user navigates the platform with an active session
- *Invalid credentials:* User enters incorrect email or password → generic error message → user retries → no session issued
- *Deactivated user:* User enters valid credentials for a deactivated account → same generic error message (no indication of deactivation) → user contacts admin through another channel
- *Session inactivity expiry:* User is idle for 30 minutes → session expires → next request redirects to sign-in → user re-authenticates to continue

### Journey 2: Any User — Forgot Password

*User cannot sign in and recovers access by resetting their password via an emailed link.*

**Path:** Request reset link (FE-FND-01.2) → Email sent via email infrastructure (EP-FND-06) → User receives email → Clicks link → Token validated → New password set → Sign in with new password (FE-FND-01.1)

**Actor variants:**
- *Happy path:* User requests reset → receives email → clicks link within 1 hour → sets new password → signs in successfully with the new password
- *Token expired:* User requests reset → does not click the link for more than 1 hour → clicks expired link → token rejected → user requests a new reset link
- *Token already used:* User completes reset → clicks the same link again → token rejected as already used → user signs in with the password they already set
- *Unknown email:* User enters an email that doesn't exist in the system → system shows the same "check your email" confirmation (no email is sent) → no information leakage about whether the email exists

### Journey 3: Platform Admin — Force Logout a User

*Admin needs to immediately revoke a user's access — either for security concerns or as a follow-up to account deactivation.*

**Path:** Admin identifies user (EP-FND-02 user management) → Force logout action (FE-FND-01.1) → All user sessions invalidated → User must re-authenticate on next request

**Actor variants:**
- *Security concern:* Admin suspects compromised credentials → force-logouts the user → all active sessions invalidated → user re-authenticates (and should change password)
- *Post-deactivation:* Admin deactivates a user (EP-FND-02) and then force-logouts to ensure no active sessions remain → deactivated user cannot re-authenticate because sign-in is denied for deactivated accounts

---

## Success Criteria

- All users can sign in with email and password and receive an authenticated session
- Sessions persist across requests without requiring re-authentication
- Sessions expire automatically after 30 minutes of inactivity, requiring re-authentication
- Users can sign out, immediately ending their session
- Platform Admins can force-logout all active sessions for any user
- Deactivated users are denied sign-in — no session is issued, no access is granted
- Sign-in errors do not reveal whether an email exists, what the account status is, or which credential was wrong
- Users can reset their password via an emailed link without admin assistance
- Password reset tokens are single-use and expire after 1 hour
- Password reset requests do not reveal whether an email exists in the system
- Password reset emails are delivered via the email infrastructure epic, not independently

---

## Dependencies & Constraints

**Dependencies:**

| Dependency | What this epic needs | Blocking |
|---|---|---|
| EP-FND-02 (User Management) | User records with email and password credentials to authenticate against | Yes — cannot validate sign-in without user data |
| EP-FND-03 (Role & Permission Management) | Seed roles must exist so users can be created with role assignments before auth is built | Yes — users need roles before they can be authenticated and authorized |
| EP-FND-06 (Email Infrastructure) | SMTP configuration and template rendering for password reset emails | Yes — password reset flow depends on email delivery |

**Constraints:**

- Password-only authentication — no SSO, SAML, OAuth, or MFA (PRD constraint)
- Admin-provisioned users only — no self-registration or invitation flows (PRD constraint)
- Single-tenant prototype — no multi-tenant session isolation
- Fixed 30-minute inactivity timeout — not admin-configurable in prototype scope
- Fixed 1-hour password reset token expiry — not admin-configurable in prototype scope

**Downstream consumers (not blocking this epic, but depend on it):**
- EP-FND-08 (Support Portal) — uses the same authentication for requester-scoped login
- Incident Management, Asset Management modules — require authenticated users

---

## Open Questions (Design Gate)

**Blocking (must resolve before feature elaboration):**
- None. All structural decisions have been resolved.

**Non-blocking (can resolve during feature elaboration):**
- Should force logout trigger a dedicated audit event? (Recommended yes — security-relevant admin action that should be tracked)
- Should the sign-in page include a "Forgot password?" link connecting the two features? (Recommended yes — standard UX pattern for password-based sign-in)
- Should a successful password reset automatically sign the user in, or require them to sign in manually with the new password? (Can be decided during story elaboration for the token validation story)

---

## Epic Quality Checklist

- [x] Focuses on capability and outcome, not activities or implementation
- [x] Scope boundaries clearly separate this epic from adjacent epics
- [x] Features are shippable functional slices, not technical components
- [x] Success criteria describe observable outcomes, not pass/fail checks
- [x] Dependencies are at module/system level, not implementation level
- [x] Cross-references follow convention (feature IDs in Feature Overview; descriptive references elsewhere)
- [x] No story-level rules, limits, or acceptance criteria
- [x] Key design decisions documented with rationale and alternatives considered
- [x] User journeys trace all significant actor paths through this epic's scope
- [x] Open questions classified as blocking/non-blocking — no blocking questions remain

---

## Revision History

- **2026-03-01 -- v1.0 -- Product Lead --** Initial epic elaboration. 2 features (Sign-In & Session Management, Password Reset), 11 stories. Key decisions: generic error messages for all credential failures (prevent enumeration), fixed 30-minute session inactivity timeout, 1-hour password reset token expiry (resolves PRD open decision), force logout targets all sessions for a user, deactivated users receive same generic error as invalid credentials, password reset requests do not reveal email existence. 3 user journeys (sign in and work, forgot password, admin force logout). Dependencies on User Management, Role & Permission Management, and Email Infrastructure. No blocking open questions. 10/10 quality checklist passed.
