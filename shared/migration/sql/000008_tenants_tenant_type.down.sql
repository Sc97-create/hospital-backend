ALTER TABLE tenants DROP CONSTRAINT IF EXISTS tenants_tenant_type_check;

ALTER TABLE tenants DROP COLUMN IF EXISTS tenant_type;
