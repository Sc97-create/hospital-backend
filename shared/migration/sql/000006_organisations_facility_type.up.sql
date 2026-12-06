ALTER TABLE organisations
    ADD COLUMN IF NOT EXISTS facility_type_id uuid;

ALTER TABLE organisations DROP CONSTRAINT IF EXISTS fk_organisations_facility_type;

ALTER TABLE organisations
    ADD CONSTRAINT fk_organisations_facility_type
    FOREIGN KEY (facility_type_id) REFERENCES facility_types(id)
    ON UPDATE CASCADE ON DELETE RESTRICT;

CREATE INDEX IF NOT EXISTS idx_organisations_facility_type
    ON organisations (facility_type_id);
