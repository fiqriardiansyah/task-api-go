ALTER TABLE tasks
    RENAME COLUMN due_date TO due_date_at;
ALTER TABLE tasks
ALTER COLUMN due_date_at TYPE TIMESTAMPTZ,
ALTER COLUMN due_date_at SET DEFAULT now();
