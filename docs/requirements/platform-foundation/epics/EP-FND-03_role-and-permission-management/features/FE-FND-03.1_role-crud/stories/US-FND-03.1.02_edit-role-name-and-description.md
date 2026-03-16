# Story Title & Metadata

**Story ID:** US-FND-03.1.02
**Epic:** Role & Permission Management (EP-FND-03)
**Feature:** Role CRUD (FE-FND-03.1)

**Story Type:** User-Facing
**Primary Actor:** Platform Admin
**Secondary Actors (if any):** None

---

# User Story

As a **Platform Admin**,
I want **to edit a role's name and description**,
So that **I can keep role definitions accurate as organizational terminology evolves — including renaming seed roles to match my organization's language — without affecting the role's permissions, assignments, or protected status**.

**Success Definition:**
The role's name and/or description are updated, the change is reflected everywhere the role is referenced (role list, user assignments, group assignments), and all existing permissions and assignments remain intact.

---

# Preconditions

- Actor is authenticated and has Platform Admin role (or equivalent permissions for role management)
- The role to be edited exists (seed or custom, active or deactivated)
- Role management area is accessible

---

# Out of Scope / Not Covered

- Modifying a role's permissions — handled by the permission assignment feature; this story edits identity (name/description) only
- Changing a role's status (active/deactivated) — handled by the deactivate role story
- Changing a role's type (Seed/Custom) — type is system-assigned and immutable
- Changing a role's protected flag — protected flag is permanent for seed roles and cannot be set on custom roles

---

# Functional Description

## Main Flow (Happy Path)

1. Platform Admin selects a role from the role list or opens a role's detail view
2. System displays the role's current name and description as editable fields, along with read-only context (role type, status, protected flag)
3. Admin modifies the name and/or description
4. Admin saves the changes
5. System auto-trims leading and trailing whitespace from both fields before validation
6. System validates the name: required, unique across all other roles (case-insensitive, excluding this role), within length constraints, allowed characters only
7. System updates the role's name and/or description
8. System displays a success confirmation: "Role '[new role name]' updated successfully."
9. Updated name and description are immediately reflected in the role list, user assignment views, group assignment views, and anywhere else the role is referenced

**End State:**
- Role's name and/or description are updated
- All existing permissions remain unchanged
- All existing user and group assignments remain unchanged — they now reference the updated name
- Role type, status, and protected flag are unchanged

---

## Alternate Flows (Valid Variations)

### Alternate Flow A — Edit Description Only

**Trigger Condition:**
- Admin modifies the description but leaves the name unchanged

**Flow:**
1. Admin changes description only
2. Admin saves
3. System validates the name (unchanged — passes uniqueness since it's the same role)
4. System updates the description

**End State:**
- Description updated. Name unchanged. No uniqueness check conflict possible.

### Alternate Flow B — Edit a Deactivated Role

**Trigger Condition:**
- The role being edited has Deactivated status

**Flow:**
1. Admin opens a deactivated role's detail view
2. System displays the role with editable name and description, along with a status indicator showing "Deactivated"
3. Admin modifies name and/or description
4. Admin saves
5. System validates and updates (same as main flow)

**End State:**
- Deactivated role's name and/or description are updated. Status remains Deactivated. If the role is later reactivated, it uses the updated name and description.

### Alternate Flow C — No Changes Made

**Trigger Condition:**
- Admin opens the edit view but saves without making any modifications

**Flow:**
1. Admin opens role for editing
2. Admin saves without changing any fields
3. System detects no changes
4. System does not perform an update — no audit event recorded

**End State:**
- Role is unchanged. No success message. No audit event. Admin returns to the previous view.

### Alternate Flow D — Edit a Seed Role's Name

**Trigger Condition:**
- Admin edits a seed role (e.g., renames "Agent" to "Support Engineer")

**Flow:**
1. Admin selects the "Agent" seed role
2. System displays the role with editable name and description, read-only type indicator showing "Seed", and a note that the role is protected from deletion
3. Admin changes name to "Support Engineer" and updates description
4. Admin saves
5. System validates (same rules — uniqueness checked against all other roles)
6. System updates the seed role's name and description

**End State:**
- Seed role is now named "Support Engineer" with updated description. Seed type and protected flag are unchanged. All users assigned this role see the new name. The role's seed identity is preserved (not tied to the display name). The original name "Agent" is now available for other roles.

---

## Failure & Recovery Flows

### Failure Scenario — Duplicate Role Name

**Trigger Condition:**
- Admin changes a role's name to one that already exists on another role (active or deactivated, case-insensitive)

**System Behavior (Functional):**
- System detects the name conflict during validation (excludes the current role from the uniqueness check)
- Update is blocked — role is not modified

**User Experience (User-Facing):**
- Error message displayed inline below the name field: "A role with this name already exists."
- If the duplicate is a deactivated role: "A deactivated role with this name exists. Reactivate it or choose a different name."
- Form retains the admin's input — admin can modify and resubmit

**Recovery / Retry Behavior:**
- Admin chooses a different name and resubmits

### Failure Scenario — Validation Errors

**Trigger Condition:**
- Admin clears the name field (empty), enters a name that is too short, or enters invalid characters

**System Behavior (Functional):**
- System blocks the update and highlights the validation failure

**User Experience (User-Facing):**
- Appropriate validation error displayed inline below the name field (see Validation Rules table)
- Form retains input — admin can correct and resubmit

**Recovery / Retry Behavior:**
- Admin corrects the field and resubmits

### Failure Scenario — System Error During Update

**Trigger Condition:**
- System encounters an unexpected error while saving the role update

**System Behavior (Functional):**
- Update fails — role is not modified
- Error is logged for operational troubleshooting

**User Experience (User-Facing):**
- Message displayed as a form-level banner: "Something went wrong. Please try again."
- Form retains the admin's input

**Recovery / Retry Behavior:**
- Admin retries the save
- If the error persists, admin contacts support

### Failure Scenario — Concurrent Edit Conflict

**Trigger Condition:**
- Two admins edit the same role simultaneously. One saves first, then the other attempts to save.

**System Behavior (Functional):**
- The first save succeeds normally
- The second save detects that the role was modified since it was loaded

**User Experience (User-Facing):**
- Message displayed as a form-level banner: "This role was updated by another admin. Please refresh and try again."
- Admin's unsaved changes are shown alongside the conflict notification

**Recovery / Retry Behavior:**
- Admin refreshes the role to see the latest state, then reapplies their changes and saves

---

## Field Definitions

| Field | Type | Required | Field Length | Default | Allowed Characters | Behavior |
|---|---|---|---|---|---|---|
| Role Name | Text | Yes | 2–100 characters | Pre-populated with current name | Letters (any script), numbers, spaces, hyphens (-), parentheses (()), ampersand (&), forward slash (/) | Auto-trimmed. Uniqueness checked case-insensitively across all other roles (excluding this role). |
| Role Description | Text | No | Max 500 characters | Pre-populated with current description | Any printable characters | Auto-trimmed. |

**Read-only context displayed alongside editable fields:**

| Field | Value | Purpose |
|---|---|---|
| Role Type | Seed or Custom | Informs admin whether this is a platform-provided or admin-created role |
| Role Status | Active or Deactivated | Informs admin of current status |
| Protected | Yes or No | Indicates whether the role is protected from deletion (seed roles only) |

---

## Validation Rules

| Rule | Applies To | Condition | Error Message | Display |
|---|---|---|---|---|
| V-01 | Role Name | Name is empty or blank after trimming | "Role name is required." | Inline below field |
| V-02 | Role Name | Name is fewer than 2 characters after trimming | "Role name must be at least 2 characters." | Inline below field |
| V-03 | Role Name | Name contains characters outside the allowed set | "Role name can only contain letters, numbers, spaces, hyphens, parentheses, ampersand, and forward slash." | Inline below field |
| V-04 | Role Name | Another active role has the same name (case-insensitive) | "A role with this name already exists." | Inline below field |
| V-05 | Role Name | Another deactivated role has the same name (case-insensitive) | "A deactivated role with this name exists. Reactivate it or choose a different name." | Inline below field |

**Note:** Uniqueness checks (V-04, V-05) exclude the role currently being edited. A role can keep its own name.

### Validation Timing

- **On blur (client-side):** V-01 (required), V-02 (minimum length), V-03 (allowed characters)
- **On blur (server-side):** V-04, V-05 (uniqueness check — excluding current role)
- **On submit:** All validation rules execute as a final gate, regardless of prior blur validation

---

## Limits & Thresholds

No system-level limits apply to role editing.

---

### State Transitions (If Applicable)

| From State | To State | Trigger | User Visibility |
|---|---|---|---|
| Role with current name/description | Role with updated name/description | Admin saves valid changes | Updated name and description reflected in role list, user assignments, group assignments, and all other references |

Note: Status (Active/Deactivated), type (Seed/Custom), and protected flag do not change during an edit.

---

## Notifications

No notifications in this story. Role editing is an admin-only configuration action that does not trigger notifications to other users.

---

## Audit Events

| Action | Trigger | Captured Information | Privacy |
|---|---|---|---|
| Role edited | Admin successfully updates a role's name and/or description | Actor (admin identity), role identity, previous name, new name, previous description, new description, role type (Seed/Custom), timestamp | No PII — role names and descriptions are organizational configuration data |
| Role edit failed — duplicate name | Admin attempts to rename a role to a duplicate name | Actor (admin identity), role identity, attempted new name, conflicting role identity, timestamp | No PII |
| Role edit failed — system error | Unexpected error during role update | Actor (admin identity), role identity, error context, timestamp | No PII |

**Note:** No audit event is recorded when admin saves without making changes (Alternate Flow C).

---

## Product Analytics Events

| Event | Trigger | Business Signal | Metrics It Feeds |
|---|---|---|---|
| Role edited | Admin successfully updates a role | Active role management — admin is maintaining role definitions | Role edit frequency, seed role rename rate |
| Seed role renamed | Admin changes the name of a seed role | Organizational customization — admin is adapting platform terminology | Seed role customization rate |

---

## Data Lifecycle

No PII or sensitive data created or modified by this story. Role names and descriptions are organizational configuration data, not personal data.

---

## Edge Cases & Handling

### Edge Case 1 — Renaming a Seed Role Frees the Original Name

**Scenario:** Admin renames the "Agent" seed role to "Support Engineer". Another admin then creates a custom role named "Agent".

**System Behavior:** After the rename, no role has the current name "Agent". The uniqueness check in the create story finds no conflict. A custom role named "Agent" is created successfully.

**User Experience:** Two roles now exist: "Support Engineer" (Seed) and "Agent" (Custom). The type indicator distinguishes them. This is valid — the seed role's identity is preserved by its seed marker, not its display name.

### Edge Case 2 — Concurrent Edit of the Same Role

**Scenario:** Admin A and Admin B both open the "Incident Manager" role for editing simultaneously. Admin A saves first, renaming it to "Case Manager". Admin B then tries to save a description change.

**System Behavior:** Admin A's save succeeds. Admin B's save detects the concurrent modification conflict.

**User Experience:** Admin B sees: "This role was updated by another admin. Please refresh and try again." Admin B refreshes, sees the new name "Case Manager", reapplies their description change, and saves successfully.

### Edge Case 3 — Clearing Description on a Role That Had One

**Scenario:** Admin edits a role that has a description and clears the description field entirely.

**System Behavior:** Description is optional. An empty description is valid. System saves the role with an empty description.

**User Experience:** Role is updated with no description. Success confirmation shown. The role list shows the role without a description.

### Edge Case 4 — Editing a Role That Is Currently Assigned to Users

**Scenario:** Admin renames a role that is assigned to 50 users and 3 groups.

**System Behavior:** Name update propagates immediately. All user and group assignment views reflect the new name. No impact on permissions or assignments — only the display name changes.

**User Experience:** Users and group admins see the new role name in their assignment lists. No disruption to access — the role's permissions and scope are unchanged.

---

## Accessibility Notes

- **Focus management:** After successful save, focus returns to the role detail view heading with the updated name. After a validation error, focus moves to the first field with an error.
- **Screen reader announcements:** Success message "Role '[new role name]' updated successfully" is announced. Validation errors are announced when they appear inline. Concurrent edit conflict message is announced as an alert.
- **Keyboard interaction:** Standard form navigation (Tab between fields, Enter to save). No story-specific keyboard patterns beyond standard.
- **Visual indicators:** Validation error states use both color and icon/text — not color alone. Role type (Seed/Custom) and status (Active/Deactivated) use text labels, not color alone.

---

# Acceptance Criteria

## Functional Acceptance Criteria

- Platform Admin can edit the name and description of any role — both seed and custom, both active and deactivated
- The role's current name and description are pre-populated in the edit form
- Role type, status, and protected flag are displayed as read-only context
- Updated name must be unique across all other roles (active and deactivated), checked case-insensitively — the role's own current name does not cause a conflict
- Same validation rules apply as role creation: name required, 2–100 characters, allowed characters only, auto-trimmed
- After a successful save, the updated name and description are immediately reflected in the role list, user assignment views, group assignment views, and all other references
- Role type, status, protected flag, permissions, and all user/group assignments remain unchanged after editing
- Saving without changes does not trigger an update or audit event
- Seed roles can be renamed — their seed identity and protected flag are preserved regardless of name changes
- When a seed role is renamed, its original name becomes available for other roles
- Concurrent edit conflict is detected and the second admin is prompted to refresh
- Duplicate name errors differentiate between active and deactivated role conflicts

## Non-Functional Acceptance Criteria

- Role update completes and confirms within 2 seconds (user-perceived)
- Uniqueness check on blur completes within 1 second
- Form is fully navigable by keyboard
- Validation errors and conflict messages are perceivable without relying on color alone

---

## Test Scenarios

### TS-01: Edit Name and Description (Happy Path)

**Precondition:** Custom role "Incident Manager" exists with description "Manages incidents". No other role named "Case Manager".

1. Admin opens "Incident Manager" for editing
2. Admin changes name to "Case Manager" and description to "Manages incident lifecycle"
3. Admin saves

**Expected Result:** Role updated. Success message: "Role 'Case Manager' updated successfully." Role list shows "Case Manager" with updated description. All user/group assignments referencing this role now show "Case Manager".

### TS-02: Edit Description Only

**Precondition:** Custom role "Reviewer" exists with description "Reviews tickets".

1. Admin opens "Reviewer" for editing
2. Admin changes description to "Reviews and approves tickets", leaves name unchanged
3. Admin saves

**Expected Result:** Description updated. Name unchanged. No uniqueness conflict. Success message displayed.

### TS-03: Edit Seed Role Name

**Precondition:** Seed role "Agent" exists. No role named "Support Engineer".

1. Admin opens "Agent" seed role for editing
2. Admin changes name to "Support Engineer"
3. Admin saves

**Expected Result:** Seed role renamed to "Support Engineer". Type remains "Seed". Protected flag unchanged. All users assigned this role see "Support Engineer". Original name "Agent" is now available.

### TS-04: Save Without Changes

**Precondition:** Custom role "Reviewer" exists.

1. Admin opens "Reviewer" for editing
2. Admin saves without making any changes

**Expected Result:** No update performed. No success message. No audit event recorded. Admin returns to previous view.

### TS-05: Duplicate Name — Active Role

**Precondition:** Roles "Admin" (active, seed) and "Reviewer" (active, custom) exist.

1. Admin opens "Reviewer" for editing
2. Admin changes name to "Admin"
3. Admin tabs out of name field

**Expected Result:** Inline error: "A role with this name already exists." Save is blocked.

### TS-06: Duplicate Name — Deactivated Role

**Precondition:** Active custom role "Reviewer" and deactivated custom role "Ticket Handler" exist.

1. Admin opens "Reviewer" for editing
2. Admin changes name to "Ticket Handler"
3. Admin tabs out

**Expected Result:** Inline error: "A deactivated role with this name exists. Reactivate it or choose a different name."

### TS-07: Duplicate Name — Case-Insensitive

**Precondition:** Seed role "Admin" exists. Custom role "Reviewer" exists.

1. Admin opens "Reviewer" for editing
2. Admin changes name to "admin"

**Expected Result:** Inline error: "A role with this name already exists."

### TS-08: Keep Same Name (No Uniqueness Conflict)

**Precondition:** Custom role "Reviewer" exists.

1. Admin opens "Reviewer" for editing
2. Admin changes description but keeps name "Reviewer" unchanged
3. Admin saves

**Expected Result:** Update succeeds. No uniqueness conflict — the role is allowed to keep its own name.

### TS-09: Edit a Deactivated Role

**Precondition:** Deactivated custom role "Old Role" exists.

1. Admin opens "Old Role" for editing
2. Status indicator shows "Deactivated"
3. Admin changes name to "Restored Role" and updates description
4. Admin saves

**Expected Result:** Role updated. Status remains Deactivated. Name and description updated. If reactivated later, it uses the new name.

### TS-10: Empty Name

**Precondition:** Custom role "Reviewer" exists.

1. Admin clears the name field
2. Admin tabs out

**Expected Result:** Inline error: "Role name is required."

### TS-11: Clear Description

**Precondition:** Custom role "Reviewer" has description "Reviews tickets".

1. Admin clears description field entirely
2. Admin saves

**Expected Result:** Role updated with empty description. Name unchanged. Success message displayed.

### TS-12: Concurrent Edit Conflict

**Precondition:** Custom role "Reviewer" exists. Admin A and Admin B both open it for editing.

1. Admin A changes name to "Senior Reviewer" and saves — succeeds
2. Admin B changes description to "New description" and saves

**Expected Result:** Admin B sees: "This role was updated by another admin. Please refresh and try again." Admin B refreshes, sees "Senior Reviewer", reapplies description change, and saves successfully.

### TS-13: System Error During Update

**Precondition:** Admin has valid changes ready to save. System encounters an error.

1. Admin saves valid role changes
2. System error occurs

**Expected Result:** Form-level banner: "Something went wrong. Please try again." Role is unchanged. Form retains admin's input. Admin can retry.

---

# Dependencies & Constraints

**Dependencies:**

| Dependency | What this story needs | Blocking |
|---|---|---|
| US-FND-03.1.01 | Custom roles must be creatable (for editing custom roles) | Yes — cannot edit a custom role that doesn't exist |
| FE-FND-03.0 (Seed Roles) | Seed roles must exist (for editing seed roles) | Yes — seed roles are created during initialization |

**Constraints:**

- Role name uniqueness enforced across all other roles, active and deactivated (FE-FND-03.1 Decision 2)
- Editing name/description does not affect permissions, assignments, status, type, or protected flag
- Seed role identity is preserved regardless of name changes — renaming does not affect the role's seed marker
- Same field constraints as role creation: name 2–100 characters, description max 500 characters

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

- **2026-03-02 – v1.0 – Product Lead –** Initial story elaboration. User-facing story: Platform Admin edits a role's name and description — applies to both seed and custom roles, both active and deactivated. Same field definitions and validation rules as the create story (name: required, 2–100 chars, unique case-insensitively excluding self; description: optional, max 500 chars). Uniqueness check excludes the role being edited. Read-only context displayed (type, status, protected flag). Main flow: load current values → edit → validate → save → propagate changes to all references. 4 alternate flows (description only, deactivated role, no changes, seed role rename). 4 failure flows (duplicate name, validation errors, system error, concurrent edit conflict). Seed role rename frees original name for reuse. 3 audit events (edited with old/new values, duplicate failed, system error). 2 analytics events (role edited, seed role renamed). No PII. 4 edge cases (freed name reuse, concurrent edit, cleared description, rename with active assignments). 13 test scenarios. 16/16 quality checklist passed.
