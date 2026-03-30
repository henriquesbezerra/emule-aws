package domain

import "time"

type Secret struct {
	Name           string
	Description    string
	KmsKeyID       string
	SecretString   string
	SecretBinary   string
	VersionID      string
	VersionStages  []string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
	RecoveryEndsAt *time.Time
}

type SecretSummary struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	KmsKeyID    string     `json:"kms_key_id"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

type SecretVersion struct {
	VersionID     string
	VersionStages []string
	CreatedAt     time.Time
}

type SecretTag struct {
	Key   string
	Value string
}

type CreateSecretInput struct {
	Name          string
	Description   string
	KmsKeyID      string
	SecretString  string
	SecretBinary  string
	ClientTokenID string
}

type PutSecretInput struct {
	Name              string
	Value             string
	Description       string
	KmsKeyID          string
	SecretString      string
	SecretBinary      string
	VersionStages     []string
	ExpectedVersionID string
	NewVersionID      string
}
