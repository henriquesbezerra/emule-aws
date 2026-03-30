package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"emule-aws/backend/internal/secretsmanager/domain"
)

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) Create(ctx context.Context, name, value string) (domain.Secret, error) {
	return r.CreateWithInput(ctx, domain.CreateSecretInput{
		Name:         name,
		SecretString: value,
	})
}

func (r *SQLiteRepository) createWithVersion(ctx context.Context, in domain.CreateSecretInput) (domain.Secret, error) {
	now := time.Now().UTC()
	versionID := in.ClientTokenID
	if versionID == "" {
		versionID = uuid.NewString()
	}
	versionStages := "AWSCURRENT"
	secretString := in.SecretString
	secretBinary := in.SecretBinary

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Secret{}, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO secrets(name, description, kms_key_id, created_at, updated_at)
		VALUES(?, ?, ?, ?, ?)`,
		in.Name, in.Description, in.KmsKeyID, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	if err != nil {
		return domain.Secret{}, err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO secret_versions(secret_name, version_id, value, secret_string, secret_binary, version_stages, created_at, is_current)
		VALUES(?, ?, ?, ?, ?, ?, ?, 1)`,
		in.Name, versionID, secretString, secretString, secretBinary, versionStages, now.Format(time.RFC3339Nano))
	if err != nil {
		return domain.Secret{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Secret{}, err
	}

	return domain.Secret{
		Name:          in.Name,
		Description:   in.Description,
		KmsKeyID:      in.KmsKeyID,
		SecretString:  secretString,
		SecretBinary:  secretBinary,
		VersionID:     versionID,
		VersionStages: []string{"AWSCURRENT"},
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (r *SQLiteRepository) CreateWithVersion(ctx context.Context, name, value, versionID string) (domain.Secret, error) {
	return r.createWithVersion(ctx, domain.CreateSecretInput{
		Name:          name,
		SecretString:  value,
		ClientTokenID: versionID,
	})
}

func (r *SQLiteRepository) CreateWithInput(ctx context.Context, in domain.CreateSecretInput) (domain.Secret, error) {
	return r.createWithVersion(ctx, in)
}

func (r *SQLiteRepository) Get(ctx context.Context, name string) (domain.Secret, error) {
	return r.GetVersion(ctx, name, "", "")
}

func (r *SQLiteRepository) GetVersion(ctx context.Context, name, versionID, versionStage string) (domain.Secret, error) {
	var s domain.Secret
	var created, updated string
	var deletedAt, recoveryEndsAt sql.NullString
	query := `
		SELECT s.name, s.description, s.kms_key_id, sv.secret_string, sv.secret_binary, sv.version_id, sv.version_stages, s.created_at, s.updated_at, s.deleted_at, s.recovery_ends_at
		FROM secrets s
		JOIN secret_versions sv ON sv.secret_name = s.name
		WHERE s.name = ?`
	args := []any{name}
	if versionID != "" {
		query += ` AND sv.version_id = ?`
		args = append(args, versionID)
	} else if versionStage != "" {
		query += ` AND instr(',' || sv.version_stages || ',', ',' || ? || ',') > 0`
		args = append(args, versionStage)
	} else {
		query += ` AND sv.is_current = 1`
	}
	query += ` ORDER BY sv.created_at DESC LIMIT 1`
	row := r.db.QueryRowContext(ctx, query, args...)
	var stages string
	if err := row.Scan(&s.Name, &s.Description, &s.KmsKeyID, &s.SecretString, &s.SecretBinary, &s.VersionID, &stages, &created, &updated, &deletedAt, &recoveryEndsAt); err != nil {
		return domain.Secret{}, err
	}
	s.VersionStages = parseStages(stages)
	s.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	s.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	if deletedAt.Valid {
		t, _ := time.Parse(time.RFC3339Nano, deletedAt.String)
		s.DeletedAt = &t
	}
	if recoveryEndsAt.Valid {
		t, _ := time.Parse(time.RFC3339Nano, recoveryEndsAt.String)
		s.RecoveryEndsAt = &t
	}
	return s, nil
}

func (r *SQLiteRepository) List(ctx context.Context) ([]domain.SecretSummary, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT name, description, kms_key_id, updated_at, deleted_at FROM secrets WHERE deleted_at IS NULL ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.SecretSummary{}
	for rows.Next() {
		var s domain.SecretSummary
		var updated string
		var deletedAt sql.NullString
		if err := rows.Scan(&s.Name, &s.Description, &s.KmsKeyID, &updated, &deletedAt); err != nil {
			return nil, err
		}
		s.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
		if deletedAt.Valid {
			t, _ := time.Parse(time.RFC3339Nano, deletedAt.String)
			s.DeletedAt = &t
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *SQLiteRepository) ListAll(ctx context.Context) ([]domain.SecretSummary, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT name, description, kms_key_id, updated_at, deleted_at FROM secrets ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.SecretSummary{}
	for rows.Next() {
		var s domain.SecretSummary
		var updated string
		var deletedAt sql.NullString
		if err := rows.Scan(&s.Name, &s.Description, &s.KmsKeyID, &updated, &deletedAt); err != nil {
			return nil, err
		}
		s.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
		if deletedAt.Valid {
			t, _ := time.Parse(time.RFC3339Nano, deletedAt.String)
			s.DeletedAt = &t
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *SQLiteRepository) Update(ctx context.Context, in domain.PutSecretInput) (domain.Secret, error) {
	current, err := r.Get(ctx, in.Name)
	if err != nil {
		return domain.Secret{}, err
	}
	if in.ExpectedVersionID != "" && in.ExpectedVersionID != current.VersionID {
		return domain.Secret{}, fmt.Errorf("expected %s got %s", in.ExpectedVersionID, current.VersionID)
	}

	now := time.Now().UTC()
	newVersion := in.NewVersionID
	if newVersion == "" {
		newVersion = uuid.NewString()
	}

	secretString := in.SecretString
	if secretString == "" {
		secretString = in.Value
	}
	versionStages := in.VersionStages
	if len(versionStages) == 0 {
		versionStages = []string{"AWSCURRENT"}
	}
	versionStagesRaw := strings.Join(versionStages, ",")

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Secret{}, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `UPDATE secret_versions SET is_current = 0 WHERE secret_name = ? AND is_current = 1`, in.Name)
	if err != nil {
		return domain.Secret{}, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO secret_versions(secret_name, version_id, value, secret_string, secret_binary, version_stages, created_at, is_current)
		VALUES(?, ?, ?, ?, ?, ?, ?, 1)`,
		in.Name, newVersion, secretString, secretString, in.SecretBinary, versionStagesRaw, now.Format(time.RFC3339Nano))
	if err != nil {
		return domain.Secret{}, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE secrets SET updated_at = ? WHERE name = ?`, now.Format(time.RFC3339Nano), in.Name)
	if err != nil {
		return domain.Secret{}, err
	}
	if in.Description != "" || in.KmsKeyID != "" {
		_, err = tx.ExecContext(ctx, `
			UPDATE secrets
			SET description = CASE WHEN ? != '' THEN ? ELSE description END,
			    kms_key_id = CASE WHEN ? != '' THEN ? ELSE kms_key_id END
			WHERE name = ?`,
			in.Description, in.Description, in.KmsKeyID, in.KmsKeyID, in.Name)
		if err != nil {
			return domain.Secret{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.Secret{}, err
	}

	return domain.Secret{
		Name:          in.Name,
		Description:   current.Description,
		KmsKeyID:      current.KmsKeyID,
		SecretString:  secretString,
		SecretBinary:  in.SecretBinary,
		VersionID:     newVersion,
		VersionStages: versionStages,
		CreatedAt:     current.CreatedAt,
		UpdatedAt:     now,
	}, nil
}

func (r *SQLiteRepository) Delete(ctx context.Context, name string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM secret_versions WHERE secret_name = ?`, name)
	if err != nil {
		return err
	}
	_, _ = res.RowsAffected()
	res, err = r.db.ExecContext(ctx, `DELETE FROM secret_tags WHERE secret_name = ?`, name)
	if err != nil {
		return err
	}
	res, err = r.db.ExecContext(ctx, `DELETE FROM secrets WHERE name = ?`, name)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *SQLiteRepository) SoftDelete(ctx context.Context, name string, recoveryWindowDays int, force bool) (time.Time, error) {
	now := time.Now().UTC()
	if force {
		tx, err := r.db.BeginTx(ctx, nil)
		if err != nil {
			return time.Time{}, err
		}
		defer tx.Rollback()

		if _, err := tx.ExecContext(ctx, `DELETE FROM secret_versions WHERE secret_name = ?`, name); err != nil {
			return time.Time{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM secret_tags WHERE secret_name = ?`, name); err != nil {
			return time.Time{}, err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM secrets WHERE name = ?`, name)
		if err != nil {
			return time.Time{}, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return time.Time{}, err
		}
		if n == 0 {
			return time.Time{}, sql.ErrNoRows
		}
		if err := tx.Commit(); err != nil {
			return time.Time{}, err
		}
		return now, nil
	}

	end := now.Add(time.Duration(recoveryWindowDays) * 24 * time.Hour)
	res, err := r.db.ExecContext(ctx, `UPDATE secrets SET deleted_at = ?, recovery_ends_at = ? WHERE name = ? AND deleted_at IS NULL`,
		now.Format(time.RFC3339Nano), end.Format(time.RFC3339Nano), name)
	if err != nil {
		return time.Time{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return time.Time{}, err
	}
	if n == 0 {
		return time.Time{}, sql.ErrNoRows
	}
	return end, nil
}

func (r *SQLiteRepository) Restore(ctx context.Context, name string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE secrets SET deleted_at = NULL, recovery_ends_at = NULL WHERE name = ? AND deleted_at IS NOT NULL`, name)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *SQLiteRepository) ListVersions(ctx context.Context, name string) ([]domain.SecretVersion, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT version_id, version_stages, created_at
		FROM secret_versions
		WHERE secret_name = ?
		ORDER BY created_at DESC`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.SecretVersion{}
	for rows.Next() {
		var v domain.SecretVersion
		var stages, created string
		if err := rows.Scan(&v.VersionID, &stages, &created); err != nil {
			return nil, err
		}
		v.VersionStages = parseStages(stages)
		v.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *SQLiteRepository) UpsertTags(ctx context.Context, name string, tags []domain.SecretTag) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, t := range tags {
		if strings.TrimSpace(t.Key) == "" {
			continue
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO secret_tags(secret_name, tag_key, tag_value)
			VALUES(?, ?, ?)
			ON CONFLICT(secret_name, tag_key) DO UPDATE SET tag_value = excluded.tag_value`,
			name, t.Key, t.Value)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *SQLiteRepository) DeleteTags(ctx context.Context, name string, keys []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, k := range keys {
		_, err := tx.ExecContext(ctx, `DELETE FROM secret_tags WHERE secret_name = ? AND tag_key = ?`, name, k)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *SQLiteRepository) ListTags(ctx context.Context, name string) ([]domain.SecretTag, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT tag_key, tag_value FROM secret_tags WHERE secret_name = ? ORDER BY tag_key`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.SecretTag{}
	for rows.Next() {
		var t domain.SecretTag
		if err := rows.Scan(&t.Key, &t.Value); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func IsConflictError(err error) bool {
	return err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, context.Canceled)
}

func parseStages(raw string) []string {
	if raw == "" {
		return []string{"AWSCURRENT"}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{"AWSCURRENT"}
	}
	return out
}
