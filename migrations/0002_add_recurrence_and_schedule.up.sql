ALTER TABLE tasks
  ADD COLUMN IF NOT EXISTS template_id BIGINT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  ADD COLUMN IF NOT EXISTS scheduled_for DATE NULL,
  ADD COLUMN IF NOT EXISTS recurrence_type TEXT NULL,
  ADD COLUMN IF NOT EXISTS recurrence_every_n_days INT NULL,
  ADD COLUMN IF NOT EXISTS recurrence_day_of_month INT NULL,
  ADD COLUMN IF NOT EXISTS recurrence_dates DATE[] NULL,
  ADD COLUMN IF NOT EXISTS recurrence_parity TEXT NULL,
  ADD COLUMN IF NOT EXISTS recurrence_start_date DATE NULL;

CREATE UNIQUE INDEX IF NOT EXISTS ux_tasks_template_scheduled_for
  ON tasks(template_id, scheduled_for)
  WHERE template_id IS NOT NULL AND scheduled_for IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_for ON tasks (scheduled_for);
CREATE INDEX IF NOT EXISTS idx_tasks_template_id ON tasks (template_id);
CREATE INDEX IF NOT EXISTS idx_tasks_recurrence_type ON tasks (recurrence_type);

