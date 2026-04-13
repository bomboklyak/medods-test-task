ALTER TABLE tasks
ADD COLUMN IF NOT EXISTS is_recurring BOOLEAN NOT NULL DEFAULT FALSE,
ADD COLUMN IF NOT EXISTS recurrence_type TEXT NOT NULL DEFAULT 'none',
ADD COLUMN IF NOT EXISTS recurrence_interval_days INTEGER NULL,
ADD COLUMN IF NOT EXISTS recurrence_day_of_month INTEGER NULL,
ADD COLUMN IF NOT EXISTS recurrence_specific_dates DATE[] NULL,
ADD COLUMN IF NOT EXISTS recurrence_anchor_date DATE NULL,
ADD COLUMN IF NOT EXISTS template_id BIGINT NULL REFERENCES tasks(id) ON DELETE CASCADE,
ADD COLUMN IF NOT EXISTS scheduled_for DATE NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_is_recurring ON tasks (is_recurring);
CREATE INDEX IF NOT EXISTS idx_tasks_template_id ON tasks (template_id);
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_for ON tasks (scheduled_for);

CREATE UNIQUE INDEX IF NOT EXISTS uq_tasks_template_schedule
ON tasks (template_id, scheduled_for)
WHERE template_id IS NOT NULL AND scheduled_for IS NOT NULL;
