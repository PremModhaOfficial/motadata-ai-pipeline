# Story Title & Metadata

**Story ID:** US-FND-02.1.02
**Epic:** User Management (EP-FND-02)
**Feature:** User CRUD & Profile (FE-FND-02.1)

**Story Type:** System-Automation
**Primary Actor:** System
**Secondary Actors (if any):** None (this is a system-enforced constraint — Platform Admin is the indirect actor who triggers operations that invoke this enforcement)

---

# User Story

As the **system**,
I want **to enforce that every user account has a globally unique email address — rejecting any creation or edit that would produce a duplicate**,
So that **each email maps to exactly one user account on the platform (INV-1), preserving identity integrity for authentication, password reset, audit trails, and cross-module references**.

**Success Definition:**
No two user records — active or deactivated — share the same email address. Any operation that would create a duplicate is rejected before the record is persisted, with a clear indication of the conflict.

---

# Preconditions

- A user creation or profile edit operation has been initiated by a Platform Admin
- The submitted email address has been normalized (trimmed, lowercased) per the field definitions established in the creation story and the edit profile story

---

# Out of Scope / Not Covered

- Email field format validation, normalization, and trimming — defined in the creation story and the edit profile story; this story receives the already-normalized email
- User-facing form layout, field placement, and interaction patterns — owned by the triggering stories (creation, edit); this story defines the enforcement behavior they consume
- Email uniqueness across different modules or external systems — uniqueness is scoped to user accounts within the platform

---

# Functional Description

## Main Flow (Happy Path)

1. A user creation or profile edit operation submits an email address for a user record
2. System receives the normalized email (trimmed, lowercased)
3. System checks the submitted email against all existing user records in the platform
4. The check includes all user statuses — both Active and Deactivated records are compared
5. During a profile edit, the system excludes the user being edited from the comparison (self-comparison exclusion)
6. No matching email is found among the compared records
7. The uniqueness check passes — the calling operation (creation or edit) proceeds

**End State:**
- The email is confirmed unique — the calling operation is permitted to persist the record
- No duplicate email exists in the system

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Email Unchanged During Edit

**Trigger Condition:**
- Admin edits a user's profile without changing the email address — the submitted email is the same as the user's current email

**Flow:**
1. Profile edit operation submits the user's current email
2. System normalizes and checks the email against all user records, excluding the user being edited (self-comparison exclusion)
3. No other user has this email
4. Uniqueness check passes

**End State:**
- Edit proceeds normally — no uniqueness error even though the email "already exists" (on the user being edited)

### Alternate Flow B — On-Blur Early Feedback Check

**Trigger Condition:**
- The email field loses focus (blur event) during user creation or profile edit, triggering an early uniqueness check before form submission

**Flow:**
1. System receives the normalized email from the blur event
2. System performs the same uniqueness check as the main flow (including self-comparison exclusion for edits)
3. If unique — no feedback; the field is valid
4. If duplicate — the calling story displays the duplicate email error inline (per the creation story or edit story's validation rules)

**End State:**
- Early feedback provided to the admin before form submission — either the email is confirmed available or a duplicate is flagged immediately
- The on-submit check still executes as a final gate regardless of the blur result

---

## Failure & Recovery Flows

### Failure Scenario — Duplicate Email Detected (Active User)

**Trigger Condition:**
- The submitted email matches an existing Active user's email

**System Behavior (Functional):**
- The uniqueness check fails
- The system returns a duplicate email indication to the calling operation
- The calling operation (creation or edit) rejects the submission — no record is created or modified

**User Experience (User-Facing):**
- The calling story displays: "A user with this email address already exists." inline below the email field (as defined in the creation story and the edit story)

**Recovery / Retry Behavior:**
- Admin enters a different email address and retries the operation
- Alternatively, admin searches the user directory to locate the existing user with that email

### Failure Scenario — Duplicate Email Detected (Deactivated User)

**Trigger Condition:**
- The submitted email matches an existing Deactivated user's email

**System Behavior (Functional):**
- The uniqueness check fails — identical behavior to the active user case
- The system does not distinguish between active and deactivated duplicates — the error is the same
- Deactivated user emails are permanently reserved (INV-1 + INV-2: soft-delete preserves the record and its email claim)

**User Experience (User-Facing):**
- Same message: "A user with this email address already exists."
- The error does not reveal whether the conflicting user is active or deactivated — no information leakage about user status

**Recovery / Retry Behavior:**
- Admin enters a different email address
- If the admin needs to understand why the email is taken, they can search the user directory (which shows both active and deactivated users)

### Failure Scenario — System Error During Uniqueness Check

**Trigger Condition:**
- The system encounters an unexpected error while performing the uniqueness check (e.g., service unavailable)

**System Behavior (Functional):**
- The uniqueness check cannot complete — the system treats this as an unresolved check
- The calling operation does not proceed — the system does not allow a record to be created or modified without a successful uniqueness verification
- No user record is created or changed

**User Experience (User-Facing):**
- The calling story displays its system error message (e.g., "Unable to create user. Please try again." or "Unable to save changes. Please try again.")

**Recovery / Retry Behavior:**
- Admin retries the operation — the uniqueness check runs again on the next submission

---

## Field Definitions

This story does not introduce new fields. It operates on the Email field defined in the creation story and the edit profile story:

- **Input:** Normalized email (trimmed, lowercased) — provided by the calling operation
- **Comparison:** Case-insensitive match against all existing user email addresses (normalization ensures consistency)
- **Scope:** All user records regardless of status (Active, Deactivated)
- **Exclusion:** During edit operations, the user being edited is excluded from the comparison

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Email (cross-user) | Submitted email matches another user's email (after normalization). During edit, the user being edited is excluded from comparison. | A user with this email address already exists. | Inline below email field (as rendered by the calling story) |

### Validation Timing

- **On blur (server-side):** V-01 executes when the email field loses focus — provides early feedback
- **On submit:** V-01 executes as part of the final validation gate — authoritative check before record persistence

Note: The on-blur check is advisory (provides early feedback). The on-submit check is authoritative (gates persistence). Both use identical logic.

---

## Limits & Thresholds

No system-level limits apply to this story. The uniqueness check executes once per blur event and once per form submission — no rate limiting concern.

---

### State Transitions (If Applicable)

This story does not introduce state transitions. It is a validation gate that permits or blocks transitions initiated by other stories (creation: no record → Active; edit: field value change).

---

## Notifications

No notifications in this story. The uniqueness enforcement is a synchronous validation — no asynchronous notification is triggered by a duplicate detection or a successful check.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Email uniqueness check — duplicate detected | Submitted email matches an existing user record (V-01 fails on submit) | Attempted email, operation type (creation or edit), conflicting user identity (the existing record), actor (admin who triggered the operation), timestamp | Email protected (organizational identity). Conflicting user identity captured for investigation but not exposed to the requesting admin beyond the generic error message. |

Note: Successful uniqueness checks (no duplicate found) are not individually audited — the successful creation or edit operation in the calling story captures the audit event for the completed action. On-blur checks are not audited (advisory only — the on-submit check is the authoritative audit point).

---

## Product Analytics Events

No user-facing analytics events — operational metrics defined by engineering. This is a system-automation story; the calling stories (creation, edit) capture the user-facing analytics events for creation/edit success and failure.

---

## Data Lifecycle

No PII or sensitive data created by this story. This story performs a comparison against existing data but does not create, modify, or store any data elements. The email field's data lifecycle is defined in the creation story and the edit profile story.

---

## Edge Cases & Handling

### Edge Case 1 — Case Variation

**Scenario:** Admin enters "Admin@Example.COM" for a new user, while "admin@example.com" already exists in the system.

**System Behavior:** Both emails normalize to "admin@example.com" before comparison. The uniqueness check detects a match and rejects the operation.

**User Experience:** "A user with this email address already exists." — the admin sees the duplicate error. Case variations are never treated as distinct emails.

### Edge Case 2 — Whitespace Variation

**Scenario:** Admin enters "  user@example.com  " (with leading/trailing spaces) for a new user, while "user@example.com" already exists.

**System Behavior:** The email is trimmed before comparison (per the calling story's field normalization). After trimming, "user@example.com" matches the existing record. Duplicate detected.

**User Experience:** Same duplicate error. Whitespace is never a distinguishing factor.

### Edge Case 3 — Concurrent Creation Race Condition

**Scenario:** Two admins simultaneously attempt to create users with the same email address. Both on-blur checks pass (neither record exists yet at check time).

**System Behavior:** The system enforces uniqueness at record persistence time as the authoritative gate — not only at the validation check. The first creation to persist succeeds. The second creation attempt is rejected with the duplicate email error at submit time, even though the on-blur check previously passed.

**User Experience:** The second admin sees "A user with this email address already exists." after submitting. The admin enters a different email and resubmits. This is consistent with the race condition edge case defined in the creation story.

### Edge Case 4 — Edit to Another User's Email

**Scenario:** Admin edits User A's profile and changes User A's email to an email that belongs to User B.

**System Behavior:** The self-comparison exclusion removes User A from the comparison set. User B's email remains in the comparison set. The submitted email matches User B — duplicate detected.

**User Experience:** "A user with this email address already exists." — the edit is rejected. User A's email remains unchanged.

### Edge Case 5 — Edit to a Deactivated User's Email

**Scenario:** Admin edits User A's profile and changes User A's email to an email that belongs to a deactivated User C.

**System Behavior:** Deactivated users are included in the comparison (INV-1 + INV-2). User C's email is in the comparison set. Duplicate detected.

**User Experience:** Same error — "A user with this email address already exists." No indication whether the conflicting user is active or deactivated.

---

## Accessibility Notes

No user-facing interaction — standard platform accessibility guidelines apply. This is a system-automation story; the user-facing presentation of uniqueness errors is handled by the calling stories (creation, edit profile), which define their own accessibility behavior for inline error display and focus management.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- System rejects user creation when the submitted email (after normalization) matches any existing user's email
- System rejects profile email change when the new email (after normalization) matches any other user's email
- Uniqueness enforcement includes both Active and Deactivated user records — deactivated emails cannot be reused
- During profile edit, the user being edited is excluded from the comparison — editing without changing email does not trigger a duplicate error
- The error message for a duplicate is identical regardless of whether the conflicting user is active or deactivated — no status information leakage
- Email comparison is case-insensitive (both values normalized to lowercase before comparison)
- Email comparison ignores leading and trailing whitespace (both values trimmed before comparison)
- On-blur check provides early duplicate feedback using the same logic as the on-submit check
- On-submit check is the authoritative gate — the operation does not persist without a successful uniqueness verification
- Concurrent operations that attempt the same email are resolved at persistence time — only one succeeds
- If the uniqueness check cannot complete due to a system error, the calling operation is blocked (fail-closed)

## Non-Functional Acceptance Criteria

- On-blur uniqueness check completes within 1 second (user-perceived)
- On-submit uniqueness check does not add perceptible delay to the creation or edit operation (included in the overall operation time)

---

## Test Scenarios

### TS-01: Unique Email — Creation Succeeds

**Precondition:** No user exists with email "unique@example.com".

1. Admin creates a new user with email "unique@example.com"
2. System performs uniqueness check

**Expected Result:** Check passes. Creation proceeds (per the creation story's flow).

### TS-02: Duplicate Email Against Active User — Creation Rejected

**Precondition:** Active user exists with email "taken@example.com".

1. Admin creates a new user with email "taken@example.com"
2. System performs uniqueness check

**Expected Result:** Duplicate detected. Creation rejected. Error: "A user with this email address already exists."

### TS-03: Duplicate Email Against Deactivated User — Creation Rejected

**Precondition:** Deactivated user exists with email "deactivated@example.com".

1. Admin creates a new user with email "deactivated@example.com"
2. System performs uniqueness check

**Expected Result:** Duplicate detected. Creation rejected. Same error message as active user duplicate — no status leakage.

### TS-04: Case-Insensitive Comparison

**Precondition:** Active user exists with email "user@example.com".

1. Admin creates a new user with email "USER@Example.COM"
2. System normalizes to "user@example.com" and performs uniqueness check

**Expected Result:** Duplicate detected after normalization. Creation rejected.

### TS-05: Whitespace-Insensitive Comparison

**Precondition:** Active user exists with email "user@example.com".

1. Admin creates a new user with email "  user@example.com  "
2. System trims and performs uniqueness check

**Expected Result:** Duplicate detected after trimming. Creation rejected.

### TS-06: Edit — Email Unchanged (Self-Comparison Excluded)

**Precondition:** Active user "Jane Smith" exists with email "jane@example.com".

1. Admin edits Jane Smith's profile without changing the email
2. Admin submits the edit
3. System performs uniqueness check, excluding Jane Smith from comparison

**Expected Result:** No duplicate detected (Jane's own record excluded). Edit proceeds.

### TS-07: Edit — Email Changed to Unique Value

**Precondition:** Active user "Jane Smith" with email "jane@example.com". No other user has "jane.smith@example.com".

1. Admin changes Jane's email to "jane.smith@example.com"
2. System performs uniqueness check, excluding Jane from comparison

**Expected Result:** No duplicate. Edit proceeds. Jane's email is now "jane.smith@example.com".

### TS-08: Edit — Email Changed to Another User's Email

**Precondition:** Active user "Jane Smith" with email "jane@example.com". Active user "John Doe" with email "john@example.com".

1. Admin changes Jane's email to "john@example.com"
2. System performs uniqueness check, excluding Jane from comparison
3. John's record is in the comparison set

**Expected Result:** Duplicate detected (matches John). Edit rejected. Jane's email remains "jane@example.com".

### TS-09: Edit — Email Changed to Deactivated User's Email

**Precondition:** Active user "Jane Smith". Deactivated user with email "gone@example.com".

1. Admin changes Jane's email to "gone@example.com"
2. System performs uniqueness check (deactivated records included)

**Expected Result:** Duplicate detected. Edit rejected.

### TS-10: On-Blur Early Feedback — Duplicate Detected

**Precondition:** Active user exists with email "taken@example.com".

1. Admin enters "taken@example.com" in the email field during creation
2. Admin tabs out of the email field (blur event)

**Expected Result:** On-blur server-side check detects duplicate. Error displayed inline before form submission.

### TS-11: On-Blur Passes but Submit Fails (Race Condition)

**Precondition:** No user with email "new@example.com" at time of blur check. Another admin creates a user with "new@example.com" between blur and submit.

1. Admin enters "new@example.com" — on-blur check passes (no duplicate at that time)
2. Another admin creates a user with "new@example.com"
3. First admin submits

**Expected Result:** On-submit check detects duplicate (authoritative gate). Creation rejected. Error: "A user with this email address already exists."

### TS-12: System Error During Check — Fail Closed

**Precondition:** Uniqueness check service is unavailable.

1. Admin submits a user creation with a valid email
2. System attempts uniqueness check but encounters an error

**Expected Result:** Operation blocked. No user created. Calling story displays its system error message.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-02.1.01 | Creation story triggers the uniqueness check and handles the user-facing error presentation | No — this story defines the enforcement; creation story consumes it |
| US-FND-02.1.04 | Edit profile story triggers the uniqueness check for email changes and handles the user-facing error | No — this story defines the enforcement; edit story consumes it |

**Constraints:**

- INV-1: Single identity per email — each email maps to exactly one user account (PRD invariant)
- INV-2: Soft-delete only — deactivated user records are preserved, meaning their email claim persists permanently (PRD invariant)
- Email normalization (trim + lowercase) is performed by the calling operation before invoking the uniqueness check — this story receives normalized input
- Fail-closed: if the uniqueness check cannot complete, the calling operation is blocked (no record persisted without verification)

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. System-automation story: system enforces globally unique email addresses across all user accounts (active and deactivated), implementing platform invariant INV-1. Main flow: calling operation submits normalized email → system checks against all user records (with self-comparison exclusion during edits) → passes or rejects. 2 alternate flows (email unchanged during edit with self-exclusion, on-blur early feedback). 3 failure flows (duplicate against active user, duplicate against deactivated user, system error — fail-closed). 1 validation rule (cross-user email uniqueness). 5 edge cases (case variation, whitespace variation, concurrent creation race condition, edit to another user's email, edit to deactivated user's email). 1 audit event (duplicate detected on submit). No notifications, no PII created, no user-facing analytics (system-automation). 12 test scenarios covering creation duplicates, edit self-comparison, case/whitespace normalization, on-blur feedback, race condition, and fail-closed behavior. 16/16 quality checklist passed.
