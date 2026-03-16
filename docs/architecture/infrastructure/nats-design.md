<!-- Generated: 2026-03-16T10:16:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# NATS JetStream Design

NATS JetStream is the sole inter-service transport. No HTTP between services. No gRPC anywhere.

## Deployment Topology

| Property | Prod | Staging | Dev |
|---|---|---|---|
| NATS Version | 2.10+ | 2.10+ | 2.10+ |
| Cluster Size | 3 nodes (Raft) | 3 nodes | 1 node |
| Namespace | `platform-nats` | `platform-nats` | `platform-nats` |
| Node Group | `nats-cluster` (tainted) | `general` | `general` |
| Storage Backend | File-based (PVC gp3) | File-based (PVC gp3) | File-based (PVC gp3) |
| Storage Per Node | 50 GiB | 20 GiB | 10 GiB |
| Max Memory | 1 GiB | 512 MiB | 256 MiB |
| TLS | cert-manager (internal CA) | cert-manager | Self-signed |
| Auth | Token-based (per-service) | Token-based | Token-based |

### Pod Resources (Production)

| Resource | Value |
|---|---|
| CPU Request | 500m |
| CPU Limit | 1000m |
| Memory Request | 512Mi |
| Memory Limit | 1Gi |
| Replicas | 3 (StatefulSet) |

### Persistence

```yaml
volumeClaimTemplates:
  - metadata:
      name: nats-data
    spec:
      accessModes: ["ReadWriteOnce"]
      storageClassName: gp3
      resources:
        requests:
          storage: 50Gi   # prod; 20Gi staging; 10Gi dev
```

---

## Subject Hierarchy

All subjects follow the canonical tenant-scoped pattern from the decomposition summary.

<!-- ASSUMPTION -- pending api-designer confirmation: Subject naming follows this pattern.
     api-designer owns the final subject naming convention per CLAUDE.md rule #7. -->

```
tenant.{tenant_id}.
  +-- identity.
  |   +-- user.{created|updated|deactivated}
  |   +-- user.password-reset.{requested|completed}
  |   +-- user.role.{assigned|removed}
  |   +-- user.authenticate
  |   +-- user.validate-session
  |   +-- user.get                         (request-reply)
  |   +-- user.roles                       (request-reply)
  |   +-- user.groups                      (request-reply)
  |   +-- session.force-logout
  |   +-- group.{created|updated|deleted}
  |   +-- group.role.{assigned|removed}
  |   +-- group.roles                      (request-reply)
  +-- access.
  |   +-- role.{created|updated|deactivated}
  |   +-- permission.changed
  |   +-- resolve                          (request-reply)
  |   +-- check                            (request-reply)
  |   +-- roles.list                       (request-reply)
  +-- org.
  |   +-- location.{created|updated|deleted}
  |   +-- department.{created|updated|deleted}
  |   +-- department.subtree               (request-reply)
  |   +-- user.context                     (request-reply)
  |   +-- location.tree                    (request-reply)
  |   +-- department.tree                  (request-reply)
  |   +-- user.assignment.changed
  +-- notification.
  |   +-- email.{sent|failed}
  |   +-- send                             (request-reply)
  |   +-- templates.list                   (request-reply)
  +-- account.
  |   +-- branding.{updated}
  |   +-- locale.{updated}
  |   +-- branding.get                     (request-reply)
  |   +-- settings.get                     (request-reply)
  +-- tenant.
      +-- provisioned
      +-- registered
      +-- suspended
      +-- migration.completed
      +-- status                           (request-reply)

tenant.resolve                             (request-reply, no tid prefix)
```

---

## Stream Definitions

### Design Principles

1. One stream per service domain -- aligns ownership with service boundaries
2. File-based storage -- durability across NATS restarts
3. WorkQueue retention for event streams -- messages removed after consumer ack
4. Separate streams for request-reply (ephemeral, no persistence needed)
5. Per-tenant filtering at consumer level via subject wildcards
6. R=3 replicas in prod for HA; R=1 in dev

### Event Streams

#### STREAM_IDENTITY

| Property | Prod | Dev |
|---|---|---|
| Name | `STREAM_IDENTITY` | `STREAM_IDENTITY` |
| Subjects | `tenant.*.identity.user.created`, `tenant.*.identity.user.updated`, `tenant.*.identity.user.deactivated`, `tenant.*.identity.user.password-reset.>`, `tenant.*.identity.user.role.>`, `tenant.*.identity.session.>`, `tenant.*.identity.group.>` | same |
| Storage | File | File |
| Retention | WorkQueue | WorkQueue |
| Max Age | 7 days | 1 day |
| Max Bytes | 1 GiB | 100 MiB |
| Replicas | 3 | 1 |
| Discard | Old | Old |
| Duplicate Window | 2 min | 2 min |
| Max Msg Size | 64 KiB | 64 KiB |

#### STREAM_ACCESS_CONTROL

| Property | Prod | Dev |
|---|---|---|
| Name | `STREAM_ACCESS_CONTROL` | `STREAM_ACCESS_CONTROL` |
| Subjects | `tenant.*.access.role.>`, `tenant.*.access.permission.>` | same |
| Storage | File | File |
| Retention | WorkQueue | WorkQueue |
| Max Age | 7 days | 1 day |
| Max Bytes | 256 MiB | 50 MiB |
| Replicas | 3 | 1 |

#### STREAM_ORG_STRUCTURE

| Property | Prod | Dev |
|---|---|---|
| Name | `STREAM_ORG_STRUCTURE` | `STREAM_ORG_STRUCTURE` |
| Subjects | `tenant.*.org.location.>`, `tenant.*.org.department.>`, `tenant.*.org.user.assignment.>` | same |
| Storage | File | File |
| Retention | WorkQueue | WorkQueue |
| Max Age | 7 days | 1 day |
| Max Bytes | 256 MiB | 50 MiB |
| Replicas | 3 | 1 |

#### STREAM_NOTIFICATION

| Property | Prod | Dev |
|---|---|---|
| Name | `STREAM_NOTIFICATION` | `STREAM_NOTIFICATION` |
| Subjects | `tenant.*.notification.email.>` | same |
| Storage | File | File |
| Retention | WorkQueue | WorkQueue |
| Max Age | 30 days | 1 day |
| Max Bytes | 1 GiB | 100 MiB |
| Replicas | 3 | 1 |

#### STREAM_ACCOUNT

| Property | Prod | Dev |
|---|---|---|
| Name | `STREAM_ACCOUNT` | `STREAM_ACCOUNT` |
| Subjects | `tenant.*.account.>` | same |
| Storage | File | File |
| Retention | WorkQueue | WorkQueue |
| Max Age | 7 days | 1 day |
| Max Bytes | 256 MiB | 50 MiB |
| Replicas | 3 | 1 |

#### STREAM_TENANT

| Property | Prod | Dev |
|---|---|---|
| Name | `STREAM_TENANT` | `STREAM_TENANT` |
| Subjects | `tenant.*.tenant.>`, `tenant.resolve` | same |
| Storage | File | File |
| Retention | WorkQueue | WorkQueue |
| Max Age | 30 days | 1 day |
| Max Bytes | 256 MiB | 50 MiB |
| Replicas | 3 | 1 |

#### STREAM_DLQ (Dead Letter Queue)

| Property | Prod | Dev |
|---|---|---|
| Name | `STREAM_DLQ` | `STREAM_DLQ` |
| Subjects | `dlq.>` | `dlq.>` |
| Storage | File | File |
| Retention | Limits | Limits |
| Max Age | 30 days | 7 days |
| Max Bytes | 512 MiB | 50 MiB |
| Replicas | 3 | 1 |

---

## Consumer Definitions

Durable, pull-based consumers with explicit ack.

### notification-service Consumers

| Consumer | Stream | Filter | Max Deliver | Ack Wait |
|---|---|---|---|---|
| `notif-user-welcome` | STREAM_IDENTITY | `tenant.*.identity.user.created` | 5 | 30s |
| `notif-password-reset` | STREAM_IDENTITY | `tenant.*.identity.user.password-reset.requested` | 5 | 30s |
| `notif-branding-refresh` | STREAM_ACCOUNT | `tenant.*.account.branding.updated` | 3 | 30s |
| `notif-tenant-seed` | STREAM_TENANT | `tenant.*.tenant.provisioned` | 3 | 60s |

### access-control-service Consumers

| Consumer | Stream | Filter | Max Deliver | Ack Wait |
|---|---|---|---|---|
| `acl-user-deactivated` | STREAM_IDENTITY | `tenant.*.identity.user.deactivated` | 3 | 10s |
| `acl-group-role-changed` | STREAM_IDENTITY | `tenant.*.identity.group.role.*` | 3 | 10s |
| `acl-user-role-changed` | STREAM_IDENTITY | `tenant.*.identity.user.role.*` | 3 | 10s |
| `acl-tenant-seed` | STREAM_TENANT | `tenant.*.tenant.provisioned` | 3 | 60s |

### org-structure-service Consumers

| Consumer | Stream | Filter | Max Deliver | Ack Wait |
|---|---|---|---|---|
| `org-user-deactivated` | STREAM_IDENTITY | `tenant.*.identity.user.deactivated` | 3 | 10s |
| `org-tenant-seed` | STREAM_TENANT | `tenant.*.tenant.provisioned` | 3 | 60s |

### identity-service Consumers

| Consumer | Stream | Filter | Max Deliver | Ack Wait |
|---|---|---|---|---|
| `identity-tenant-seed` | STREAM_TENANT | `tenant.*.tenant.provisioned` | 3 | 60s |

### account-service Consumers

| Consumer | Stream | Filter | Max Deliver | Ack Wait |
|---|---|---|---|---|
| `account-tenant-seed` | STREAM_TENANT | `tenant.*.tenant.provisioned` | 3 | 60s |

All consumers share these defaults:
- **Deliver Policy:** All
- **Replay Policy:** Instant
- **Max Ack Pending:** 1000
- **Inactive Threshold:** 5 min

---

## NATS KV Stores

| Bucket | Key Pattern | TTL | Replicas (Prod) | Purpose |
|---|---|---|---|---|
| `KV_PERMISSION_CACHE` | `{tenant_id}.{user_id}` | 5 min | 3 | Resolved effective permissions |
| `KV_SESSION_CACHE` | `{tenant_id}.{token_hash}` | Matches DB | 3 | Active session lookup |
| `KV_BRANDING_CACHE` | `{tenant_id}` | 10 min | 3 | Branding for notification rendering |
| `KV_TENANT_REGISTRY` | `{tenant_id}` | None | 3 | Tenant DB connection info (cached) |

---

## NATS Object Store

| Bucket | Key Pattern | Max Object | Purpose |
|---|---|---|---|
| `OS_ACCOUNT_LOGOS` | `{tenant_id}/{filename}` | 2 MiB | Tenant logo blobs |

---

## Per-Service NATS Permissions

| Service | Publish | Subscribe |
|---|---|---|
| api-gateway | `_INBOX.>` (reply subjects) | `tenant.>` (all events for WebSocket bridge) |
| identity-service | `tenant.*.identity.>` | `tenant.*.tenant.provisioned`, `_INBOX.>` |
| access-control-service | `tenant.*.access.>` | `tenant.*.identity.user.deactivated`, `tenant.*.identity.*.role.*`, `tenant.*.identity.group.role.*`, `tenant.*.tenant.provisioned`, `_INBOX.>` |
| org-structure-service | `tenant.*.org.>` | `tenant.*.identity.user.deactivated`, `tenant.*.tenant.provisioned`, `_INBOX.>` |
| notification-service | `tenant.*.notification.>` | `tenant.*.identity.user.created`, `tenant.*.identity.user.password-reset.requested`, `tenant.*.account.branding.updated`, `tenant.*.tenant.provisioned`, `_INBOX.>` |
| account-service | `tenant.*.account.>` | `tenant.*.tenant.provisioned`, `_INBOX.>` |
| tenant-service | `tenant.*.tenant.>`, `tenant.resolve` | `_INBOX.>` |

All services additionally have publish permission to `dlq.>` for dead-letter routing.

---

## Message Envelope

<!-- ASSUMPTION -- pending api-designer confirmation: api-designer owns the message envelope format. -->

```json
{
  "event_id": "uuid-v4",
  "event_type": "identity.user.created",
  "tenant_id": "uuid-v4",
  "timestamp": "2026-03-16T10:00:00Z",
  "source": "identity-service",
  "correlation_id": "uuid-v4",
  "data": {}
}
```

### NATS Headers

| Header | Value |
|---|---|
| `Nats-Msg-Id` | Deduplication ID (same as `event_id`) |
| `traceparent` | W3C trace context |
| `tracestate` | W3C trace state |
| `tenant-id` | Tenant ID (for filtering) |

---

## Monitoring

| Metric | Alert Threshold | Action |
|---|---|---|
| `nats_jetstream_consumer_num_pending` | > 500 for 5 min | Scale consumer service |
| `nats_jetstream_consumer_num_redeliveries` | > 50 in 5 min | Check consumer health |
| `nats_jetstream_stream_bytes` | > 80% max_bytes | Purge or increase limit |
| `nats_server_mem_bytes` | > 80% limit | Investigate memory pressure |
| `nats_jetstream_server_store_bytes` | > 80% PVC | Expand PVC or purge |

---

## Revision History

| Date | Run | Change |
|---|---|---|
| 2026-03-16 | 858978e0 | Full rewrite: updated subjects to match decomposition (domain-prefixed), added STREAM_TENANT, added tenant.provisioned consumers for all services, added KV/Object Store buckets, added per-environment sizing, added api-gateway NATS permissions, removed gRPC references |
| 2026-03-10 | 4f5f5de0 | Initial design. 5 streams, 7 consumers, DLQ. |
