# Story Title & Metadata

**Story ID:** US-FND-01.1.05
**Epic:** Authentication & Session Management (EP-FND-01)
**Feature:** Sign-In & Session Management (FE-FND-01.1)

**Story Type:** System-Automation
**Primary Actor:** System
**Secondary Actors (if any):** All Users (indirect — experience session expiry when returning after inactivity)

---

# User Story

As the **System**,
I want **to expire a user's authenticated session when the inactivity timeout elapses — ending the session and requiring re-authentication on the user's next interaction**,
So that **unattended sessions do not remain valid indefinitely, reducing the risk of unauthorized access from abandoned browser sessions while providing a clear re-authentication path when the user returns**.

**Success Definition:**
When 30 minutes pass without any authenticated request from a session, that session is expired. The user's next request is denied, the session is permanently ended, and the user is directed to sign in again with a clear expiry message. The expiry is recorded as a distinct audit event for security monitoring.

---

# Preconditions

- User has an active authenticated session with a tracked last-activity time (established by the sign-in story, maintained by the session maintenance story)
- The session has not been invalidated by sign-out or force logout
- More than 30 minutes have elapsed since the session's last authenticated request

---

# Out of Scope / Not Covered

- Session validation and inactivity timer reset on each request — handled by the session maintenance story; this story defines what happens when the timer has already elapsed
- Session issuance — handled by the sign-in story
- User-initiated sign-out — handled by the sign-out story
- Admin-initiated force logout — handled by the force logout story
- Proactive session expiry warning or countdown — not in PRD scope; expiry is detected on the next request, not pushed to the user in real time
- Configurable inactivity timeout — fixed at 30 minutes for prototype scope (epic decision)

---

# Functional Description

## Main Flow (Happy Path)

1. A session has been idle — no authenticated requests have been made for more than 30 minutes since the last activity
2. User returns and makes a request (navigating to a page, submitting a form, loading data)
3. System checks the session's last-activity time against the 30-minute inactivity threshold — the threshold has been exceeded
4. System expires the session — the session is permanently ended and cannot be used for any further requests
5. System denies the current request — the user is treated as unauthenticated
6. System directs the user to the sign-in page
7. System displays the message: "Your session has expired. Please sign in again."

**End State:**
- The session is permanently expired — it cannot be resumed or reactivated
- The user is on the sign-in page with the expiry message displayed
- The user can sign in again immediately to start a new session
- An audit event records that the session expired due to inactivity
- Any unsaved work from the expired session is not recoverable by the system

---

## Alternate Flows (Valid Variations)

No alternate flows. Session expiry behavior is identical regardless of the user's role, the type of request that triggered detection, how long past 30 minutes the user was idle, or which device the session was on. The system always expires the session, denies the request, and directs to sign-in with the expiry message.

---

## Failure & Recovery Flows

No failure flows specific to this story. The ability to check last-activity time and determine expiry is part of session validation — if session validation is temporarily unavailable, the session maintenance story's fail-closed behavior applies (request denied, user directed to sign-in with "Unable to verify your session. Please sign in again."). This story does not introduce additional failure scenarios beyond what session validation already handles.

---

## Field Definitions

No user-facing fields. Session expiry is a system-automated lifecycle transition with no user input.

---

## Validation Rules

No validation rules. Session expiry is a system behavior, not a user input validation.

---

## Limits & Thresholds

| Item | Limit | Scope | System Behavior When Exceeded |
|---|---|---|---|
| Session inactivity timeout | 30 minutes | Per session | Session is expired on the next request; user must re-authenticate |

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| Active session (idle) | Expired session | More than 30 minutes elapsed since last authenticated request, detected on the user's next interaction | User's request is denied; directed to sign-in page with "Your session has expired. Please sign in again." |

Note: The transition from Active (idle) to Expired is a one-way permanent transition. An expired session cannot return to Active — the user must sign in again to obtain a new session.

---

## Notifications

No notifications in this story. Session expiry does not trigger email or in-app notifications. The expiry message on the sign-in page is the user's indication that their session ended due to inactivity.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Session expired (inactivity) | System expires a session because the 30-minute inactivity threshold was exceeded (Main Flow step 4) | User identity associated with the expired session, timestamp of session expiry, timestamp of last activity (to calculate idle duration), expiry reason ("inactivity timeout") | User identity is an organizational identifier. No sensitive data beyond what the session already contained. |

Note: The "inactivity timeout" expiry reason distinguishes this event from sign-out (user-initiated) and force logout (admin-initiated). These are different security signals — an inactivity expiry may indicate an unattended workstation, while sign-out and force logout are intentional actions.

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Session expired (inactivity) | System expires a session due to inactivity timeout (Main Flow step 4) | Engagement signal — user stopped interacting with the platform without signing out, indicating either a natural end of work or abandonment mid-task | Session duration distribution, idle-to-expiry frequency, sign-out vs. expiry ratio (intentional exit vs. timeout), time-of-day expiry patterns |

---

## Data Lifecycle

No new PII or sensitive data created by this story. The session record was created by the sign-in story. Expiry changes the session's state to expired — the session record's retention and cleanup are governed by the sign-in story's data lifecycle. This story does not create, modify, or delete PII.

---

## Edge Cases & Handling

### Edge Case 1 — Unsaved Work Lost at Expiry

**Scenario:** User was filling out a form (e.g., creating an incident, editing a user profile), became idle for more than 30 minutes mid-form, then submitted the form.

**System Behavior:** The session is expired. The form submission is denied like any other request — the system does not distinguish between navigation requests and data submission requests. The unsaved form data is not captured or recoverable by the system.

**User Experience:** The user is directed to the sign-in page with the expiry message. After re-authenticating, they start a new session but must re-enter the form data. The system provides no mechanism to recover the in-progress work from the expired session.

### Edge Case 2 — Multiple Browser Tabs Sharing One Session

**Scenario:** User has multiple browser tabs open, all sharing the same session. User goes idle across all tabs for more than 30 minutes.

**System Behavior:** All tabs share the same session with the same last-activity time. The first tab to make a request after the inactivity threshold triggers expiry detection. The session is expired. Subsequent requests from other tabs encounter the same expired session.

**User Experience:** The first tab to interact shows the expiry message. Other tabs show the expiry message when they next interact (or on their next background data refresh). The user signs in once to get a new session — all tabs can then use the new session.

### Edge Case 3 — No Proactive Expiry Notification

**Scenario:** User is idle. The 30-minute mark passes. The user has not made any request.

**System Behavior:** The session becomes expired in terms of elapsed time, but no server-side action occurs at the 30-minute mark. There is no real-time push to the user's browser. The session's expired status is detected lazily — only when the next request arrives.

**User Experience:** The user sees no countdown, no warning, and no notification that the session has expired. The platform appears unchanged until the user interacts. On their next interaction, they discover the session has expired and are directed to sign-in.

### Edge Case 4 — Very Long Idle Period

**Scenario:** User closes their laptop lid and returns hours or days later. The browser tab is still open.

**System Behavior:** Identical to the standard expiry flow. The session expired after 30 minutes of inactivity — the additional idle time does not change the behavior. The user's first request triggers the same expiry detection and produces the same result.

**User Experience:** The user sees the expiry message and signs in again. No additional messaging about how long they were away. The experience is identical whether the user was idle for 31 minutes or 3 days.

### Edge Case 5 — Expired Session vs. Invalidated Session — User Experience Difference

**Scenario:** User encounters the sign-in page after session expiry vs. after sign-out or force logout.

**System Behavior:** Expired sessions show "Your session has expired. Please sign in again." Invalidated sessions (sign-out or force logout) do not show this message — the user is simply on the sign-in page. These are distinguishable from the user's perspective.

**User Experience:** The expiry message helps the user understand why they were interrupted — they were idle too long. After sign-out, no explanation is needed (the user chose to sign out). After force logout, the user arrives at a clean sign-in page (the force logout story may define additional messaging).

---

## Accessibility Notes

No user-facing interaction specific to this story — session expiry is a system-automated lifecycle transition. The sign-in page display with the expiry message ("Your session has expired. Please sign in again.") follows the sign-in page's accessibility patterns defined in the sign-in story: focus management on the message, screen reader announcement of the expiry message, standard keyboard navigation on the sign-in form.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- A session that has been idle for more than 30 minutes is expired on the user's next request
- The expired session is permanently ended — it cannot be resumed or reactivated
- The user is directed to the sign-in page with the message "Your session has expired. Please sign in again."
- The user can sign in immediately after expiry to start a new session
- The expiry message is distinguishable from the sign-in page without a message (after sign-out or force logout)
- An audit event is recorded with the user's identity, expiry timestamp, last-activity timestamp, and reason "inactivity timeout"
- The audit event for inactivity expiry is distinct from sign-out and force logout audit events
- Session expiry applies identically regardless of user role, device, or type of request
- Multiple concurrent sessions for the same user expire independently — activity on one session does not prevent another session from expiring
- Unsaved work at the time of expiry is not recoverable — the system does not attempt to preserve in-progress data from expired sessions

## Non-Functional Acceptance Criteria

- Session expiry detection adds no perceptible delay beyond normal session validation — the user experiences immediate redirection to sign-in
- The expiry message is displayed clearly on the sign-in page without requiring additional user action to view it

---

## Test Scenarios

### TS-01: Session Expires After 30 Minutes of Inactivity (Happy Path)

**Precondition:** User is signed in with an active session. Last activity was more than 30 minutes ago.

1. User makes a request (navigates to a page)
2. System detects the session has exceeded the 30-minute inactivity threshold
3. System expires the session

**Expected Result:** Request denied. User directed to sign-in page with "Your session has expired. Please sign in again." Audit event recorded with reason "inactivity timeout."

### TS-02: User Signs In Again After Expiry

**Precondition:** User's session has just expired. User is on the sign-in page with the expiry message.

1. User enters email and password
2. User submits sign-in

**Expected Result:** Sign-in succeeds (per the sign-in story). New session issued. User enters the platform. The expiry message is no longer visible. Previous expired session remains expired — it is not reactivated.

### TS-03: Inactivity Timer Was Reset Before Expiry

**Precondition:** User signed in. Made a request at T+0. Made another request at T+20 min. Now at T+45 min (25 min since last request).

1. User makes a request at T+45

**Expected Result:** Session is still valid — only 25 minutes since last activity (T+20), not 30. Request succeeds. Timer resets. This confirms the rolling window behavior established by the session maintenance story.

### TS-04: Session Expires — 31 Minutes Since Last Activity

**Precondition:** User signed in. Last request was exactly 31 minutes ago.

1. User makes a request

**Expected Result:** Session expired (31 > 30 minutes). Request denied. User directed to sign-in with expiry message.

### TS-05: Form Submission After Session Expiry

**Precondition:** User was filling out a form. Session has been idle for more than 30 minutes (user was composing offline or walked away).

1. User submits the form

**Expected Result:** Session expired. Form submission denied — data is not saved. User directed to sign-in page with expiry message. After re-authenticating, the form data is not recoverable.

### TS-06: Multiple Tabs — First Tab Triggers Expiry

**Precondition:** User has tabs A and B open, sharing the same session. Session has been idle for more than 30 minutes.

1. User interacts with tab A — session expiry detected
2. User then interacts with tab B

**Expected Result:** Tab A shows expiry message (sign-in page). Tab B also encounters the expired session — shows the same expiry message. User signs in once; new session is available to both tabs.

### TS-07: Multiple Sessions — Independent Expiry

**Precondition:** User is signed in on laptop (Session A, last activity 35 min ago) and phone (Session B, last activity 10 min ago).

1. User makes a request on laptop

**Expected Result:** Session A is expired (35 > 30 minutes). Laptop request denied with expiry message. Session B is unaffected (only 10 minutes idle). Phone requests continue to work.

### TS-08: Very Long Idle Period

**Precondition:** User signed in, then closed the browser. Returns 24 hours later and opens the same tab.

1. User interacts with the page

**Expected Result:** Session expired (24 hours >> 30 minutes). Request denied. User directed to sign-in with expiry message. Behavior is identical to a 31-minute expiry.

### TS-09: Expiry Message vs. No Message After Sign-Out

**Precondition:** Two scenarios — (A) session expired from inactivity, (B) user signed out.

1. Scenario A: User's session expires → user arrives at sign-in page
2. Scenario B: User signs out → user arrives at sign-in page

**Expected Result:** Scenario A shows "Your session has expired. Please sign in again." Scenario B does not show this message. The two scenarios are visually distinguishable.

### TS-10: Audit Event Captures Correct Expiry Information

**Precondition:** User "agent@example.com" signed in. Session has been idle for 35 minutes.

1. User makes a request — session expires

**Expected Result:** Audit event recorded with: user identity "agent@example.com", expiry timestamp, last-activity timestamp (35 minutes before expiry), reason "inactivity timeout." Event is distinct from sign-out and force logout audit events.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-01.1.01 | A session must have been issued by the sign-in story — this story expires that session | Yes — no session to expire without sign-in |
| US-FND-01.1.04 | Session maintenance tracks last-activity time on each request — this story evaluates that time against the 30-minute threshold | Yes — cannot determine inactivity without tracked last-activity time |

**Constraints:**

- 30-minute fixed inactivity timeout — not configurable in prototype scope (epic decision)
- Lazy expiry — the session's expired status is detected on the next request, not proactively pushed at the 30-minute mark
- Expired sessions are permanently ended — no resumption or reactivation
- Session expiry does not check or depend on account status — a deactivated user's session expires the same way as an active user's session
- No proactive expiry warning — no countdown or notification before expiry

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

- **2026-03-01 – v1.0 – Product Lead –** Initial story elaboration. System-automation story: system expires a session when the 30-minute inactivity threshold is exceeded, detected lazily on the user's next request. Main flow: user returns after 30+ minutes idle → session expired permanently → request denied → user directed to sign-in page with "Your session has expired. Please sign in again." → user can sign in immediately for a new session. No alternate flows (uniform behavior). No story-specific failure flows (session validation failures handled by session maintenance story). No fields, no validation rules. 1 limit (30-minute inactivity timeout). 1 state transition (active idle → expired, permanent, one-way). 1 audit event (session expired with inactivity timeout reason, distinct from sign-out and force logout). 1 analytics event (session expiry for engagement analysis). No PII created. 5 edge cases (unsaved work lost, multiple tabs, no proactive notification, very long idle period, expiry vs. invalidation message difference). 10 test scenarios. 16/16 quality checklist passed.
