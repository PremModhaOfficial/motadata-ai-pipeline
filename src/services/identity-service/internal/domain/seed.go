// Package domain provides seed role and permission definitions for tenant provisioning.
// [traces-to: US-FND-03.0.01]
// [traces-to: US-FND-03.0.02]
package domain

// SeedRoleName constants for the three default roles.
const (
	RoleAdmin     = "Admin"
	RoleAgent     = "Agent"
	RoleRequester = "Requester"
)

// SeedRoleDefinition defines a seed role and its permissions.
type SeedRoleDefinition struct {
	Name        string
	Description string
	Permissions []PermissionDef
}

// PermissionDef defines a single permission entry.
type PermissionDef struct {
	Module   string
	Resource string
	Action   string
}

// DefaultSeedRoles returns the three default seed roles with their permission matrices.
func DefaultSeedRoles() []SeedRoleDefinition {
	return []SeedRoleDefinition{
		{
			Name:        RoleAdmin,
			Description: "Full access to all platform modules and administrative functions",
			Permissions: adminPermissions(),
		},
		{
			Name:        RoleAgent,
			Description: "Incident management and limited user visibility",
			Permissions: agentPermissions(),
		},
		{
			Name:        RoleRequester,
			Description: "Create and view own incidents only",
			Permissions: requesterPermissions(),
		},
	}
}

// adminPermissions returns all permissions for the Admin role.
func adminPermissions() []PermissionDef {
	modules := []string{"identity", "incident", "config", "reporting", "admin"}
	resources := []string{"user", "role", "group", "permission", "location", "department",
		"account", "incident", "category", "custom_field", "sla", "escalation",
		"business_hours", "report", "dashboard", "audit"}
	actions := []string{"create", "read", "update", "delete", "list", "export"}

	perms := make([]PermissionDef, 0, len(modules)*len(actions))
	for _, mod := range modules {
		for _, res := range resources {
			for _, act := range actions {
				perms = append(perms, PermissionDef{
					Module:   mod,
					Resource: res,
					Action:   act,
				})
			}
		}
	}
	return perms
}

// agentPermissions returns permissions for the Agent role.
func agentPermissions() []PermissionDef {
	return []PermissionDef{
		// Incident CRUD
		{Module: "incident", Resource: "incident", Action: "create"},
		{Module: "incident", Resource: "incident", Action: "read"},
		{Module: "incident", Resource: "incident", Action: "update"},
		{Module: "incident", Resource: "incident", Action: "delete"},
		{Module: "incident", Resource: "incident", Action: "list"},
		// View users (for assignment)
		{Module: "identity", Resource: "user", Action: "read"},
		{Module: "identity", Resource: "user", Action: "list"},
		// View groups (for assignment)
		{Module: "identity", Resource: "group", Action: "read"},
		{Module: "identity", Resource: "group", Action: "list"},
		// View categories
		{Module: "config", Resource: "category", Action: "read"},
		{Module: "config", Resource: "category", Action: "list"},
		// View SLA
		{Module: "config", Resource: "sla", Action: "read"},
		{Module: "config", Resource: "sla", Action: "list"},
		// Incident collaboration
		{Module: "incident", Resource: "conversation", Action: "create"},
		{Module: "incident", Resource: "conversation", Action: "read"},
		{Module: "incident", Resource: "conversation", Action: "list"},
		{Module: "incident", Resource: "task", Action: "create"},
		{Module: "incident", Resource: "task", Action: "read"},
		{Module: "incident", Resource: "task", Action: "update"},
		{Module: "incident", Resource: "task", Action: "list"},
		{Module: "incident", Resource: "worklog", Action: "create"},
		{Module: "incident", Resource: "worklog", Action: "read"},
		{Module: "incident", Resource: "worklog", Action: "list"},
	}
}

// requesterPermissions returns permissions for the Requester (end-user) role.
func requesterPermissions() []PermissionDef {
	return []PermissionDef{
		// Create and view own incidents
		{Module: "incident", Resource: "incident", Action: "create"},
		{Module: "incident", Resource: "incident", Action: "read"},
		{Module: "incident", Resource: "incident", Action: "list"},
		// Add conversations to own incidents
		{Module: "incident", Resource: "conversation", Action: "create"},
		{Module: "incident", Resource: "conversation", Action: "read"},
		{Module: "incident", Resource: "conversation", Action: "list"},
		// View own profile
		{Module: "identity", Resource: "user", Action: "read"},
	}
}
