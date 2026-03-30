package service

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"emule-aws/backend/internal/secretsmanager/domain"
	"emule-aws/backend/internal/secretsmanager/repository"
)

type Repository interface {
	Create(ctx context.Context, name, value string) (domain.Secret, error)
	CreateWithVersion(ctx context.Context, name, value, versionID string) (domain.Secret, error)
	CreateWithInput(ctx context.Context, in domain.CreateSecretInput) (domain.Secret, error)
	Get(ctx context.Context, name string) (domain.Secret, error)
	GetVersion(ctx context.Context, name, versionID, versionStage string) (domain.Secret, error)
	List(ctx context.Context) ([]domain.SecretSummary, error)
	ListAll(ctx context.Context) ([]domain.SecretSummary, error)
	Update(ctx context.Context, in domain.PutSecretInput) (domain.Secret, error)
	Delete(ctx context.Context, name string) error
	SoftDelete(ctx context.Context, name string, recoveryWindowDays int, force bool) (time.Time, error)
	Restore(ctx context.Context, name string) error
	ListVersions(ctx context.Context, name string) ([]domain.SecretVersion, error)
	UpsertTags(ctx context.Context, name string, tags []domain.SecretTag) error
	DeleteTags(ctx context.Context, name string, keys []string) error
	ListTags(ctx context.Context, name string) ([]domain.SecretTag, error)
}

type Service struct {
	repo      Repository
	maxSizeKB int
}

func New(repo Repository, maxSizeKB int) *Service {
	return &Service{repo: repo, maxSizeKB: maxSizeKB}
}

func (s *Service) Create(ctx context.Context, name, value string) (domain.Secret, error) {
	return s.CreateWithInput(ctx, domain.CreateSecretInput{Name: name, SecretString: value})
}

func (s *Service) CreateWithVersion(ctx context.Context, name, value, versionID string) (domain.Secret, error) {
	return s.CreateWithInput(ctx, domain.CreateSecretInput{
		Name:          name,
		SecretString:  value,
		ClientTokenID: versionID,
	})
}

func (s *Service) CreateWithInput(ctx context.Context, in domain.CreateSecretInput) (domain.Secret, error) {
	if strings.TrimSpace(in.Name) == "" {
		return domain.Secret{}, ErrInvalidArgument
	}
	if in.SecretString == "" && in.SecretBinary == "" {
		return domain.Secret{}, ErrInvalidArgument
	}
	if len(in.SecretString) > s.maxBytes() || len(in.SecretBinary) > s.maxBytes() {
		return domain.Secret{}, ErrSecretTooLarge
	}
	out, err := s.repo.CreateWithInput(ctx, in)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.Secret{}, ErrAlreadyExists
		}
		return domain.Secret{}, err
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, name string) (domain.Secret, error) {
	return s.GetVersion(ctx, name, "", "")
}

func (s *Service) GetVersion(ctx context.Context, name, versionID, versionStage string) (domain.Secret, error) {
	out, err := s.repo.GetVersion(ctx, name, versionID, versionStage)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Secret{}, ErrNotFound
		}
		return domain.Secret{}, err
	}
	if out.DeletedAt != nil {
		return domain.Secret{}, ErrMarkedForDeletion
	}
	return out, nil
}

func (s *Service) List(ctx context.Context) ([]domain.SecretSummary, error) {
	return s.repo.List(ctx)
}

func (s *Service) ListAll(ctx context.Context) ([]domain.SecretSummary, error) {
	return s.repo.ListAll(ctx)
}

func (s *Service) Update(ctx context.Context, in domain.PutSecretInput) (domain.Secret, error) {
	if strings.TrimSpace(in.Name) == "" {
		return domain.Secret{}, ErrInvalidArgument
	}
	if in.Value == "" && in.SecretString == "" && in.SecretBinary == "" {
		return domain.Secret{}, ErrInvalidArgument
	}
	if len(in.Value) > s.maxBytes() || len(in.SecretString) > s.maxBytes() || len(in.SecretBinary) > s.maxBytes() {
		return domain.Secret{}, ErrSecretTooLarge
	}
	out, err := s.repo.Update(ctx, in)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Secret{}, ErrNotFound
		}
		if repository.IsConflictError(err) {
			return domain.Secret{}, ErrConflict
		}
		return domain.Secret{}, err
	}
	return out, nil
}

func (s *Service) Delete(ctx context.Context, name string) error {
	err := s.repo.Delete(ctx, name)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	return err
}

func (s *Service) SoftDelete(ctx context.Context, name string, recoveryWindowDays int, force bool) (time.Time, error) {
	t, err := s.repo.SoftDelete(ctx, name, recoveryWindowDays, force)
	if err == sql.ErrNoRows {
		return time.Time{}, ErrNotFound
	}
	return t, err
}

func (s *Service) Restore(ctx context.Context, name string) error {
	err := s.repo.Restore(ctx, name)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	return err
}

func (s *Service) ListVersions(ctx context.Context, name string) ([]domain.SecretVersion, error) {
	return s.repo.ListVersions(ctx, name)
}

func (s *Service) UpsertTags(ctx context.Context, name string, tags []domain.SecretTag) error {
	return s.repo.UpsertTags(ctx, name, tags)
}

func (s *Service) DeleteTags(ctx context.Context, name string, keys []string) error {
	return s.repo.DeleteTags(ctx, name, keys)
}

func (s *Service) ListTags(ctx context.Context, name string) ([]domain.SecretTag, error) {
	return s.repo.ListTags(ctx, name)
}

func (s *Service) maxBytes() int {
	return s.maxSizeKB * 1024
}
