DROP INDEX IF EXISTS idx_org_doctor_start;

ALTER TABLE appointments
  DROP COLUMN IF EXISTS start_time,
  DROP COLUMN IF EXISTS end_time;
