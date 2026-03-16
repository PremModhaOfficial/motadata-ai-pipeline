# Feature

## Feature Identification

**Feature ID:** FE-FND-02.2
**Feature Name:** User Role & Group Assignment
**Epic Reference:** EP-FND-02: User Management
**PRD Reference:** PRD-FND (Platform Foundation) v1.1

---

## Summary

This feature enables Platform Admins to manage a user's role and group assignments after the initial creation — assigning additional roles, adding users to groups, removing roles or group memberships, and viewing the complete assignment picture with source attribution (directly assigned vs. group-inherited). Assignment changes take effect immediately, updating the user's effective permissions on the next permission check. The system enforces that at least one effective role remains on the user at all times — whether sourced from direct assignment or group inheritance — blocking any removal that would leave the user with zero roles. All assignment changes are blocked for deactivated users (enforced by the deactivated-user prevention story in FE-FND-02.1).

---

## Scope Boundaries

### In Scope

- Assigning one or more roles directly to an active user (consuming roles defined in EP-FND-03)
- Adding an active user to one or more groups (consuming groups defined in EP-FND-04)
- Removing a directly assigned role from a user, subject to the minimum effective role invariant
- Removing a user from a group, subject to the minimum effective role invariant
- Viewing a user's current assignments: directly assigned roles, group memberships, and group-inherited roles with source group attribution
- Enforcement of at least one effective role (from any source — direct or group-inherited) at all times
- Immediate effect of all assignment changes on effective permissions

---

### Out of Scope

- Initial role selection at creation — owned by FE-FND-02.1 (User CRUD & Profile, creation story); this feature handles all subsequent role assignment changes
- Role CRUD (create, edit, deactivate roles) — owned by EP-FND-03 (Role & Permission Management); this feature consumes existing active roles
- Group CRUD (create, edit, delete groups) — owned by EP-FND-04 (Group Management); this feature consumes existing active groups
- Assigning roles to a group — owned by EP-FND-04; this feature assigns users to groups, not roles to groups
- Permission definition and resolution — owned by EP-FND-03 (FE-FND-03.2 and FE-FND-03.3); this feature manages which roles a user has, EP-FND-03 resolves what those roles mean
- Location and department assignment — owned by EP-FND-05 (Organizational Structure, FE-FND-05.3)
- Assignment changes for deactivated users — blocked by the deactivated-user prevention story (FE-FND-02.1, US-FND-02.1.06); this feature does not re-implement the enforcement
- Effective permission display (showing the resolved union of all role permissions) — deferred to EP-FND-03; this feature shows roles, not the individual permissions those roles grant

---

## Applicability & Preconditions (Feature-Level)

- Platform is initialized and accessible
- Platform Admin is authenticated with an active session (EP-FND-01)
- The target user record exists and is in Active status (deactivated users are blocked by the prevention story)
- At least one active role exists in the system (seed roles from EP-FND-03, FE-FND-03.0)
- Groups exist and have roles assigned before users can meaningfully be added to them (EP-FND-04) — non-blocking; users can be added to empty groups, but no role inheritance occurs until the group has roles

---

## Key Design Decisions

| Decision | Options Considered | Chosen Approach | Rationale |
|---|---|---|---|
| Assignment management location — where does the admin manage role/group assignments? | A) Standalone assignment management page disconnected from user context; B) Assignment management accessed from the user's profile context | B) From the user's profile context | The epic journey shows "Admin finds user → views current role assignments → adds a role." Assignment management is always user-centric. The profile view (FE-FND-02.1) shows read-only summaries and provides navigation to the assignment management view. Managing assignments outside the user context breaks the actor path. |
| Minimum effective role invariant — can an admin remove all roles from a user? | A) Allow zero roles (user has no permissions, cannot function); B) At least one directly assigned role must remain (group-inherited roles don't count); C) At least one effective role must remain from any source (direct or group-inherited) | C) At least one effective role from any source | The platform requires every user to have at least one role to function. The source of the role (direct assignment or group inheritance) doesn't matter — what matters is that the user has permissions. This allows flexibility: an admin can remove a user's last direct role if the user inherits a role from a group membership, and vice versa. Removing a group membership is blocked if it would leave the user with zero effective roles and no direct roles cover the gap. |
| Assignment change timing — when do changes take effect? | A) Immediately on save; B) Deferred until an approval step or batch process | A) Immediately | Per the epic journey: "Changes take effect immediately." No approval workflow in prototype scope. Permission resolution (EP-FND-03) recalculates on every permission check, so new roles are reflected instantly and removed roles are revoked instantly. |
| View assignments — direct vs. inherited distinction | A) Show all roles as a flat list with no source attribution; B) Distinguish directly assigned roles from group-inherited roles with source group identified | B) Distinguish with source attribution | The admin needs to understand where permissions come from. A flat list makes it impossible to determine why a user has a particular role — is it directly assigned (removable here) or inherited from a group (must be managed by changing the group's roles or removing the user from the group)? Source attribution enables informed management decisions. |
| Role/group removal — combined or separate stories | A) One story covering both role removal and group membership removal; B) Separate stories for role removal and group removal | A) Combined into one story (US-FND-02.2.03) | Both removal types share the same actor path, validation pattern (deactivated-user check, minimum effective role check), and audit requirements. The story is scoped by the action (removal), not the entity type. Splitting creates near-duplicate documents. Type-specific validation (minimum role check considers the removal type) is handled within the single story. |

---

## User Story Mapping

| Story ID | Story Title | Primary Intent |
|---|---|---|
| US-FND-02.2.01 | Assign roles directly to a user | Add one or more roles to a user's direct assignments, expanding their effective permissions |
| US-FND-02.2.02 | Assign a user to one or more groups | Add a user to group memberships, inheriting the group's roles additively |
| US-FND-02.2.03 | Remove role or group assignment from a user | Remove a directly assigned role or a group membership, revoking the associated permissions — subject to minimum effective role enforcement |
| US-FND-02.2.04 | View a user's current role and group assignments | Display the complete assignment picture: directly assigned roles, group memberships, and group-inherited roles with source attribution |

---

## End-to-End User Journeys

### Journey 1: Platform Admin — Assign Additional Roles to a User

*Admin adds roles to an existing user to expand their capabilities on the platform.*

**Path:** Admin views user profile (per the view profile story) → navigates to assignment management → sees current directly assigned roles and group-inherited roles → selects one or more roles from available active roles to assign directly → system validates (user is active, selected roles are active, roles are not already directly assigned) → saves → new roles reflected immediately in the assignment view → effective permissions updated on next permission check → admin sees the updated assignment picture

**Actor variants:**
- *Role already directly assigned:* Admin selects a role the user already has directly → system indicates the role is already assigned → no duplicate assignment
- *Role inherited from group:* Admin directly assigns a role the user already inherits from a group → direct assignment is added → the role now has two sources (direct + group) — removing from the group later won't revoke it since the direct assignment remains
- *Deactivated user:* Admin attempts to assign a role to a deactivated user → blocked by the deactivated-user prevention story

### Journey 2: Platform Admin — Add User to a Group

*Admin adds a user to a group, granting the user the group's roles through inheritance.*

**Path:** Admin views user's assignments → adds user to one or more groups from available active groups → system validates (user is active, groups are active, user is not already a member) → saves → group memberships reflected in assignments → group-inherited roles appear in the inherited section with source group attribution → effective permissions updated

**Actor variants:**
- *Group has no roles:* Admin adds user to a group that has no roles assigned → membership is created but no role inheritance occurs → group appears in memberships, no inherited roles listed for it → when roles are later assigned to the group, the user will inherit them
- *User already a member:* Admin attempts to add user to a group they're already in → system indicates the user is already a member
- *Multiple groups:* Admin adds user to multiple groups in one action → all memberships saved → inherited roles from each group displayed with their source

### Journey 3: Platform Admin — Remove a Role or Group Membership

*Admin removes a role assignment or group membership from a user, revoking the associated permissions.*

**Path:** Admin views user's assignments → identifies a directly assigned role or group membership to remove → initiates removal → system checks the minimum effective role invariant (will the user still have at least one role from any source after this removal?) → check passes → removal saved → permissions revoked immediately → assignment view reflects the change

**Actor variants:**
- *Remove directly assigned role — other roles remain:* Admin removes one of multiple directly assigned roles → removal succeeds → remaining direct and group-inherited roles cover the minimum
- *Remove directly assigned role — group-inherited roles cover the minimum:* Admin removes the last directly assigned role, but the user inherits roles from group memberships → removal succeeds → group-inherited roles satisfy the minimum
- *Remove last effective role — blocked:* Admin attempts to remove the last directly assigned role and the user has no group-inherited roles → system blocks removal with clear message → admin must assign a replacement role or add the user to a role-bearing group first
- *Remove group membership — direct roles cover the minimum:* Admin removes a group membership → user loses the group's inherited roles → direct assignments still cover the minimum → removal succeeds
- *Remove group membership — would leave zero roles — blocked:* Admin removes a group membership and the user has no direct roles and no other group memberships with roles → system blocks removal → admin must assign a direct role or add the user to another group first
- *Deactivated user:* Removal blocked by the deactivated-user prevention story

### Journey 4: Platform Admin — Review Full Assignment Picture

*Admin reviews a user's complete role and group assignment landscape to understand their permissions.*

**Path:** Admin views user profile → navigates to assignment view → sees three sections: (1) directly assigned roles, (2) group memberships with each group's name, (3) group-inherited roles with source group attribution → admin understands which roles come from direct assignment and which from group inheritance → admin can make informed decisions about role/group changes

**Actor variants:**
- *User with only direct roles:* Group memberships section shows "No groups assigned" → inherited roles section is empty → all roles are from direct assignment
- *User with only group-inherited roles:* Directly assigned roles section may show minimal roles → all additional roles come from groups with clear attribution
- *Deactivated user:* Admin views assignments in read-only mode → all management actions disabled → data is visible for reference

---

## Story Handoff Expectations

| From (Story Behavior) | To (Story Behavior) | What Must Be Established |
|---|---|---|
| User creation with initial role (FE-FND-02.1) | Assign additional roles | A user record exists with Active status and at least one directly assigned role. This feature manages all subsequent role changes. |
| User creation with initial role (FE-FND-02.1) | Assign user to groups | A user record exists with Active status. Group assignment is independent of creation — creation does not assign groups. |
| Roles exist and are active (EP-FND-03) | Assign roles directly | Active roles are available for selection. Deactivated roles are excluded from the selection list. |
| Groups exist and are active (EP-FND-04) | Assign user to groups | Active groups are available for selection. Group detail (name, description, assigned roles) is available for the admin to make informed choices. |
| Assign roles directly | View current assignments | Newly assigned roles appear in the directly assigned roles section of the assignment view immediately after save. |
| Assign user to groups | View current assignments | Group memberships appear in the assignments view with the group's inherited roles attributed to their source group. |
| Remove role or group | View current assignments | Removed roles or group memberships are no longer displayed in the assignment view. Inherited roles from a removed group are revoked. |
| Assign roles / Assign to groups / Remove role or group | Permission resolution (EP-FND-03) | Role changes (direct or group-inherited) are reflected in the user's effective permissions on the next permission check. No delay, no manual refresh. |
| Deactivated-user prevention (FE-FND-02.1) | All assignment stories | If the target user is Deactivated, the assignment operation is blocked before any modification. The prevention story provides the enforcement; this feature's stories are the calling operations. |
| View current assignments | Remove role or group | The assignment view displays current assignments with source attribution, enabling the admin to identify which role or group to remove and understand the impact (which inherited roles will be revoked). |

---

## Dependencies & Constraints

**Dependencies:**

| Dependency | What this feature needs | Blocking |
|---|---|---|
| EP-FND-03 (Role & Permission Management, FE-FND-03.0) | Active roles (at minimum seed roles: Admin, Agent, End-User) must exist for assignment | Yes — cannot assign roles that don't exist |
| EP-FND-04 (Group Management, FE-FND-04.1) | Active groups must exist for group membership assignment | No — the feature is functional for role-only assignment without groups; group assignment becomes available when groups exist |
| FE-FND-02.1 (User CRUD & Profile) | User records with Active status and at least one initial role assignment must exist | Yes — no users to assign roles or groups to without creation |
| US-FND-02.1.06 (Deactivated-user prevention) | Enforcement that blocks assignment changes on deactivated users | No — assignment functions without the prevention gate, but deactivated users should be blocked |
| EP-FND-03, FE-FND-03.3 (Permission Resolution) | Effective permission recalculation after role/group changes | No — assignment changes are saved regardless; permission resolution operates independently |

**Constraints:**

- At least one effective role must remain on the user at all times — from any source (direct assignment or group inheritance)
- Assignment changes take effect immediately — no approval workflow in prototype scope
- Only Platform Admins can manage user assignments
- Deactivated users cannot have their assignments changed (enforced by the deactivated-user prevention story)
- Roles consumed but not managed — this feature does not create, edit, or deactivate roles
- Groups consumed but not managed — this feature does not create, edit, or delete groups, and does not assign roles to groups
- Cross-feature awareness: if a group's roles are removed by another admin (via EP-FND-03/EP-FND-04), users relying solely on that group for their roles could end up with zero effective roles — this is a group/role management concern (EP-FND-03/EP-FND-04 scope), not this feature's responsibility

---

## Success Indicators

- Platform Admins can assign additional roles to users after creation, expanding their effective permissions immediately
- Platform Admins can add users to groups, with group-inherited roles reflected in the assignment view and effective permissions
- Platform Admins can remove directly assigned roles and group memberships, with permissions revoked immediately
- The minimum effective role invariant is enforced — no removal leaves a user with zero roles, regardless of whether the roles come from direct assignment or group inheritance
- The assignment view provides a complete, source-attributed picture: directly assigned roles, group memberships, and group-inherited roles with their source group identified
- Assignment changes for deactivated users are consistently blocked across all assignment operations
- Role and group changes are reflected in effective permissions on the next permission check — no delay, no manual refresh

---

## Open Design Questions (Design Gate)

**Blocking (must resolve before story elaboration):**
- None. All structural decisions are resolved.

**Non-blocking (can resolve during story elaboration):**
- Should the assignment view show the effective permissions (resolved union of all role permissions), or only the roles? (Likely deferred to EP-FND-03 — this feature shows roles and their sources, not individual permissions)
- Should role assignment offer a search/filter for large role lists, or a simple multi-select? (Interaction detail for the assign roles story)
- Should group assignment show group descriptions and current role count alongside group names? (Display detail for the assign to groups story)
- Should the removal confirmation differ for role removal vs. group removal? (E.g., group removal has a broader impact — revoking multiple inherited roles. A confirmation summarizing the inherited roles being revoked may be warranted.)
- When a directly assigned role duplicates a group-inherited role, should the assignment view note the overlap? (Display detail for the view assignments story)

---

## Security & Privacy Considerations

| Concern Area | Applicable? | How Addressed |
|---|---|---|
| Authentication & Identity | No | Assignment management is accessed within an authenticated session. No additional identity concerns beyond what EP-FND-01 provides. |
| Authorization & Access Control | Yes | All assignment management actions (assign, remove, view) are restricted to Platform Admin. Deactivated users are blocked from modification. Role/group changes directly affect what the target user can do on the platform — this is a privileged action. |
| Input Validation & Injection | Yes | Role and group selections must be validated: only active, existing roles/groups can be assigned. The minimum effective role invariant must be enforced at submission time. No free-text input (selections from defined lists), but selections must be validated server-side. |
| Data Privacy & Compliance | No | Role and group assignments are organizational data, not personal data. The user's identity (name, email) is displayed in context but not modified by this feature. |
| Sensitive Data Protection | No | No sensitive data (passwords, credentials) is involved in assignment management. |
| Audit & Accountability | Yes | Role and group assignment changes are security-relevant admin actions — they directly affect what a user can access and do. Every assignment and removal must be auditable with actor attribution, target user, what changed, and timestamp. Role changes are especially critical for access control compliance. |
| Rate Limiting & Abuse Prevention | No | Assignment management is restricted to Platform Admin (authenticated, authorized). No public-facing surface. Prototype scope does not require rate limiting on admin actions. |
| Communication Security | No | No external communication (email, notifications) is triggered by assignment changes. All operations are internal to the platform. |

---

## Feature Quality Checklist

- [x] Focuses on functional capability, not UI or interaction details
- [x] Scope boundaries clearly separate this feature from adjacent features
- [x] All user stories are mapped with clear primary intent
- [x] Success indicators describe observable outcomes, not delivery checklists
- [x] Dependencies are at capability/module level, not implementation level
- [x] Cross-references follow convention (story IDs in User Story Mapping; descriptive references elsewhere)
- [x] No detailed business rules, acceptance criteria, or implementation details
- [x] Security & Privacy Considerations reviewed against checklist — applicable concerns documented
- [x] Key design decisions documented with rationale and alternatives considered
- [x] User journeys trace all significant actor paths through this feature's stories
- [x] Story handoff expectations define clear prerequisites between stories
- [x] Open design questions classified as blocking/non-blocking — no blocking questions remain

---

## Revision History

- **2026-03-01 -- v1.0 -- Product Lead --** Initial feature elaboration. 4 stories covering direct role assignment, group membership assignment, role/group removal (combined), and assignment viewing with source attribution. Key decisions: assignment management accessed from user profile context (user-centric actor path), at least one effective role must remain from any source — direct or group-inherited (platform requires every user to have permissions), assignment changes take effect immediately (no approval workflow in prototype), view assignments distinguishes directly assigned roles from group-inherited roles with source group attribution (enables informed management decisions), role and group removal combined into one story (shared actor path and validation pattern). 4 user journeys (assign roles, add to groups, remove role/group with minimum-role enforcement, review full assignment picture). 10 story handoff expectations including cross-feature dependencies on role existence (EP-FND-03), group existence (EP-FND-04), user creation (FE-FND-02.1), deactivated-user prevention (FE-FND-02.1), and permission resolution (EP-FND-03). Security concerns addressed: authorization (admin-only), input validation (active roles/groups only), audit (role changes are access-control-critical). Cross-feature awareness noted: group role removal (EP-FND-03/EP-FND-04) could leave users with zero effective roles outside this feature's control. No blocking open questions. 12/12 quality checklist passed.
