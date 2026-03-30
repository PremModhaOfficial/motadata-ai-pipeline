// Package http provides the HTTP routing and proxy infrastructure for the api-gateway.
//
// PROTECTED FILE — DO NOT OVERWRITE DURING IMPLEMENTATION PHASE.
// This file defines the route table mapping HTTP endpoints to NATS subjects.
// The code-generator MUST NOT modify this file. New routes are added here
// when new API endpoints are defined in the OpenAPI spec.
//
// [traces-to: api-gateway]
package http

import "time"

// Route defines a mapping from an HTTP endpoint to a NATS JetStream subject.
type Route struct {
	// HTTP method (GET, POST, PATCH, PUT, DELETE)
	Method string

	// HTTP path pattern (Go 1.22+ style: /v1/users/{userId})
	Path string

	// NATS subject template. Placeholders:
	//   {tenant_id} — extracted from JWT claims
	//   {userId}, {roleId}, etc. — extracted from path parameters
	SubjectTemplate string

	// Target service name (for logging and stream routing)
	TargetService string

	// Whether this endpoint requires authentication
	IsPublic bool

	// Request timeout for NATS reply
	Timeout time.Duration

	// Expected HTTP success status code (200, 201, 204)
	SuccessStatus int
}

// DefaultTimeout is the default NATS request-reply timeout.
const DefaultTimeout = 30 * time.Second

// Routes defines the complete HTTP → NATS route table.
// This is the single source of truth for all API endpoints.
//
// To add a new endpoint:
//  1. Add a Route entry below
//  2. The generic proxy handles everything else (auth, NATS publish, reply, response)
//  3. No new handler code needed
var Routes = []Route{
	// =========================================================================
	// Auth endpoints (identity-service)
	// =========================================================================
	{Method: "POST", Path: "/v1/auth/sign-in", SubjectTemplate: "tenant.{tenant_id}.identity.session.request.authenticate", TargetService: "identity-service", IsPublic: true, Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/auth/sign-out", SubjectTemplate: "tenant.{tenant_id}.identity.session.request.invalidate", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 204},
	{Method: "POST", Path: "/v1/auth/password/reset-request", SubjectTemplate: "tenant.{tenant_id}.identity.password_reset.request.request", TargetService: "identity-service", IsPublic: true, Timeout: DefaultTimeout, SuccessStatus: 202},
	{Method: "POST", Path: "/v1/auth/password/reset-complete", SubjectTemplate: "tenant.{tenant_id}.identity.password_reset.request.reset", TargetService: "identity-service", IsPublic: true, Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// User endpoints (identity-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/users", SubjectTemplate: "tenant.{tenant_id}.identity.user.request.list", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/users/search", SubjectTemplate: "tenant.{tenant_id}.identity.user.request.search", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/users", SubjectTemplate: "tenant.{tenant_id}.identity.user.request.create", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/users/me", SubjectTemplate: "tenant.{tenant_id}.identity.user.request.get", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "GET", Path: "/v1/users/{userId}", SubjectTemplate: "tenant.{tenant_id}.identity.user.request.get", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/users/{userId}", SubjectTemplate: "tenant.{tenant_id}.identity.user.request.update", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/users/{userId}/deactivate", SubjectTemplate: "tenant.{tenant_id}.identity.user.request.deactivate", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/users/{userId}/force-logout", SubjectTemplate: "tenant.{tenant_id}.identity.session.request.force_logout", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// =========================================================================
	// Role endpoints (authorization-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/roles", SubjectTemplate: "tenant.{tenant_id}.authorization.role.request.list", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/roles", SubjectTemplate: "tenant.{tenant_id}.authorization.role.request.create", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/roles/{roleId}", SubjectTemplate: "tenant.{tenant_id}.authorization.role.request.get", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/roles/{roleId}", SubjectTemplate: "tenant.{tenant_id}.authorization.role.request.update", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/roles/{roleId}/deactivate", SubjectTemplate: "tenant.{tenant_id}.authorization.role.request.deactivate", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PUT", Path: "/v1/roles/{roleId}/permissions", SubjectTemplate: "tenant.{tenant_id}.authorization.role_permission.request.assign", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// Group endpoints (authorization-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/groups", SubjectTemplate: "tenant.{tenant_id}.authorization.group.request.list", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/groups", SubjectTemplate: "tenant.{tenant_id}.authorization.group.request.create", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/groups/{groupId}", SubjectTemplate: "tenant.{tenant_id}.authorization.group.request.get", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/groups/{groupId}", SubjectTemplate: "tenant.{tenant_id}.authorization.group.request.update", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/groups/{groupId}", SubjectTemplate: "tenant.{tenant_id}.authorization.group.request.delete", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 204},
	{Method: "POST", Path: "/v1/groups/{groupId}/members", SubjectTemplate: "tenant.{tenant_id}.authorization.group.request.add_member", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/groups/{groupId}/members", SubjectTemplate: "tenant.{tenant_id}.authorization.group.request.remove_member", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/groups/{groupId}/roles", SubjectTemplate: "tenant.{tenant_id}.authorization.group.request.set_roles", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "GET", Path: "/v1/groups/{groupId}/members", SubjectTemplate: "tenant.{tenant_id}.authorization.group.request.list_members", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// Permission endpoints (authorization-service)
	{Method: "GET", Path: "/v1/permissions", SubjectTemplate: "tenant.{tenant_id}.authorization.permission.request.list", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "GET", Path: "/v1/roles/{roleId}/permissions", SubjectTemplate: "tenant.{tenant_id}.authorization.role_permission.request.list", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "GET", Path: "/v1/users/{userId}/permissions", SubjectTemplate: "tenant.{tenant_id}.authorization.permission.request.resolve", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// Location endpoints (authorization-service — org merged into auth)
	// =========================================================================
	{Method: "GET", Path: "/v1/locations/tree", SubjectTemplate: "tenant.{tenant_id}.authorization.location.request.list", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/locations", SubjectTemplate: "tenant.{tenant_id}.authorization.location.request.create", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/locations/{locationId}", SubjectTemplate: "tenant.{tenant_id}.authorization.location.request.get", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/locations/{locationId}", SubjectTemplate: "tenant.{tenant_id}.authorization.location.request.update", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/locations/{locationId}", SubjectTemplate: "tenant.{tenant_id}.authorization.location.request.delete", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// =========================================================================
	// Department endpoints (authorization-service — org merged into auth)
	// =========================================================================
	{Method: "GET", Path: "/v1/departments/tree", SubjectTemplate: "tenant.{tenant_id}.authorization.department.request.list", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/departments", SubjectTemplate: "tenant.{tenant_id}.authorization.department.request.create", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/departments/{departmentId}", SubjectTemplate: "tenant.{tenant_id}.authorization.department.request.get", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/departments/{departmentId}", SubjectTemplate: "tenant.{tenant_id}.authorization.department.request.update", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/departments/{departmentId}", SubjectTemplate: "tenant.{tenant_id}.authorization.department.request.delete", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// =========================================================================
	// Organization assignment endpoints (authorization-service — org merged into auth)
	// =========================================================================
	{Method: "GET", Path: "/v1/org/user", SubjectTemplate: "tenant.{tenant_id}.authorization.user_org.request.get", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/org/user", SubjectTemplate: "tenant.{tenant_id}.authorization.user_org.request.assign", TargetService: "authorization-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// Account settings endpoints (identity-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/account/settings", SubjectTemplate: "tenant.{tenant_id}.identity.account.request.get", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/account/settings/name", SubjectTemplate: "tenant.{tenant_id}.identity.account.request.update_name", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/account/settings/color", SubjectTemplate: "tenant.{tenant_id}.identity.account.request.update_color", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/account/settings/timezone", SubjectTemplate: "tenant.{tenant_id}.identity.account.request.update_timezone", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/account/settings/dateformat", SubjectTemplate: "tenant.{tenant_id}.identity.account.request.update_dateformat", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/account/settings/locale", SubjectTemplate: "tenant.{tenant_id}.identity.account.request.update_locale", TargetService: "identity-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// SMTP endpoints (notification-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/smtp", SubjectTemplate: "tenant.{tenant_id}.notification.smtp.request.get", TargetService: "notification-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PUT", Path: "/v1/smtp", SubjectTemplate: "tenant.{tenant_id}.notification.smtp.request.upsert", TargetService: "notification-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/smtp/test", SubjectTemplate: "tenant.{tenant_id}.notification.email.request.send", TargetService: "notification-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// Email template endpoints (notification-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/templates", SubjectTemplate: "tenant.{tenant_id}.notification.template.request.list", TargetService: "notification-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/templates", SubjectTemplate: "tenant.{tenant_id}.notification.template.request.create", TargetService: "notification-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/templates/{templateId}", SubjectTemplate: "tenant.{tenant_id}.notification.template.request.get", TargetService: "notification-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/templates/{templateId}", SubjectTemplate: "tenant.{tenant_id}.notification.template.request.update", TargetService: "notification-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/templates/{templateId}", SubjectTemplate: "tenant.{tenant_id}.notification.template.request.delete", TargetService: "notification-service", Timeout: DefaultTimeout, SuccessStatus: 204},
	{Method: "POST", Path: "/v1/templates/{templateId}/toggle", SubjectTemplate: "tenant.{tenant_id}.notification.template.request.toggle", TargetService: "notification-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// Tenant admin endpoints (tenant-service) — control-plane, no tenant prefix
	// =========================================================================
	{Method: "POST", Path: "/v1/platform/tenants", SubjectTemplate: "platform.tenant.request.provision", TargetService: "tenant-service", Timeout: 60 * time.Second, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/platform/tenants", SubjectTemplate: "platform.tenant.request.list", TargetService: "tenant-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "GET", Path: "/v1/platform/tenants/{tenantId}", SubjectTemplate: "platform.tenant.request.get", TargetService: "tenant-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/platform/tenants/{tenantId}/suspend", SubjectTemplate: "platform.tenant.request.suspend", TargetService: "tenant-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// Category endpoints (incident-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/categories", SubjectTemplate: "tenant.{tenant_id}.incident.category.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/categories", SubjectTemplate: "tenant.{tenant_id}.incident.category.request.create", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/categories/{categoryId}", SubjectTemplate: "tenant.{tenant_id}.incident.category.request.get", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/categories/{categoryId}", SubjectTemplate: "tenant.{tenant_id}.incident.category.request.update", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/categories/{categoryId}", SubjectTemplate: "tenant.{tenant_id}.incident.category.request.delete", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// =========================================================================
	// Custom field endpoints (incident-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/custom-fields", SubjectTemplate: "tenant.{tenant_id}.incident.custom_field.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/custom-fields", SubjectTemplate: "tenant.{tenant_id}.incident.custom_field.request.create", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/custom-fields/{fieldId}", SubjectTemplate: "tenant.{tenant_id}.incident.custom_field.request.get", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/custom-fields/{fieldId}", SubjectTemplate: "tenant.{tenant_id}.incident.custom_field.request.update", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/custom-fields/{fieldId}", SubjectTemplate: "tenant.{tenant_id}.incident.custom_field.request.delete", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// Dropdown option endpoints (incident-config-service)
	{Method: "GET", Path: "/v1/custom-fields/{fieldId}/options", SubjectTemplate: "tenant.{tenant_id}.incident-config.dropdown.request.list", TargetService: "incident-config-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/custom-fields/{fieldId}/options", SubjectTemplate: "tenant.{tenant_id}.incident-config.dropdown.request.create", TargetService: "incident-config-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "PATCH", Path: "/v1/custom-fields/{fieldId}/options/{optionId}", SubjectTemplate: "tenant.{tenant_id}.incident-config.dropdown.request.update", TargetService: "incident-config-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/custom-fields/{fieldId}/options/{optionId}", SubjectTemplate: "tenant.{tenant_id}.incident-config.dropdown.request.delete", TargetService: "incident-config-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// Custom field behavior settings
	{Method: "PATCH", Path: "/v1/custom-fields/{fieldId}/behavior", SubjectTemplate: "tenant.{tenant_id}.incident-config.custom-field.request.update-behavior", TargetService: "incident-config-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/custom-fields/{fieldId}/behavior", SubjectTemplate: "tenant.{tenant_id}.incident-config.custom-field.request.clear-behavior", TargetService: "incident-config-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// Custom field form rendering
	{Method: "GET", Path: "/v1/custom-fields-form/{context}", SubjectTemplate: "tenant.{tenant_id}.incident-config.custom-field.request.form-fields", TargetService: "incident-config-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// Incident endpoints (incident-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/incidents", SubjectTemplate: "tenant.{tenant_id}.incident.incident.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/incidents", SubjectTemplate: "tenant.{tenant_id}.incident.incident.request.create", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/incidents/{incidentId}", SubjectTemplate: "tenant.{tenant_id}.incident.incident.request.get", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/incidents/{incidentId}", SubjectTemplate: "tenant.{tenant_id}.incident.incident.request.update", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/incidents/{incidentId}", SubjectTemplate: "tenant.{tenant_id}.incident.incident.request.delete", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 204},
	{Method: "POST", Path: "/v1/incidents/{incidentId}/status", SubjectTemplate: "tenant.{tenant_id}.incident.incident.request.change_status", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/incidents/{incidentId}/assign", SubjectTemplate: "tenant.{tenant_id}.incident.incident.request.assign", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/incidents/{incidentId}/unassign", SubjectTemplate: "tenant.{tenant_id}.incident-core.incident.request.unassign", TargetService: "incident-core-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// Incident links
	{Method: "GET", Path: "/v1/incidents/{incidentId}/links", SubjectTemplate: "tenant.{tenant_id}.incident-core.link.request.list", TargetService: "incident-core-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/incidents/{incidentId}/links", SubjectTemplate: "tenant.{tenant_id}.incident-core.link.request.create", TargetService: "incident-core-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "DELETE", Path: "/v1/incidents/{incidentId}/links/{linkId}", SubjectTemplate: "tenant.{tenant_id}.incident-core.link.request.delete", TargetService: "incident-core-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// Saved filter presets
	{Method: "GET", Path: "/v1/incidents/presets", SubjectTemplate: "tenant.{tenant_id}.incident-core.preset.request.list", TargetService: "incident-core-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/incidents/presets", SubjectTemplate: "tenant.{tenant_id}.incident-core.preset.request.create", TargetService: "incident-core-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "DELETE", Path: "/v1/incidents/presets/{presetId}", SubjectTemplate: "tenant.{tenant_id}.incident-core.preset.request.delete", TargetService: "incident-core-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// =========================================================================
	// Incident collaboration endpoints (incident-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/incidents/{incidentId}/conversations", SubjectTemplate: "tenant.{tenant_id}.incident.conversation.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/incidents/{incidentId}/conversations", SubjectTemplate: "tenant.{tenant_id}.incident.conversation.request.add_comment", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/incidents/{incidentId}/worklogs", SubjectTemplate: "tenant.{tenant_id}.incident.worklog.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/incidents/{incidentId}/worklogs", SubjectTemplate: "tenant.{tenant_id}.incident.worklog.request.create", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "PATCH", Path: "/v1/incidents/{incidentId}/worklogs/{worklogId}", SubjectTemplate: "tenant.{tenant_id}.incident.worklog.request.update", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "GET", Path: "/v1/incidents/{incidentId}/tasks", SubjectTemplate: "tenant.{tenant_id}.incident.task.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/incidents/{incidentId}/tasks", SubjectTemplate: "tenant.{tenant_id}.incident.task.request.create", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "PATCH", Path: "/v1/incidents/{incidentId}/tasks/{taskId}", SubjectTemplate: "tenant.{tenant_id}.incident.task.request.update", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/incidents/{incidentId}/tasks/{taskId}", SubjectTemplate: "tenant.{tenant_id}.incident.task.request.delete", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 204},
	{Method: "GET", Path: "/v1/incidents/{incidentId}/watchers", SubjectTemplate: "tenant.{tenant_id}.incident.watcher.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/incidents/{incidentId}/watchers", SubjectTemplate: "tenant.{tenant_id}.incident.watcher.request.add", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/incidents/{incidentId}/watchers/{userId}", SubjectTemplate: "tenant.{tenant_id}.incident.watcher.request.remove", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 204},
	{Method: "GET", Path: "/v1/incidents/{incidentId}/audit", SubjectTemplate: "tenant.{tenant_id}.incident.audit.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// SLA endpoints (incident-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/sla-targets", SubjectTemplate: "tenant.{tenant_id}.incident.sla_target.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/sla-targets", SubjectTemplate: "tenant.{tenant_id}.incident.sla_target.request.create", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/sla-targets/{slaTargetId}", SubjectTemplate: "tenant.{tenant_id}.incident.sla_target.request.get", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/sla-targets/{slaTargetId}", SubjectTemplate: "tenant.{tenant_id}.incident.sla_target.request.update", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/sla-targets/{slaTargetId}", SubjectTemplate: "tenant.{tenant_id}.incident.sla_target.request.delete", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// =========================================================================
	// Escalation endpoints (incident-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/sla-targets/{slaTargetId}/escalation-rules", SubjectTemplate: "tenant.{tenant_id}.incident.escalation_rule.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/sla-targets/{slaTargetId}/escalation-rules", SubjectTemplate: "tenant.{tenant_id}.incident.escalation_rule.request.create", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/escalation-rules/{ruleId}", SubjectTemplate: "tenant.{tenant_id}.incident.escalation_rule.request.get", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/escalation-rules/{ruleId}", SubjectTemplate: "tenant.{tenant_id}.incident.escalation_rule.request.update", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "DELETE", Path: "/v1/escalation-rules/{ruleId}", SubjectTemplate: "tenant.{tenant_id}.incident.escalation_rule.request.delete", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 204},

	// =========================================================================
	// Business hours endpoints (incident-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/business-hours", SubjectTemplate: "tenant.{tenant_id}.incident.business_hours.request.list", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "POST", Path: "/v1/business-hours", SubjectTemplate: "tenant.{tenant_id}.incident.business_hours.request.create", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "GET", Path: "/v1/business-hours/{scheduleId}", SubjectTemplate: "tenant.{tenant_id}.incident.business_hours.request.get", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/business-hours/{scheduleId}", SubjectTemplate: "tenant.{tenant_id}.incident.business_hours.request.update", TargetService: "incident-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// Holiday management (under business hours)
	{Method: "POST", Path: "/v1/business-hours/{scheduleId}/holidays", SubjectTemplate: "tenant.{tenant_id}.incident-sla.holiday.request.create", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "DELETE", Path: "/v1/business-hours/{scheduleId}/holidays/{holidayId}", SubjectTemplate: "tenant.{tenant_id}.incident-sla.holiday.request.delete", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 204},
	{Method: "GET", Path: "/v1/business-hours/{scheduleId}/holidays", SubjectTemplate: "tenant.{tenant_id}.incident-sla.holiday.request.list", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// SLA timer status
	{Method: "GET", Path: "/v1/incidents/{incidentId}/sla", SubjectTemplate: "tenant.{tenant_id}.incident-sla.sla-timer.request.get-by-incident", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "GET", Path: "/v1/sla/timers/running", SubjectTemplate: "tenant.{tenant_id}.incident-sla.sla-timer.request.list-running", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// Escalation levels and actions
	{Method: "POST", Path: "/v1/escalation-rules/{ruleId}/levels", SubjectTemplate: "tenant.{tenant_id}.incident-sla.escalation-level.request.create", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "DELETE", Path: "/v1/escalation-rules/{ruleId}/levels/{levelId}", SubjectTemplate: "tenant.{tenant_id}.incident-sla.escalation-level.request.delete", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 204},
	{Method: "POST", Path: "/v1/escalation-levels/{levelId}/actions", SubjectTemplate: "tenant.{tenant_id}.incident-sla.escalation-action.request.create", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 201},
	{Method: "DELETE", Path: "/v1/escalation-actions/{actionId}", SubjectTemplate: "tenant.{tenant_id}.incident-sla.escalation-action.request.delete", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 204},
	{Method: "GET", Path: "/v1/escalation-rules/{ruleId}/executions", SubjectTemplate: "tenant.{tenant_id}.incident-sla.escalation.request.list-executions", TargetService: "incident-sla-service", Timeout: DefaultTimeout, SuccessStatus: 200},

	// =========================================================================
	// Branding / Locale endpoints (tenant-service)
	// =========================================================================
	{Method: "GET", Path: "/v1/branding", SubjectTemplate: "tenant.{tenant_id}.tenant.branding.request.get", TargetService: "tenant-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/branding", SubjectTemplate: "tenant.{tenant_id}.tenant.branding.request.update", TargetService: "tenant-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "GET", Path: "/v1/locale", SubjectTemplate: "tenant.{tenant_id}.tenant.locale.request.get", TargetService: "tenant-service", Timeout: DefaultTimeout, SuccessStatus: 200},
	{Method: "PATCH", Path: "/v1/locale", SubjectTemplate: "tenant.{tenant_id}.tenant.locale.request.update", TargetService: "tenant-service", Timeout: DefaultTimeout, SuccessStatus: 200},
}
