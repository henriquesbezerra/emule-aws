package sqlite

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
	"strings"
)

func Open(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	if err := migrate(ctx, db); err != nil {
		return nil, err
	}
	return db, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS secrets (
			name TEXT PRIMARY KEY,
			description TEXT NOT NULL DEFAULT '',
			kms_key_id TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			deleted_at TEXT NULL,
			recovery_ends_at TEXT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS secret_versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			secret_name TEXT NOT NULL,
			version_id TEXT NOT NULL,
			secret_string TEXT NOT NULL DEFAULT '',
			secret_binary TEXT NOT NULL DEFAULT '',
			version_stages TEXT NOT NULL DEFAULT 'AWSCURRENT',
			created_at TEXT NOT NULL,
			is_current INTEGER NOT NULL DEFAULT 0,
			UNIQUE(secret_name, version_id),
			FOREIGN KEY(secret_name) REFERENCES secrets(name)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_secret_versions_current ON secret_versions(secret_name, is_current);`,
		`CREATE TABLE IF NOT EXISTS secret_tags (
			secret_name TEXT NOT NULL,
			tag_key TEXT NOT NULL,
			tag_value TEXT NOT NULL DEFAULT '',
			PRIMARY KEY(secret_name, tag_key),
			FOREIGN KEY(secret_name) REFERENCES secrets(name)
		);`,
		`ALTER TABLE secrets ADD COLUMN description TEXT NOT NULL DEFAULT '';`,
		`ALTER TABLE secrets ADD COLUMN kms_key_id TEXT NOT NULL DEFAULT '';`,
		`ALTER TABLE secrets ADD COLUMN deleted_at TEXT NULL;`,
		`ALTER TABLE secrets ADD COLUMN recovery_ends_at TEXT NULL;`,
		`ALTER TABLE secret_versions ADD COLUMN secret_string TEXT NOT NULL DEFAULT '';`,
		`ALTER TABLE secret_versions ADD COLUMN secret_binary TEXT NOT NULL DEFAULT '';`,
		`ALTER TABLE secret_versions ADD COLUMN version_stages TEXT NOT NULL DEFAULT 'AWSCURRENT';`,
		`ALTER TABLE secret_versions ADD COLUMN value TEXT NOT NULL DEFAULT '';`,
		`UPDATE secret_versions SET secret_string = value WHERE secret_string = '' AND value != '';`,
	}

	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			errMsg := strings.ToLower(err.Error())
			if strings.Contains(errMsg, "duplicate column name") || strings.Contains(errMsg, "no such column: value") {
				continue
			}
			return err
		}
	}
	return nil
}
