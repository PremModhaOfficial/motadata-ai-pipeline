<!-- Generated: 2026-03-16T10:22:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Indexing Strategy

## Principles

1. **Query-driven**: Every index exists to serve a specific, known access pattern.
2. **Partial indexes**: Use `WHERE` clauses to reduce index size on sparse columns (active users, non-invalidated sessions, unpublished outbox events).
3. **GIN for full-text search**: tsvector generated columns on users; `USING GIN` index for `to_tsvector` output.
4. **No over-indexing**: Indexes add write overhead. Only create what the application actually queries.
5. **No tenant_id in indexes**: With database-per-tenant, each database is single-tenant — no tenant filtering needed.

## identity-service

### users
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_users | B-tree (PK) | id | — | Point lookup by ID |
| uq_users_email | B-tree (UNIQUE) | email | — | Login by email; uniqueness enforcement |
| idx_users_email_lower | B-tree | lower(email) | — | Case-insensitive email search |
| idx_users_status | B-tree | status | — | Filter users by status in directory |
| idx_users_location_id | B-tree | location_id | WHERE NOT NULL | Filter users by location |
| idx_users_department_id | B-tree | department_id | WHERE NOT NULL | Filter users by department |
| idx_users_last_login | B-tree | last_login_at DESC NULLS LAST | — | Sort directory by last login |
| idx_users_created_at | B-tree | created_at DESC | — | Sort directory by creation date |
| idx_users_active | B-tree | created_at DESC | WHERE status='active' | Active-only directory listing |
| idx_users_fts | GIN | search_vector (generated tsvector) | — | Full-text search on name+email |

### sessions
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_sessions | B-tree (PK) | id | — | Point lookup |
| uq_sessions_token_hash | B-tree (UNIQUE) | token_hash | — | Uniqueness |
| idx_sessions_user_id | B-tree | user_id | — | All sessions for force-logout |
| idx_sessions_active_token | B-tree | token_hash | WHERE invalidated_at IS NULL | Token validation (hot path, every request) |
| idx_sessions_active_user | B-tree | user_id | WHERE invalidated_at IS NULL | Active session count per user |
| idx_sessions_expires | B-tree | expires_at | WHERE invalidated_at IS NULL | Background expiry job |

### password_reset_tokens
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_password_reset_tokens | B-tree (PK) | id | — | Point lookup |
| uq_prt_token_hash | B-tree (UNIQUE) | token_hash | — | Uniqueness |
| idx_prt_user_id | B-tree | user_id | — | Tokens per user |
| idx_prt_expires | B-tree | expires_at | — | Cleanup job |
| idx_prt_unused | B-tree | token_hash | WHERE used_at IS NULL | Token validation lookup |

### groups
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_groups | B-tree (PK) | id | — | Point lookup |
| uq_groups_name | B-tree (UNIQUE) | name | — | Uniqueness |
| idx_groups_name | B-tree | name | — | Name search in group picker |

### user_role_assignments
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_user_role_assignments | B-tree (PK) | id | — | Point lookup |
| uq_ura_user_role | B-tree (UNIQUE) | user_id, role_id | — | Duplicate prevention |
| idx_ura_user_id | B-tree | user_id | — | All roles for a user (permission resolution) |
| idx_ura_role_id | B-tree | role_id | — | All users with a given role |

### user_group_memberships
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_user_group_memberships | B-tree (PK) | id | — | Point lookup |
| uq_ugm_user_group | B-tree (UNIQUE) | user_id, group_id | — | Duplicate prevention |
| idx_ugm_user_id | B-tree | user_id | — | All groups for a user |
| idx_ugm_group_id | B-tree | group_id | — | All members of a group |

### group_role_assignments
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_group_role_assignments | B-tree (PK) | id | — | Point lookup |
| uq_gra_group_role | B-tree (UNIQUE) | group_id, role_id | — | Duplicate prevention |
| idx_gra_group_id | B-tree | group_id | — | All roles for a group (permission resolution) |
| idx_gra_role_id | B-tree | role_id | — | All groups with a given role |

### credential_audit_log
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_credential_audit_log | B-tree (PK) | id | — | Point lookup |
| idx_cal_user_event | B-tree | user_id, created_at DESC | — | Auth history for user (admin view) |
| idx_cal_event_type | B-tree | event_type, created_at DESC | — | Filter by event type |
| idx_cal_created_at | B-tree | created_at DESC | — | Retention cleanup job |

### outbox_events (identity-service)
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_outbox_events | B-tree (PK) | id | — | Point lookup |
| idx_outbox_unpublished | B-tree | created_at ASC | WHERE published_at IS NULL | Outbox poller (hot path) |
| idx_outbox_aggregate | B-tree | aggregate_id | — | Lookup events by aggregate |

## access-control-service

### roles
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_roles | B-tree (PK) | id | — | Point lookup |
| uq_roles_name | B-tree (UNIQUE) | name | — | Uniqueness |
| idx_roles_status | B-tree | status | — | Active roles listing |
| idx_roles_is_seed | B-tree | is_seed | WHERE is_seed=TRUE | Seed role protection checks |
| idx_roles_active | B-tree | name | WHERE status='active' | Active role listing in picker |

### entity_action_catalog
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_entity_action_catalog | B-tree (PK) | id | — | Point lookup |
| uq_eac_entity_action | B-tree (UNIQUE) | entity, action | — | Duplicate prevention |
| idx_eac_module | B-tree | module | — | Filter catalog by module |
| idx_eac_entity | B-tree | entity | — | Filter by entity |

### permissions
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_permissions | B-tree (PK) | id | — | Point lookup |
| uq_permissions_role_entity_action | B-tree (UNIQUE) | role_id, entity, action | — | One scope per entity-action per role |
| idx_permissions_role_id | B-tree | role_id | — | All permissions for a role |
| idx_permissions_entity | B-tree | entity | — | Permissions for a given entity |
| idx_permissions_entity_action | B-tree | entity, action | — | Roles granting a given permission |

## org-structure-service

### locations
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_locations | B-tree (PK) | id | — | Point lookup |
| uq_locations_name_parent | B-tree (UNIQUE) | name, parent_id | — | Unique name within parent |
| idx_locations_parent_id | B-tree | parent_id | WHERE NOT NULL | Fetch children of a node |
| idx_locations_path | B-tree (text_pattern_ops) | path | — | LIKE 'prefix%' descendant query |
| idx_locations_depth | B-tree | depth | — | Filter by tree level |

### departments
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_departments | B-tree (PK) | id | — | Point lookup |
| uq_departments_name_parent | B-tree (UNIQUE) | name, parent_id | — | Unique name within parent |
| idx_departments_parent_id | B-tree | parent_id | WHERE NOT NULL | Fetch children |
| idx_departments_path | B-tree (text_pattern_ops) | path | — | LIKE 'prefix%' descendant query |
| idx_departments_depth | B-tree | depth | — | Filter by tree level |

### department_closures
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_department_closures | B-tree (PK) | ancestor_id, descendant_id | — | Composite PK |
| idx_dc_ancestor | B-tree | ancestor_id | — | ABAC "my_department" subtree (primary ABAC query) |
| idx_dc_descendant | B-tree | descendant_id | — | All ancestors of a node (closure maintenance) |
| idx_dc_ancestor_depth | B-tree | ancestor_id, depth | — | Direct children only (depth=1) |

## notification-service

### smtp_configurations
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_smtp_configurations | B-tree (PK) | id | — | Singleton fetch |

### email_templates
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_email_templates | B-tree (PK) | id | — | Point lookup |
| uq_email_templates_event_type | B-tree (UNIQUE) | event_type | — | One template per event type |
| idx_templates_event_type | B-tree | event_type | — | Template resolution (hot path: per notification) |
| idx_templates_category | B-tree | category | — | Filter by category in admin UI |
| idx_templates_enabled | B-tree | event_type | WHERE is_enabled=TRUE | Skip disabled templates early |

### delivery_records
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_delivery_records | B-tree (PK) | id | — | Point lookup |
| idx_delivery_template_id | B-tree | template_id | — | Delivery history per template |
| idx_delivery_status | B-tree | status | — | Failed/queued delivery dashboard |
| idx_delivery_created_at | B-tree | created_at DESC | — | Recent deliveries; retention query |
| idx_delivery_queued | B-tree | created_at ASC | WHERE status='queued' | Retry poller |

## account-service

### account_settings
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_account_settings | B-tree (PK) | id | — | Singleton fetch (1 row) |

## tenant-service (control-plane)

### tenants
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_tenants | B-tree (PK) | id | — | Point lookup by UUID |
| uq_tenants_name | B-tree (UNIQUE) | name | — | Uniqueness |
| uq_tenants_db_name | B-tree (UNIQUE) | db_name | — | Prevent duplicate DB names |
| idx_tenants_name | B-tree | name | — | TenantDBResolver lookup |
| idx_tenants_status | B-tree | status | — | Active tenant list for migration runner |

### tenant_migration_log
| Index | Type | Columns | Condition | Serves |
|---|---|---|---|---|
| pk_tenant_migration_log | B-tree (PK) | id | — | Point lookup |
| idx_tml_tenant_id | B-tree | tenant_id, applied_at DESC | — | Migration history per tenant |
| idx_tml_version | B-tree | migration_version | — | Tenants at a given version |
| idx_tml_version_tenant | B-tree | migration_version, tenant_id | — | Version progress monitoring |

## Hot Path Indexes (Latency-Critical)

| Rank | Index | Why Critical |
|---|---|---|
| 1 | idx_sessions_active_token | Every authenticated request validates the session token |
| 2 | idx_templates_event_type | Every notification resolves template by event_type |
| 3 | uq_users_email | Every login authenticates by email |
| 4 | idx_ura_user_id | Permission resolution: user's direct roles |
| 5 | idx_ugm_user_id | Permission resolution: user's groups |
| 6 | idx_gra_group_id | Permission resolution: group's roles |
| 7 | idx_permissions_role_id | Permission resolution: role's permissions |
| 8 | idx_dc_ancestor | ABAC "my_department" scope: subtree query |
| 9 | idx_outbox_unpublished | Outbox poller: fetch undelivered events (all services) |

## Index Maintenance

- `REINDEX CONCURRENTLY`: schedule for high-write tables (sessions, delivery_records, credential_audit_log)
- `VACUUM ANALYZE`: ensure autovacuum tuning on sessions (high churn from expiry/invalidation)
- **Bloat monitoring**: sessions table has high insert+update churn; monitor index bloat
- `CREATE INDEX CONCURRENTLY`: use for production schema upgrades to avoid table locks (mark migration `-- migrate:no-transaction`)

## Revision History

- 2026-03-16T10:22:00Z (Run 858978e0): Full rewrite. Added tenant-service control-plane indexes.
  Added outbox_events table indexes for all services. Removed portal_configurations.
  Added idx_users_active partial index. Updated delivery_records index for retry poller.
- 2026-03-10T05:17:00Z (Run 4f5f5de0): Initial index strategy. 5 services.
