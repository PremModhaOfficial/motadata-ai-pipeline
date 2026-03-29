-- Reverse of 000009_seed_sla_defaults

DELETE FROM :schema.sla_targets
WHERE policy_id = '00000000-0000-0000-0002-000000000001'::UUID;

DELETE FROM :schema.sla_policies
WHERE id = '00000000-0000-0000-0002-000000000001'::UUID;
