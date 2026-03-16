-- =============================================================================
-- org-structure-service Database Schema
-- Service: org-structure-service (Bounded Context: Org Structure)
-- Database: PostgreSQL 16 — per-tenant dedicated database
-- Multi-tenancy: database-per-tenant (NO tenant_id columns)
-- Run: 858978e0-72d7-4160-8f9a-9494cf138bb9
-- Applied via: golang-migrate during tenant provisioning
-- =============================================================================
-- Design notes:
--   Location: self-referential adjacency + materialized path for tree display
--     and prefix-based descendant queries. No closure table — Location is not
--     used as an ABAC scope (only Department is).
--
--   Department: self-referential adjacency + materialized path + closure table.
--     The closure table (department_closures) enables O(1) subtree queries
--     required for ABAC "my_department" scope: "all departments in subtree of X".
--
--   Closure table maintenance: INSERT / UPDATE / DELETE of department nodes
--     MUST maintain department_closures via application logic (no DB triggers
--     to keep logic testable and explicit in Go).
-- =============================================================================

-- =============================================================================
-- updated_at trigger function
-- =============================================================================

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- =============================================================================
-- Table: locations
-- Aggregate Root for Location entity.
-- Hierarchical parent-child tree with adjacency list + materialized path.
-- path: "/" + ancestor-ids + "/" + self-id (e.g., "/root-id/region-id/site-id").
-- depth: 0 for root nodes.
-- Deletion blocked at application layer if users are assigned here
--   (cross-service check via NATS: tenant.{tid}.identity.user.get).
-- =============================================================================

CREATE TABLE locations (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    name        VARCHAR(200) NOT NULL,
    parent_id   UUID,
    path        TEXT        NOT NULL,
    depth       INT         NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_locations PRIMARY KEY (id),
    CONSTRAINT fk_locations_parent FOREIGN KEY (parent_id)
        REFERENCES locations (id) ON DELETE RESTRICT,
    CONSTRAINT uq_locations_name_parent UNIQUE (name, parent_id),
    CONSTRAINT chk_locations_depth CHECK (depth >= 0),
    CONSTRAINT chk_locations_no_self_ref CHECK (id != parent_id)
);

-- parent_id index: fetch children of a node
CREATE INDEX idx_locations_parent_id ON locations (parent_id)
    WHERE parent_id IS NOT NULL;
-- path prefix scan: find all descendants using LIKE '/prefix/%'
CREATE INDEX idx_locations_path ON locations USING btree (path text_pattern_ops);
CREATE INDEX idx_locations_depth ON locations (depth);

CREATE TRIGGER trg_locations_updated_at
    BEFORE UPDATE ON locations
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- Table: departments
-- Aggregate Root for Department entity.
-- Same structure as locations; additionally backed by closure table for ABAC.
-- =============================================================================

CREATE TABLE departments (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    name        VARCHAR(200) NOT NULL,
    parent_id   UUID,
    path        TEXT        NOT NULL,
    depth       INT         NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_departments PRIMARY KEY (id),
    CONSTRAINT fk_departments_parent FOREIGN KEY (parent_id)
        REFERENCES departments (id) ON DELETE RESTRICT,
    CONSTRAINT uq_departments_name_parent UNIQUE (name, parent_id),
    CONSTRAINT chk_departments_depth CHECK (depth >= 0),
    CONSTRAINT chk_departments_no_self_ref CHECK (id != parent_id)
);

CREATE INDEX idx_departments_parent_id ON departments (parent_id)
    WHERE parent_id IS NOT NULL;
CREATE INDEX idx_departments_path  ON departments USING btree (path text_pattern_ops);
CREATE INDEX idx_departments_depth ON departments (depth);

CREATE TRIGGER trg_departments_updated_at
    BEFORE UPDATE ON departments
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- Table: department_closures
-- Closure table for efficient subtree queries on Department.
-- Every (ancestor, descendant, depth) triple is maintained here.
-- A node is its own ancestor at depth=0.
--
-- ABAC "my_department" scope query:
--   SELECT descendant_id FROM department_closures WHERE ancestor_id = $user_dept_id
--   Returns: user's department + all descendant departments (subtree)
--
-- Closure maintenance rules (application layer):
--   INSERT dept: add (new_dept, new_dept, 0) + all (ancestor, new_dept, ancestor_depth+1)
--   DELETE dept: remove all rows where descendant_id = deleted_id (CASCADE handles this)
--   MOVE dept: delete + re-insert all closure rows for subtree (expensive; log warning)
--
-- ON DELETE CASCADE ensures orphaned rows are cleaned up automatically.
-- =============================================================================

CREATE TABLE department_closures (
    ancestor_id   UUID NOT NULL,
    descendant_id UUID NOT NULL,
    depth         INT  NOT NULL,

    CONSTRAINT pk_department_closures PRIMARY KEY (ancestor_id, descendant_id),
    CONSTRAINT fk_dc_ancestor FOREIGN KEY (ancestor_id)
        REFERENCES departments (id) ON DELETE CASCADE,
    CONSTRAINT fk_dc_descendant FOREIGN KEY (descendant_id)
        REFERENCES departments (id) ON DELETE CASCADE,
    CONSTRAINT chk_dc_depth CHECK (depth >= 0)
);

-- Primary ABAC query: all descendants of a given department
CREATE INDEX idx_dc_ancestor   ON department_closures (ancestor_id);
-- Reverse lookup: all ancestors of a given department (used during INSERT maintenance)
CREATE INDEX idx_dc_descendant ON department_closures (descendant_id);
-- Filter by depth: direct children only (depth=1)
CREATE INDEX idx_dc_ancestor_depth ON department_closures (ancestor_id, depth);

-- =============================================================================
-- Table: outbox_events
-- Transactional outbox for NATS JetStream event publishing.
-- Events: org.location.created/updated/deleted, org.department.created/updated/deleted,
--         org.user.assignment.changed
-- =============================================================================

CREATE TABLE outbox_events (
    id           UUID        NOT NULL DEFAULT gen_random_uuid(),
    aggregate_id UUID        NOT NULL,
    event_type   VARCHAR(200) NOT NULL,
    nats_subject VARCHAR(500) NOT NULL,
    payload      JSONB        NOT NULL,
    published_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_outbox_events PRIMARY KEY (id)
);

CREATE INDEX idx_outbox_unpublished ON outbox_events (created_at ASC)
    WHERE published_at IS NULL;
CREATE INDEX idx_outbox_aggregate ON outbox_events (aggregate_id);
