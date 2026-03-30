package unit

import (
	"context"
	"testing"
	"time"

	"emule-aws/backend/internal/secretsmanager/domain"
	"emule-aws/backend/internal/secretsmanager/service"
)

type fakeRepo struct{}

func (f *fakeRepo) Create(ctx context.Context, name, value string) (domain.Secret, error) {
	return domain.Secret{Name: name, SecretString: value, VersionID: "v1"}, nil
}
func (f *fakeRepo) CreateWithVersion(ctx context.Context, name, value, versionID string) (domain.Secret, error) {
	if versionID == "" {
		versionID = "v1"
	}
	return domain.Secret{Name: name, SecretString: value, VersionID: versionID}, nil
}
func (f *fakeRepo) CreateWithInput(ctx context.Context, in domain.CreateSecretInput) (domain.Secret, error) {
	v := in.ClientTokenID
	if v == "" {
		v = "v1"
	}
	return domain.Secret{Name: in.Name, SecretString: in.SecretString, SecretBinary: in.SecretBinary, VersionID: v}, nil
}
func (f *fakeRepo) Get(ctx context.Context, name string) (domain.Secret, error) {
	return domain.Secret{Name: name, SecretString: "x", VersionID: "v1"}, nil
}
func (f *fakeRepo) GetVersion(ctx context.Context, name, versionID, versionStage string) (domain.Secret, error) {
	if versionID == "" {
		versionID = "v1"
	}
	stages := []string{"AWSCURRENT"}
	if versionStage != "" {
		stages = []string{versionStage}
	}
	return domain.Secret{Name: name, SecretString: "x", VersionID: versionID, VersionStages: stages}, nil
}
func (f *fakeRepo) List(ctx context.Context) ([]domain.SecretSummary, error) {
	return []domain.SecretSummary{}, nil
}
func (f *fakeRepo) ListAll(ctx context.Context) ([]domain.SecretSummary, error) {
	return []domain.SecretSummary{}, nil
}
func (f *fakeRepo) Update(ctx context.Context, in domain.PutSecretInput) (domain.Secret, error) {
	v := in.Value
	if v == "" {
		v = in.SecretString
	}
	return domain.Secret{Name: in.Name, SecretString: v, SecretBinary: in.SecretBinary, VersionID: "v2"}, nil
}
func (f *fakeRepo) Delete(ctx context.Context, name string) error { return nil }
func (f *fakeRepo) SoftDelete(ctx context.Context, name string, recoveryWindowDays int, force bool) (time.Time, error) {
	return time.Now().UTC(), nil
}
func (f *fakeRepo) Restore(ctx context.Context, name string) error { return nil }
func (f *fakeRepo) ListVersions(ctx context.Context, name string) ([]domain.SecretVersion, error) {
	return []domain.SecretVersion{}, nil
}
func (f *fakeRepo) UpsertTags(ctx context.Context, name string, tags []domain.SecretTag) error {
	return nil
}
func (f *fakeRepo) DeleteTags(ctx context.Context, name string, keys []string) error {
	return nil
}
func (f *fakeRepo) ListTags(ctx context.Context, name string) ([]domain.SecretTag, error) {
	return []domain.SecretTag{}, nil
}

func TestCreateSecretTooLarge(t *testing.T) {
	svc := service.New(&fakeRepo{}, 1)
	_, err := svc.Create(context.Background(), "a", string(make([]byte, 1025)))
	if err == nil {
		t.Fatalf("expected size limit error")
	}
}
