DROP INDEX IF EXISTS idx_organisations_facility_type;

ALTER TABLE organisations DROP CONSTRAINT IF EXISTS fk_organisations_facility_type;

ALTER TABLE organisations DROP COLUMN IF EXISTS facility_type_id;
