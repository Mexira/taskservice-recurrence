CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	scheduled_at TIMESTAMPTZ NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	is_template BOOLEAN NOT NULL DEFAULT FALSE,
	source_task_id BIGINT NULL REFERENCES tasks(id) ON DELETE SET NULL,
	recurrence_type TEXT NULL,
	every_n_days INT NULL,
	day_of_month INT NULL,
	parity TEXT NULL,
	start_date DATE NULL,
	end_date DATE NULL,
	specific_dates JSONB NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_at ON tasks (scheduled_at);
CREATE INDEX IF NOT EXISTS idx_tasks_source_task_id ON tasks (source_task_id);
CREATE INDEX IF NOT EXISTS idx_tasks_is_template ON tasks (is_template);
