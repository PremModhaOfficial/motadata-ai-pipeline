# Story Title & Metadata

**Story ID:** US-FND-02.1.05
**Epic:** User Management (EP-FND-02)
**Feature:** User CRUD & Profile (FE-FND-02.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** System (validates preconditions, changes user status, triggers session invalidation)

---

# User Story

As a **Platform Admin**,
I want **to deactivate a user account from their profile, permanently changing their status to Deactivated with explicit confirmation of the consequences**,
So that **departing users are cleanly locked out of the platform — unable to sign in, with their sessions ended immediately and their records preserved for referential integrity across incidents, assets, and audit trails**.

**Success Definition:**
The admin confirms deactivation of an active user, the system changes the user's status to Deactivated, all active sessions are invalidated, and the admin sees the user's profile in its locked, read-only deactivated state — confirming the account is permanently disabled.

---

# Preconditions

- Platform Admin is authenticated with an active session
- Platform Admin has permission to deactivate users
- The admin is viewing the user's profile (per the view profile story)
- The user record exists and is in Active status (the deactivation action is only available for Active users per the view profile story)

---

# Out of Scope / Not Covered

- Reactivation of a deactivated user — out of PRD scope; deactivation is one-way in prototype
- Blocking management actions after deactivation (edit, assignment changes) — handled by the deactivated-user prevention story; this story creates the Deactivated status that the prevention story checks
- Session management mechanics (session storage, invalidation implementation) — owned by EP-FND-01; this story triggers the invalidation request
- Bulk deactivation of multiple users — not in feature scope; this story handles one user at a time

---

# Functional Description

## Main Flow (Happy Path)

1. Admin is viewing an active user's profile and initiates the deactivation action
2. System verifies that the admin is not deactivating their own account
3. System verifies that the user is not the last active user with the Admin role
4. Both checks pass — system presents a confirmation dialog with the following information:
   - This action is permanent and cannot be undone
   - The user will no longer be able to sign in to the platform
   - All of the user's active sessions will be ended immediately
   - The user's profile, roles, and group assignments will become read-only
5. Admin confirms the deactivation
6. System changes the user's status from Active to Deactivated
7. System triggers invalidation of all the user's active sessions (communicated to the session management layer — fire-and-forget from the deactivation perspective)
8. System refreshes the profile view to show the deactivated state (per the view profile story's deactivated user flow — muted styling, "Deactivated" badge, management actions disabled)
9. System displays a success confirmation indicating the user has been deactivated

**End State:**
- The user's status is Deactivated — the record is preserved but locked
- All active sessions for the user have been invalidated (or invalidation has been triggered)
- The admin is viewing the user's profile in its deactivated state with a success confirmation
- The user can no longer sign in (enforced by the authentication layer in EP-FND-01)
- Profile edits, role changes, and group assignment changes are blocked (enforced by the deactivated-user prevention story)
- The user's email claim is permanently reserved (INV-1 + INV-2)
- Historical references to this user in incidents, assets, and audit trails remain valid

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Admin Cancels Confirmation

**Trigger Condition:**
- Admin initiates deactivation, sees the confirmation dialog, and selects cancel

**Flow:**
1. Admin initiates the deactivation action
2. System presents the confirmation dialog (after passing the self-deactivation and last-admin checks)
3. Admin selects the cancel action in the dialog
4. System closes the dialog
5. Admin returns to the user's profile view with no changes

**End State:**
- No changes to the user record. User remains Active. No sessions invalidated. Profile view unchanged.

### Alternate Flow B — User Has No Active Sessions

**Trigger Condition:**
- The user being deactivated has no active sessions at the time of deactivation (e.g., has never signed in, or all sessions have already expired)

**Flow:**
1. Admin confirms deactivation (same as Main Flow steps 1–6)
2. System triggers session invalidation — no active sessions exist, so no sessions are invalidated (no-op)
3. Deactivation proceeds normally — profile refreshes to deactivated state with success confirmation

**End State:**
- User is Deactivated. Session invalidation was a no-op. All other behavior identical to the main flow.

---

## Failure & Recovery Flows

### Failure Scenario — Self-Deactivation Blocked

**Trigger Condition:**
- Admin attempts to deactivate their own user account

**System Behavior (Functional):**
- System detects that the admin is viewing their own profile and attempting to deactivate themselves
- The deactivation is blocked immediately — the confirmation dialog is not presented
- No changes to any user record

**User Experience (User-Facing):**
- Message: "You cannot deactivate your own account."
- Displayed as a dismissible message on the profile page

**Recovery / Retry Behavior:**
- Admin navigates to a different user's profile to perform deactivation
- Another admin should deactivate this admin's account if needed

### Failure Scenario — Last Active Admin Blocked

**Trigger Condition:**
- Admin attempts to deactivate a user who holds the Admin role, and no other active user holds the Admin role

**System Behavior (Functional):**
- System checks whether any other active user has the Admin role
- No other active admin exists — deactivation is blocked
- The confirmation dialog is not presented
- No changes to any user record

**User Experience (User-Facing):**
- Message: "This user is the last active administrator. At least one active administrator is required to manage the platform."
- Displayed as a dismissible message on the profile page

**Recovery / Retry Behavior:**
- Admin must first create another user with the Admin role (or assign the Admin role to an existing active user) before deactivating this user
- The platform requires at least one active administrator at all times

### Failure Scenario — User Already Deactivated

**Trigger Condition:**
- Admin initiates deactivation, but the user was deactivated by another admin between the time the profile page loaded and the action was initiated

**System Behavior (Functional):**
- System checks user status before presenting the confirmation dialog
- The user is already Deactivated — deactivation is blocked
- No changes to the user record (already in target state)

**User Experience (User-Facing):**
- Message: "This user has already been deactivated."
- Displayed as a dismissible message
- The profile view refreshes to show the deactivated state (muted styling, actions disabled)

**Recovery / Retry Behavior:**
- No action needed — the user is already deactivated. Admin can review the deactivated profile or return to the directory.

### Failure Scenario — System Error During Deactivation

**Trigger Condition:**
- Admin confirms deactivation, but the system encounters an unexpected error while changing the user's status

**System Behavior (Functional):**
- No status change is applied — the user remains Active
- No session invalidation is triggered
- The user record is unchanged

**User Experience (User-Facing):**
- Message: "Unable to deactivate user. Please try again."
- Displayed as a dismissible message on the profile page
- The profile view remains in its Active state with all actions available

**Recovery / Retry Behavior:**
- Admin initiates the deactivation action again
- If the problem persists, admin should contact system support

### Failure Scenario — Session Invalidation Fails

**Trigger Condition:**
- The user's status has been successfully changed to Deactivated, but the session invalidation request fails (session management layer unavailable or error)

**System Behavior (Functional):**
- The deactivation is already complete — the user's status is Deactivated
- The session invalidation failure is logged but does not revert the deactivation
- The authentication layer (EP-FND-01) denies new sign-ins for deactivated users — this is the ultimate backstop
- Existing sessions will expire naturally per the session timeout policy (EP-FND-01)

**User Experience (User-Facing):**
- Admin sees the standard success confirmation — the deactivation succeeded
- No error is displayed for the session invalidation failure
- The deactivated user's existing sessions may persist until the session timeout, but new sign-ins are blocked immediately

**Recovery / Retry Behavior:**
- No admin action needed — the deactivation is complete. If the admin needs to force-end the user's sessions, they can use the force-logout capability (per EP-FND-01) as a separate action.

---

## Field Definitions

This story does not introduce input fields. Deactivation is an action (confirm/cancel) initiated from the user's profile, not a form with editable fields.

---

## Validation Rules

No validation rules — this story has no user input fields. The precondition checks (self-deactivation, last admin, user status) are described in the failure flows.

---

## Limits & Thresholds

No system-level limits apply to this story. Deactivation is restricted to authenticated Platform Admins acting on one user at a time. No rate limiting for prototype scope.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| Active | Deactivated | Admin confirms deactivation in the confirmation dialog and system processes the status change | Profile refreshes to deactivated state: "Deactivated" badge, muted styling, management actions disabled, success confirmation displayed |

---

## Notifications

No notifications in this story. Deactivation does not trigger a notification to the deactivated user. The admin communicates the deactivation out-of-band if needed (e.g., as part of an HR offboarding process). The user's sessions are invalidated and they cannot sign in — a notification would have no actionable value.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| User deactivated | Admin confirms deactivation and system changes user status to Deactivated (Main Flow step 6) | Actor (admin who performed the deactivation), deactivated user identity, previous status (Active), new status (Deactivated), whether session invalidation was triggered, timestamp | Email of deactivated user protected (organizational identity) |
| Deactivation blocked — self-deactivation | Admin attempts to deactivate their own account (self-deactivation failure flow) | Actor (admin who attempted self-deactivation), reason (self-deactivation), timestamp | No additional PII — actor is the same as the target |
| Deactivation blocked — last active admin | Admin attempts to deactivate the last active user with the Admin role (last admin failure flow) | Actor (admin who attempted deactivation), target user identity, reason (last active administrator), timestamp | Target email protected |
| Deactivation failed — already deactivated | User found to be already deactivated at action time (already-deactivated failure flow) | Actor (admin), target user identity, reason (already deactivated), timestamp | Target email protected |
| Deactivation failed — system error | System error during status change (system error failure flow) | Actor (admin), target user identity, reason (system error), timestamp | Target email protected |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Deactivation initiated | Admin clicks the deactivation action on a user's profile (Main Flow step 1) | Admin engagement with user lifecycle management — how often admins initiate deactivations | User lifecycle adoption, deactivation funnel entry |
| Deactivation confirmation shown | Confirmation dialog is presented to the admin (Main Flow step 4) | Deactivation reached the confirmation step — admin passed precondition checks | Deactivation funnel progression, precondition block rate |
| Deactivation confirmed | Admin confirms deactivation in the dialog (Main Flow step 5) | Admin committed to the deactivation — measures confirmation vs. cancellation ratio | Deactivation confirmation rate, confirmation-to-success rate |
| Deactivation cancelled | Admin cancels the confirmation dialog (Alternate Flow A) | Admin reconsidered — may indicate the consequences summary caused hesitation | Deactivation cancellation rate, funnel drop-off at confirmation |
| Deactivation succeeded | User status changed to Deactivated (Main Flow step 6) | Completed user offboarding — tracks platform churn and admin lifecycle management | Deactivation rate, deactivations per admin, deactivation-to-creation ratio |
| Deactivation blocked | Self-deactivation or last-admin check fails (failure flows) | Blocked deactivation — reveals admin workflow friction or misunderstanding | Block rate by reason (self vs. last admin), admin workflow patterns |

---

## Data Lifecycle

No PII or sensitive data created by this story. This story changes user status (a non-PII operational field) from Active to Deactivated. All existing PII data (name, email, phone, avatar) is retained per soft-delete policy (INV-2) — data lifecycle for those elements is defined in the creation story. The status change itself is captured in audit events with appropriate PII protection.

---

## Edge Cases & Handling

### Edge Case 1 — Double-Click on Confirm

**Scenario:** Admin clicks the confirm action in the deactivation dialog twice rapidly, potentially triggering duplicate deactivation processing.

**System Behavior:** The confirm action is disabled after the first click to prevent duplicate processing. Only one deactivation attempt is processed.

**User Experience:** The confirm action becomes non-interactive after the first click and shows a processing indicator. Once deactivation succeeds, the dialog closes and the profile refreshes to the deactivated state. If it fails, the dialog is re-displayed with the error.

### Edge Case 2 — Concurrent Deactivation by Two Admins

**Scenario:** Admin A and Admin B both view the same active user's profile and both initiate deactivation simultaneously.

**System Behavior:** The first deactivation to process succeeds — user status changes to Deactivated. The second deactivation attempt finds the user already Deactivated and is rejected.

**User Experience:** The first admin sees the success confirmation and deactivated profile. The second admin sees "This user has already been deactivated." and the profile refreshes to show the deactivated state.

### Edge Case 3 — Deactivating a User Who Is Being Edited by Another Admin

**Scenario:** Admin A is editing a user's profile (edit form open). Admin B deactivates the same user from their own session.

**System Behavior:** Admin B's deactivation succeeds normally. When Admin A submits their edit, the edit profile story's failure flow detects the user is now Deactivated and rejects the edit with "This user has been deactivated and can no longer be edited."

**User Experience:** Admin B sees the standard deactivation success. Admin A sees the deactivated-user rejection message when they try to save. This interaction is consistent with the edit profile story's existing failure flow.

### Edge Case 4 — Last-Admin Condition Changes Between Check and Confirm

**Scenario:** Two active admins exist: Alice and Bob. Admin Carol (who also has Admin role) begins deactivating Alice. The last-admin check passes (Bob and Carol also have Admin role). Between the check and Carol's confirmation, Bob is deactivated by another action — Alice is now the last active admin besides Carol.

**System Behavior:** The system re-checks the last-admin condition at the time of processing the confirmation (not only before showing the dialog). After Alice's deactivation, Carol would still be an active admin, so the deactivation proceeds. The re-check prevents the case where deactivating the target would leave zero active admins.

**User Experience:** If the re-check passes, deactivation proceeds normally. If the re-check fails (target is now the last active admin), admin sees "This user is the last active administrator. At least one active administrator is required to manage the platform." — even though the confirmation dialog was already shown.

---

## Accessibility Notes

- **Focus management:** When the confirmation dialog opens, focus moves to the dialog content (the consequences summary). After confirming and deactivation succeeds, focus moves to the success confirmation message on the refreshed profile page. After cancelling the dialog, focus returns to the deactivation action on the profile page. After a block message (self-deactivation, last admin, already deactivated), focus moves to the block message. After a system error message, focus moves to the error message.
- **Screen reader announcements:** The confirmation dialog is announced when it opens, including the consequences summary. The dialog title and content are read (e.g., "Confirm deactivation. This action is permanent..."). Success confirmation is announced on the refreshed profile page. Block messages and error messages are announced when they appear. The processing state after confirming is announced ("Deactivating user...").
- **Keyboard interaction:** The confirmation dialog is keyboard-navigable: Tab moves between confirm and cancel actions, Enter activates the focused action, Escape cancels the dialog (equivalent to the cancel action). The dialog traps focus — Tab does not move outside the dialog while it is open. Standard dialog keyboard patterns — no story-specific custom interactions.
- **Visual indicators:** The confirmation dialog clearly distinguishes the destructive action (confirm/deactivate) from the safe action (cancel) — not by color alone (label text and positioning convey the distinction). Block messages and error messages are visually distinct from informational content — not conveyed by color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can initiate deactivation from an active user's profile
- Initiating deactivation presents a confirmation dialog summarizing the consequences: permanent action, sign-in blocked, sessions ended, profile locked
- Confirming deactivation changes the user's status from Active to Deactivated
- After deactivation, all of the user's active sessions are invalidated
- After deactivation, the profile view refreshes to the deactivated state (muted styling, "Deactivated" badge, actions disabled) with a success confirmation
- Cancelling the confirmation dialog returns to the profile view with no changes
- Self-deactivation is blocked with "You cannot deactivate your own account." — the confirmation dialog is not shown
- Deactivating the last active user with the Admin role is blocked with "This user is the last active administrator. At least one active administrator is required to manage the platform." — the confirmation dialog is not shown
- If the user was deactivated by another admin since the page loaded, the action is blocked with "This user has already been deactivated." and the profile refreshes to the deactivated state
- Session invalidation failure does not revert the deactivation — deactivation is the primary action; session invalidation is best-effort with sign-in denial as the backstop
- System error during deactivation displays "Unable to deactivate user. Please try again." — no status change occurs
- Double-clicking confirm does not process duplicate deactivations
- The deactivated user's email claim is permanently reserved — the email cannot be reused for a new user (INV-1 + INV-2)
- The deactivated user's profile, roles, and group assignments are preserved but locked (enforcement handled by the deactivated-user prevention story)

## Non-Functional Acceptance Criteria

- Confirmation dialog appears within 1 second of initiating the deactivation action (including precondition checks)
- Deactivation completes within 2 seconds (user-perceived, from confirmation to profile refresh)
- Focus management follows accessibility notes — dialog content on open, success message on completion, block message on rejection
- Screen reader users can complete the entire deactivation flow (initiate, review dialog, confirm or cancel) using keyboard only
- Confirmation dialog traps focus and supports keyboard navigation (Tab, Enter, Escape)

---

## Test Scenarios

### TS-01: Deactivate Active User (Happy Path)

**Precondition:** Active user "Jane Smith" exists with Agent role. Admin "Alice" is signed in (different user). At least one other active admin exists besides Alice.

1. Alice navigates to Jane Smith's profile
2. Alice clicks the deactivation action
3. Confirmation dialog appears with consequences summary
4. Alice confirms

**Expected Result:** Jane Smith's status changes to Deactivated. Profile refreshes with "Deactivated" badge, muted styling, management actions disabled. Success confirmation displayed. Session invalidation triggered. Audit event recorded for user deactivation.

### TS-02: Confirmation Dialog Content

**Precondition:** Active user exists. Admin initiates deactivation (precondition checks pass).

1. Admin clicks the deactivation action

**Expected Result:** Confirmation dialog displays four consequence statements: (1) action is permanent and cannot be undone, (2) user will no longer be able to sign in, (3) active sessions will be ended immediately, (4) profile, roles, and groups will become read-only. Confirm and cancel actions are available.

### TS-03: Cancel Confirmation Dialog

**Precondition:** Active user exists. Admin has initiated deactivation and the confirmation dialog is displayed.

1. Admin selects cancel in the confirmation dialog

**Expected Result:** Dialog closes. No changes to user record. User remains Active. Profile view unchanged. Focus returns to the deactivation action.

### TS-04: Cancel via Escape Key

**Precondition:** Confirmation dialog is displayed.

1. Admin presses Escape

**Expected Result:** Same as TS-03 — dialog closes, no changes, focus returns to deactivation action.

### TS-05: Self-Deactivation Blocked

**Precondition:** Admin "Alice" is signed in and navigates to her own profile.

1. Alice clicks the deactivation action on her own profile

**Expected Result:** "You cannot deactivate your own account." displayed as a dismissible message. No confirmation dialog shown. No changes to any record. Audit event recorded for blocked self-deactivation.

### TS-06: Last Active Admin — Deactivation Blocked

**Precondition:** "Alice" (Admin role) and "Bob" (Admin role) are the only users with the Admin role. Bob is deactivated. Alice is the only active admin. Admin "Carol" also exists (Agent role, active) but does not have admin permissions.

1. The system processes a deactivation request targeting Alice (e.g., triggered by a race condition where another admin session existed momentarily)

**Expected Result:** "This user is the last active administrator. At least one active administrator is required to manage the platform." displayed. No confirmation dialog shown. Alice remains Active. Audit event recorded for last-admin block.

### TS-07: Not Last Admin — Deactivation Succeeds

**Precondition:** "Alice" (Admin role, active) and "Bob" (Admin role, active). Both are admins. Charlie (Agent role, active) exists.

1. Alice navigates to Bob's profile
2. Alice clicks deactivation action
3. System checks: Bob has Admin role, but Alice is also an active admin — not the last admin
4. Confirmation dialog shown
5. Alice confirms

**Expected Result:** Bob deactivated successfully. Alice remains as an active admin. System functions normally.

### TS-08: User Already Deactivated (Race Condition)

**Precondition:** Admin "Alice" loads the profile of active user "Jane Smith". Admin "Bob" deactivates Jane from another session before Alice acts.

1. Alice clicks the deactivation action on Jane's (now deactivated) profile

**Expected Result:** "This user has already been deactivated." displayed. Profile refreshes to show deactivated state. No duplicate deactivation processed.

### TS-09: System Error During Deactivation

**Precondition:** System encounters an error during status change processing.

1. Admin initiates deactivation for an active user
2. Confirmation dialog shown
3. Admin confirms
4. System error occurs during status change

**Expected Result:** "Unable to deactivate user. Please try again." displayed. User remains Active. No session invalidation triggered. Profile view remains in Active state with actions available.

### TS-10: Session Invalidation Fails — Deactivation Succeeds

**Precondition:** Active user "Jane Smith" has two active sessions. Session management layer is unavailable.

1. Admin deactivates Jane (confirmation shown and confirmed)
2. Status changes to Deactivated
3. Session invalidation request fails

**Expected Result:** Deactivation succeeds — status is Deactivated. Admin sees success confirmation and deactivated profile. No error displayed for session invalidation. Jane's existing sessions may persist until timeout, but new sign-ins are blocked.

### TS-11: User with No Active Sessions

**Precondition:** Active user "John Doe" who has never signed in (no active sessions).

1. Admin deactivates John (confirmation shown and confirmed)

**Expected Result:** Deactivation succeeds. Session invalidation is a no-op (no sessions to invalidate). Profile refreshes to deactivated state. Standard success confirmation.

### TS-12: Double-Click on Confirm

**Precondition:** Admin has initiated deactivation and the confirmation dialog is displayed.

1. Admin clicks confirm twice rapidly

**Expected Result:** Only one deactivation processed. Confirm action disabled after first click with processing indicator. User deactivated once. Standard success result.

### TS-13: Concurrent Deactivation by Two Admins

**Precondition:** Active user "Jane Smith". Admin Alice and Admin Bob both view Jane's profile and initiate deactivation.

1. Alice confirms deactivation — processes first
2. Bob confirms deactivation — processes second

**Expected Result:** Alice sees success confirmation — Jane is deactivated. Bob sees "This user has already been deactivated." — profile refreshes to deactivated state. Only one deactivation event recorded in audit.

### TS-14: Profile Reflects Deactivated State After Deactivation

**Precondition:** Active user "Jane Smith" with Agent role, member of "Support Team" group, phone number, avatar.

1. Admin deactivates Jane (full happy path)

**Expected Result:** Profile immediately displays: "Deactivated" badge with muted styling, all profile data visible (name, email, phone, avatar, roles, groups), edit and deactivation actions disabled or hidden, manage assignments link disabled or hidden. All data preserved for reference.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-02.1.01 | User records with Active status must exist to deactivate | Yes — no users to deactivate without creation |
| US-FND-02.1.03 | Profile view from which the deactivation action is initiated | Yes — deactivation is accessed from the profile view |
| EP-FND-01 (Authentication & Session Management) | Session invalidation capability to end active sessions on deactivation; sign-in denial for deactivated users as backstop | No — deactivation functions without session invalidation (sign-in denial is the primary access control); sessions expire naturally |
| EP-FND-03 (Role & Permission Management, FE-FND-03.0) | Admin role definition needed for last-admin protection check | No — the check can use the seed Admin role; if role infrastructure is unavailable, the check can be deferred |

**Constraints:**

- One-way deactivation — no reactivation workflow in prototype scope (PRD constraint)
- Soft-delete only — user records are never hard-deleted; deactivation preserves the record (INV-2)
- Email claim is permanent — deactivated user emails cannot be reused (INV-1 + INV-2)
- Self-deactivation is blocked — an admin cannot deactivate their own account (story decision)
- Last-admin protection — the system prevents deactivation of the last active user with the Admin role (story decision)
- Confirmation is required — the admin must explicitly confirm after reviewing the consequences (epic decision)
- Session invalidation is best-effort — deactivation succeeds even if session invalidation fails; sign-in denial is the backstop (story decision)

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin deactivates a user account from the profile view with explicit confirmation of consequences. Main flow: admin initiates deactivation → system checks self-deactivation and last-admin preconditions → presents confirmation dialog summarizing consequences (permanent, sign-in blocked, sessions ended, profile locked) → admin confirms → status changed to Deactivated → session invalidation triggered (fire-and-forget) → profile refreshes to deactivated state with success confirmation. 2 alternate flows (cancel confirmation, user with no active sessions). 5 failure flows (self-deactivation blocked, last active admin blocked, user already deactivated race condition, system error, session invalidation failure — deactivation still succeeds). No input fields or validation rules (action-based, not form-based). 1 state transition (Active → Deactivated). No notifications (deactivation communicated out-of-band). 5 audit events (deactivation succeeded, self-deactivation blocked, last admin blocked, already deactivated, system error). 6 analytics events (initiated, confirmation shown, confirmed, cancelled, succeeded, blocked). No PII created (status is non-PII; existing PII retained per INV-2). 4 edge cases (double-click, concurrent deactivation, user being edited by another admin, last-admin condition changes between check and confirm). 14 test scenarios. Key decisions: self-deactivation prevention (admin cannot deactivate own account), last-admin protection (at least one active admin required), confirmation includes full consequences summary, no deactivation notification to user, post-deactivation stays on profile page, session invalidation is best-effort with sign-in denial as backstop. 16/16 quality checklist passed.
