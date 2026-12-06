ALTER TABLE organisations
    ADD COLUMN IF NOT EXISTS facility_name varchar(255);
