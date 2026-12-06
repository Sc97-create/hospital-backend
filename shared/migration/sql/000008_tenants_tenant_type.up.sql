ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS tenant_type text;

ALTER TABLE tenants DROP CONSTRAINT IF EXISTS tenants_tenant_type_check;

ALTER TABLE tenants
    ADD CONSTRAINT tenants_tenant_type_check
    CHECK (tenant_type IS NULL OR tenant_type IN ('govt hospital', 'private hospital'));
