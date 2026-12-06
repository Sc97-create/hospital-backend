ALTER TABLE appointments
  DROP COLUMN IF EXISTS appointment_type;

ALTER TABLE appointments
  ALTER COLUMN doctor_id SET NOT NULL,
  ALTER COLUMN start_time SET NOT NULL,
  ALTER COLUMN end_time SET NOT NULL;
