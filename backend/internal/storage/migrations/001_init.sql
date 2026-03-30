CREATE TABLE IF NOT EXISTS secrets (
  name TEXT PRIMARY KEY,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS secret_versions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  secret_name TEXT NOT NULL,
  version_id TEXT NOT NULL,
  value TEXT NOT NULL,
  created_at TEXT NOT NULL,
  is_current INTEGER NOT NULL DEFAULT 0,
  UNIQUE(secret_name, version_id),
  FOREIGN KEY(secret_name) REFERENCES secrets(name)
);

CREATE INDEX IF NOT EXISTS idx_secret_versions_current ON secret_versions(secret_name, is_current);
