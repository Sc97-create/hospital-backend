DROP INDEX IF EXISTS idx_customers_mobile_no;

ALTER TABLE customers DROP COLUMN IF EXISTS mobile_no;

ALTER TABLE organisations DROP COLUMN IF EXISTS pincode;

ALTER TABLE organisations RENAME COLUMN hospital_name TO legal_entity_name;
