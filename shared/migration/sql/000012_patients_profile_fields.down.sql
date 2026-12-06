DROP INDEX IF EXISTS idx_patients_email_id_not_blank;

ALTER TABLE patients
  DROP COLUMN IF EXISTS photo_link,
  DROP COLUMN IF EXISTS policy_number,
  DROP COLUMN IF EXISTS date_of_birth,
  DROP COLUMN IF EXISTS city;

CREATE UNIQUE INDEX IF NOT EXISTS uni_patients_email_id ON patients (email_id);
