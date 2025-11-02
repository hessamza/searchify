CREATE TABLE IF NOT EXISTS index_job_progress (
      job_name TEXT PRIMARY KEY,
      last_updated_at TIMESTAMPTZ NOT NULL,
      last_id TEXT NOT NULL,
      batch_size INT NOT NULL,
      updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );