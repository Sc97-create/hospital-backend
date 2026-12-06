ALTER TABLE appointments
  ALTER COLUMN doctor_id DROP NOT NULL,
  ALTER COLUMN start_time DROP NOT NULL,
  ALTER COLUMN end_time DROP NOT NULL;

ALTER TABLE appointments
  ADD COLUMN IF NOT EXISTS appointment_type text;
