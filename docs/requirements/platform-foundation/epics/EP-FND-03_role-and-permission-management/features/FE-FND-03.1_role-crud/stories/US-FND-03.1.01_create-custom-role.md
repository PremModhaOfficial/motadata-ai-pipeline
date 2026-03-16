# Story Title & Metadata

**Story ID:** US-FND-03.1.01
**Epic:** Role & Permission Management (EP-FND-03)
**Feature:** Role CRUD (FE-FND-03.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** None

---

# User Story

As a **Platform Admin**,
I want **to create a custom role with a name and description**,
So that **I can define roles tailored to my organization's structure and assign them to users and groups with specific permissions — beyond what the seed roles provide**.

**Success Definition:**
A new custom role exists with the specified name and description, is immediately available for permission assignment and user/group assignment, and appears in the role list as a Custom, Active role.

---

# Preconditions

- Actor is authenticated and has Platform Admin role (or equivalent permissions for role management)
- Platform is initialized with seed roles (FE-FND-03.0 completed)
- Role management area is accessible

---

# Out of Scope / Not Covered

- Assigning permissions to the newly created role — handled by the permission assignment feature; this story creates the role entity only
- Assigning the newly created role to users or groups — handled by User Management and Group Management epics
- Creating seed roles — seed roles are created during platform initialization, not through this flow

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin initiates role creation from the role management area
2. System presents the role creation form with name and description fields
3. Admin enters a role name and optionally a description
4. Admin submits the creation request
5. System validates the role name: required, unique across all roles (active and deactivated), within length constraints, allowed characters only
6. System auto-trims leading and trailing whitespace from both name and description before validation and storage
7. System creates the role with Custom type, Active status, and zero permissions
8. System displays a success confirmation: "Role '[role name]' created successfully."
9. System navigates to the newly created role's detail view, encouraging the admin to assign permissions next

**End State:**
- New custom role exists with the specified name and description
- Role has Custom type, Active status, and zero permission assignments
- Role appears in the role list and is available as a target for permission assignment (via the permission assignment feature) and user/group assignment (via User Management and Group Management)

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Name Only (No Description)

**Trigger Condition:**
- Admin provides a role name but leaves the description field empty

**Flow:**
1. Admin enters role name, leaves description empty
2. Admin submits
3. System validates name (same checks as main flow)
4. System creates role with the provided name and empty description

**End State:**
- Role created successfully with empty description
- Description can be added later via the edit role story

---

## Failure & Recovery Flows

### Failure Scenario — Duplicate Role Name

**Trigger Condition:**
- Admin enters a role name that already exists (matches an active or deactivated role's current name, case-insensitive)

**System Behavior (Functional):**
- System detects the name conflict during validation
- Creation is blocked — no role is created

**User Experience (User-Facing):**
- Error message displayed inline below the name field: "A role with this name already exists."
- If the duplicate is a deactivated role, the error message adds: "A deactivated role with this name exists. Reactivate it or choose a different name."
- Form retains the admin's input — admin can modify and resubmit

**Recovery / Retry Behavior:**
- Admin changes the role name to a unique value and resubmits
- Alternatively, admin navigates to the existing role (active or deactivated) to reactivate or rename it

### Failure Scenario — Validation Errors

**Trigger Condition:**
- Admin submits with an empty name, a name that is too short or too long, or a name containing invalid characters

**System Behavior (Functional):**
- System blocks creation and highlights the validation failure

**User Experience (User-Facing):**
- Appropriate validation error displayed inline below the name field (see Validation Rules table)
- Form retains input — admin can correct and resubmit

**Recovery / Retry Behavior:**
- Admin corrects the invalid field and resubmits

### Failure Scenario — System Error During Creation

**Trigger Condition:**
- System encounters an unexpected error while creating the role (e.g., data store unavailable)

**System Behavior (Functional):**
- Creation fails — no role is created
- Error is logged for operational troubleshooting

**User Experience (User-Facing):**
- Message displayed as a form-level banner: "Something went wrong. Please try again."
- Form retains the admin's input

**Recovery / Retry Behavior:**
- Admin retries the submission
- If the error persists, admin contacts support or waits for the system issue to be resolved

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Role Name | Text | Yes | 2–100 characters | None | Letters (any script), numbers, spaces, hyphens (-), parentheses (()), ampersand (&), forward slash (/) | Auto-trimmed. Uniqueness checked case-insensitively across all roles (active and deactivated). |
| Role Description | Text | No | Max 500 characters | Empty | Any printable characters | Auto-trimmed. |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Role Name | Name is empty or blank after trimming | "Role name is required." | Inline below field |
| V-02 | Role Name | Name is fewer than 2 characters after trimming | "Role name must be at least 2 characters." | Inline below field |
| V-03 | Role Name | Name contains characters outside the allowed set | "Role name can only contain letters, numbers, spaces, hyphens, parentheses, ampersand, and forward slash." | Inline below field |
| V-04 | Role Name | A role with the same name (case-insensitive) already exists and is active | "A role with this name already exists." | Inline below field |
| V-05 | Role Name | A role with the same name (case-insensitive) already exists and is deactivated | "A deactivated role with this name exists. Reactivate it or choose a different name." | Inline below field |

### Validation Timing

- **On blur (client-side):** V-01 (required), V-02 (minimum length), V-03 (allowed characters)
- **On blur (server-side):** V-04, V-05 (uniqueness check)
- **On submit:** All validation rules execute as a final gate, regardless of prior blur validation

---

## Limits & Thresholds

No system-level limits apply to role creation. The prototype does not impose a maximum number of roles.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| Role does not exist | Active (Custom) | Admin submits valid role creation | New role appears in role list with Custom type, Active status, zero assignments, zero permissions |

---

## Notifications

No notifications in this story. Role creation is an admin-only configuration action that does not trigger notifications to other users.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Custom role created | Admin successfully creates a new role | Actor (admin identity), role name, role type (Custom), role status (Active), timestamp | No PII — role names are organizational configuration data |
| Role creation failed — duplicate name | Admin attempts to create a role with a duplicate name | Actor (admin identity), attempted role name, conflicting role identity, timestamp | No PII |
| Role creation failed — system error | Unexpected error during role creation | Actor (admin identity), attempted role name, error context, timestamp | No PII |

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Custom role created | Admin successfully creates a new custom role | Organizational complexity — admin is customizing access control beyond seed roles | Custom role adoption rate, number of custom roles per platform instance |
| Role creation attempted | Admin opens the role creation form | Interest in role customization — admin is exploring custom roles | Role creation funnel (opened form → submitted → succeeded) |

---

## Data Lifecycle

No PII or sensitive data created by this story. Role name and description are organizational configuration data, not personal data.

---

## Edge Cases & Handling

### Edge Case 1 — Name Matches a Deactivated Role

**Scenario:** Admin tries to create a custom role named "Ticket Reviewer", but a deactivated custom role with that name already exists.

**System Behavior:** Uniqueness check detects the conflict (spans active and deactivated roles). Creation is blocked.

**User Experience:** Specific error message: "A deactivated role with this name exists. Reactivate it or choose a different name." Admin can navigate to the deactivated role and reactivate it, or choose a different name for the new role.

### Edge Case 2 — Name Matches a Seed Role's Original Name After Rename

**Scenario:** Admin previously renamed the "Agent" seed role to "Support Engineer". Admin now tries to create a custom role named "Agent".

**System Behavior:** Uniqueness check compares against current role names. No role is currently named "Agent" (the seed role's current name is "Support Engineer"). Creation succeeds.

**User Experience:** Custom role "Agent" is created successfully. It coexists with the seed role now named "Support Engineer". The type indicator (Seed vs Custom) distinguishes them.

### Edge Case 3 — Rapid Double Submission

**Scenario:** Admin clicks the submit button twice rapidly, potentially sending two creation requests for the same role name.

**System Behavior:** The first request creates the role. The second request encounters the uniqueness check and is rejected (role with that name now exists).

**User Experience:** Admin sees the success confirmation from the first request. The second request's duplicate-name error is suppressed since the first request already succeeded and the admin was navigated to the role detail view. No duplicate role is created.

### Edge Case 4 — Role Name with Only Whitespace

**Scenario:** Admin enters a role name consisting entirely of spaces or whitespace characters.

**System Behavior:** Auto-trim removes all whitespace. The resulting name is empty. V-01 (required) fires.

**User Experience:** Error message: "Role name is required." Admin must enter a meaningful name.

---

## Accessibility Notes

- **Focus management:** After successful creation, focus moves to the role detail view heading (newly created role). After a validation error, focus moves to the first field with an error.
- **Screen reader announcements:** Success message "Role '[role name]' created successfully" is announced. Validation errors are announced when they appear inline.
- **Keyboard interaction:** Standard form navigation (Tab between fields, Enter to submit). No story-specific keyboard patterns beyond standard.
- **Visual indicators:** Validation error states use both color and icon/text to indicate errors — not color alone. Active/deactivated status uses text labels, not color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can create a new custom role by providing a name and optional description
- The created role has Custom type, Active status, and zero permission assignments
- Role name must be unique across all roles (active and deactivated), checked case-insensitively
- Role name is required, must be 2–100 characters, and only contain allowed characters (letters, numbers, spaces, hyphens, parentheses, ampersand, forward slash)
- Leading and trailing whitespace is auto-trimmed from both name and description
- Duplicate name against an active role shows "A role with this name already exists."
- Duplicate name against a deactivated role shows "A deactivated role with this name exists. Reactivate it or choose a different name."
- After successful creation, the system navigates to the new role's detail view with a success confirmation
- The newly created role immediately appears in the role list with Custom type and Active status
- The newly created role is immediately available for permission assignment and user/group assignment
- Role creation with a name that matches a renamed seed role's original name succeeds (uniqueness checks current names only)
- A role can be created with name only (no description) — description defaults to empty

## Non-Functional Acceptance Criteria

- Role creation completes and confirms within 2 seconds (user-perceived)
- Uniqueness check on blur completes within 1 second
- Form is fully navigable by keyboard
- Validation errors are perceivable without relying on color alone

---

## Test Scenarios

### TS-01: Create Role with Name and Description (Happy Path)

**Precondition:** Admin is authenticated. No role named "Incident Manager" exists.

1. Admin opens role creation form
2. Admin enters name "Incident Manager" and description "Manages incident lifecycle and escalations"
3. Admin submits

**Expected Result:** Role "Incident Manager" created with Custom type, Active status, zero permissions. Success message displayed. Admin is on the role detail view. Role appears in the role list.

### TS-02: Create Role with Name Only (No Description)

**Precondition:** Admin is authenticated. No role named "Reviewer" exists.

1. Admin opens role creation form
2. Admin enters name "Reviewer", leaves description empty
3. Admin submits

**Expected Result:** Role "Reviewer" created with empty description. All other attributes same as TS-01.

### TS-03: Duplicate Name — Active Role

**Precondition:** An active role named "Agent" exists (seed role).

1. Admin opens role creation form
2. Admin enters name "Agent"
3. Admin tabs out of name field (blur)

**Expected Result:** Inline error: "A role with this name already exists." On submit, creation is blocked.

### TS-04: Duplicate Name — Deactivated Role

**Precondition:** A deactivated custom role named "Ticket Reviewer" exists.

1. Admin opens role creation form
2. Admin enters name "Ticket Reviewer"
3. Admin tabs out of name field

**Expected Result:** Inline error: "A deactivated role with this name exists. Reactivate it or choose a different name." Creation is blocked.

### TS-05: Duplicate Name — Case-Insensitive

**Precondition:** An active role named "Admin" exists.

1. Admin enters name "admin" (lowercase)
2. Admin tabs out

**Expected Result:** Inline error: "A role with this name already exists." Case-insensitive match detected.

### TS-06: Name After Seed Role Rename

**Precondition:** Seed role "Agent" was renamed to "Support Engineer". No other role is named "Agent".

1. Admin enters name "Agent"
2. Admin submits

**Expected Result:** Role "Agent" created successfully as a Custom role. No conflict — "Agent" is not a current role name.

### TS-07: Empty Name

**Precondition:** Admin is on role creation form.

1. Admin leaves name field empty
2. Admin tabs out

**Expected Result:** Inline error: "Role name is required."

### TS-08: Name Too Short

**Precondition:** Admin is on role creation form.

1. Admin enters name "A" (1 character)
2. Admin tabs out

**Expected Result:** Inline error: "Role name must be at least 2 characters."

### TS-09: Name with Invalid Characters

**Precondition:** Admin is on role creation form.

1. Admin enters name "Role@#1"
2. Admin tabs out

**Expected Result:** Inline error: "Role name can only contain letters, numbers, spaces, hyphens, parentheses, ampersand, and forward slash."

### TS-10: Whitespace-Only Name

**Precondition:** Admin is on role creation form.

1. Admin enters name "   " (spaces only)
2. Admin tabs out

**Expected Result:** Name is auto-trimmed to empty. Inline error: "Role name is required."

### TS-11: Name with Leading/Trailing Whitespace

**Precondition:** No role named "Team Lead" exists.

1. Admin enters name "  Team Lead  " (leading/trailing spaces)
2. Admin submits

**Expected Result:** Name auto-trimmed to "Team Lead". Role created successfully with trimmed name.

### TS-12: System Error During Creation

**Precondition:** Admin entered valid role data. System encounters an error during creation.

1. Admin submits valid role creation
2. System error occurs

**Expected Result:** Form-level banner: "Something went wrong. Please try again." Form retains admin's input. No role created. Admin can retry.

### TS-13: Rapid Double Submission

**Precondition:** No role named "Quick Role" exists.

1. Admin enters name "Quick Role"
2. Admin clicks submit twice rapidly

**Expected Result:** Exactly one role "Quick Role" is created. No duplicate. Admin sees success confirmation.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| FE-FND-03.0 (Seed Roles) | Platform must be initialized with seed roles and entity-action catalog | Yes — role management requires seed roles to exist |

**Constraints:**

- Role name uniqueness enforced across all roles, active and deactivated (FE-FND-03.1 Decision 2)
- Newly created roles start with zero permissions — admin must assign via the permission assignment feature
- Flat roles — no hierarchy or parent-child relationship between roles (INV-4)
- Custom type is assigned automatically — admin does not choose role type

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

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin creates a custom role with name and optional description. 2 fields (Role Name: required, 2–100 chars, unique case-insensitively across all roles; Role Description: optional, max 500 chars). 5 validation rules with timing (blur client-side for format, blur server-side for uniqueness, submit as final gate). Differentiated error messages for active vs deactivated duplicate names. Main flow: create → validate → confirm → navigate to role detail. 1 alternate flow (name only). 3 failure flows (duplicate name, validation errors, system error). Auto-trim on both fields. 3 audit events (created, duplicate failed, system error). 2 analytics events (creation funnel). No PII. 4 edge cases (deactivated name match, seed role rename reuse, double submission, whitespace-only name). 13 test scenarios. 16/16 quality checklist passed.
