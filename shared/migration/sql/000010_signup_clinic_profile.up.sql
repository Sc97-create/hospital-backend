DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = current_schema()
      AND table_name = 'organisations'
      AND column_name = 'legal_entity_name'
  ) AND NOT EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = current_schema()
      AND table_name = 'organisations'
      AND column_name = 'hospital_name'
  ) THEN
    ALTER TABLE organisations RENAME COLUMN legal_entity_name TO hospital_name;
  ELSIF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = current_schema()
      AND table_name = 'organisations'
      AND column_name = 'legal_entity_name'
  ) THEN
    UPDATE organisations
    SET hospital_name = legal_entity_name
    WHERE hospital_name IS NULL OR btrim(hospital_name) = '';
    ALTER TABLE organisations DROP COLUMN legal_entity_name;
  END IF;
END $$;

ALTER TABLE organisations
  ADD COLUMN IF NOT EXISTS pincode varchar(6);

ALTER TABLE organisations
  ALTER COLUMN license_number DROP NOT NULL,
  ALTER COLUMN license_expiry DROP NOT NULL,
  ALTER COLUMN gstin DROP NOT NULL,
  ALTER COLUMN address DROP NOT NULL,
  ALTER COLUMN data_sharing DROP NOT NULL;

ALTER TABLE customers
  ADD COLUMN IF NOT EXISTS mobile_no varchar(15);

CREATE UNIQUE INDEX IF NOT EXISTS idx_customers_mobile_no
  ON customers (mobile_no)
  WHERE mobile_no IS NOT NULL AND mobile_no <> '';
