package httpx

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"time"

	"emule-aws/backend/internal/secretsmanager/domain"
)

func secretARN(region, accountID, name string) string {
	sum := sha1.Sum([]byte(name))
	suffix := hex.EncodeToString(sum[:])[:6]
	return fmt.Sprintf("arn:aws:secretsmanager:%s:%s:secret:%s-%s", region, accountID, name, suffix)
}

func awsDate(t time.Time) float64 {
	return float64(t.Unix())
}

func toListEntry(region, accountID string, s domain.SecretSummary) map[string]any {
	out := map[string]any{
		"ARN":             secretARN(region, accountID, s.Name),
		"Name":            s.Name,
		"Description":     s.Description,
		"KmsKeyId":        s.KmsKeyID,
		"LastChangedDate": awsDate(s.UpdatedAt),
	}
	if s.DeletedAt != nil {
		out["DeletedDate"] = awsDate(*s.DeletedAt)
	}
	return out
}
