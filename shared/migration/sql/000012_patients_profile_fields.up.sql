ALTER TABLE patients
  ADD COLUMN IF NOT EXISTS city varchar(100),
  ADD COLUMN IF NOT EXISTS date_of_birth date,
  ADD COLUMN IF NOT EXISTS policy_number text,
  ADD COLUMN IF NOT EXISTS photo_link text;

DROP INDEX IF EXISTS uni_patients_email_id;
DROP INDEX IF EXISTS idx_patients_email_id;
ALTER TABLE patients DROP CONSTRAINT IF EXISTS uni_patients_email_id;
ALTER TABLE patients DROP CONSTRAINT IF EXISTS patients_email_id_key;

CREATE UNIQUE INDEX IF NOT EXISTS idx_patients_email_id_not_blank
  ON patients (email_id)
  WHERE email_id IS NOT NULL AND btrim(email_id) <> '';
