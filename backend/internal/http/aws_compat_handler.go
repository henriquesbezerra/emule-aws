package httpx

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"emule-aws/backend/internal/secretsmanager/domain"
	"emule-aws/backend/internal/secretsmanager/service"
	"github.com/google/uuid"
)

type AWSCompatHandler struct {
	svc       *service.Service
	region    string
	accountID string
}

func NewAWSCompatHandler(svc *service.Service, region, accountID string) *AWSCompatHandler {
	return &AWSCompatHandler{svc: svc, region: region, accountID: accountID}
}

func (h *AWSCompatHandler) RegisterService(mux *http.ServeMux) {
	mux.HandleFunc("/", h.handle)
}

func (h *AWSCompatHandler) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("x-amzn-RequestId", uuid.NewString())
	if r.Method != http.MethodPost {
		writeAWSError(w, http.StatusMethodNotAllowed, "MethodNotAllowedException", "method not allowed")
		return
	}

	target := r.Header.Get("X-Amz-Target")
	if target == "" {
		writeAWSError(w, http.StatusBadRequest, "UnknownOperationException", "missing X-Amz-Target")
		return
	}
	switch target {
	case "secretsmanager.CreateSecret":
		var req struct {
			Name               string `json:"Name"`
			Description        string `json:"Description"`
			KmsKeyID           string `json:"KmsKeyId"`
			SecretString       string `json:"SecretString"`
			SecretBinary       string `json:"SecretBinary"`
			ClientRequestToken string `json:"ClientRequestToken"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAWSError(w, http.StatusBadRequest, "InvalidRequestException", "invalid payload")
			return
		}
		if strings.TrimSpace(req.Name) == "" {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "Secret name must not be empty")
			return
		}
		out, err := h.svc.CreateWithInput(r.Context(), domain.CreateSecretInput{
			Name:          req.Name,
			Description:   req.Description,
			KmsKeyID:      req.KmsKeyID,
			SecretString:  req.SecretString,
			SecretBinary:  req.SecretBinary,
			ClientTokenID: req.ClientRequestToken,
		})
		if err != nil {
			mapAWSError(w, err)
			return
		}
		writeAWSJSON(w, http.StatusOK, map[string]any{
			"ARN":         secretARN(h.region, h.accountID, out.Name),
			"Name":        out.Name,
			"VersionId":   out.VersionID,
			"CreatedDate": awsDate(out.CreatedAt),
		})
	case "secretsmanager.GetSecretValue":
		var req struct {
			SecretId     string `json:"SecretId"`
			VersionId    string `json:"VersionId"`
			VersionStage string `json:"VersionStage"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.SecretId) == "" {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "SecretId is required")
			return
		}
		out, err := h.svc.GetVersion(r.Context(), req.SecretId, req.VersionId, req.VersionStage)
		if err != nil {
			mapAWSError(w, err)
			return
		}
		if req.VersionId != "" && req.VersionStage != "" && !containsStage(out.VersionStages, req.VersionStage) {
			writeAWSError(w, http.StatusBadRequest, "InvalidRequestException", "VersionStage does not match VersionId")
			return
		}
		writeAWSJSON(w, http.StatusOK, map[string]any{
			"ARN":           secretARN(h.region, h.accountID, out.Name),
			"Name":          out.Name,
			"SecretString":  out.SecretString,
			"SecretBinary":  out.SecretBinary,
			"VersionId":     out.VersionID,
			"VersionStages": out.VersionStages,
			"CreatedDate":   awsDate(out.UpdatedAt),
		})
	case "secretsmanager.PutSecretValue", "secretsmanager.UpdateSecret":
		var req struct {
			SecretId         string   `json:"SecretId"`
			Description      string   `json:"Description"`
			KmsKeyID         string   `json:"KmsKeyId"`
			SecretString     string   `json:"SecretString"`
			SecretBinary     string   `json:"SecretBinary"`
			VersionStages    []string `json:"VersionStages"`
			ClientRequestTok string   `json:"ClientRequestToken"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.SecretId) == "" {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "SecretId is required")
			return
		}
		out, err := h.svc.Update(r.Context(), domain.PutSecretInput{
			Name:              req.SecretId,
			Description:       req.Description,
			KmsKeyID:          req.KmsKeyID,
			SecretString:      req.SecretString,
			SecretBinary:      req.SecretBinary,
			VersionStages:     req.VersionStages,
			Value:             req.SecretString,
			ExpectedVersionID: "",
			NewVersionID:      req.ClientRequestTok,
		})
		if err != nil {
			mapAWSError(w, err)
			return
		}
		writeAWSJSON(w, http.StatusOK, map[string]any{
			"ARN":           secretARN(h.region, h.accountID, out.Name),
			"Name":          out.Name,
			"VersionId":     out.VersionID,
			"VersionStages": out.VersionStages,
		})
	case "secretsmanager.DeleteSecret":
		var req struct {
			SecretId                   string `json:"SecretId"`
			RecoveryWindowInDays       int    `json:"RecoveryWindowInDays"`
			ForceDeleteWithoutRecovery bool   `json:"ForceDeleteWithoutRecovery"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.SecretId) == "" {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "SecretId is required")
			return
		}
		if req.ForceDeleteWithoutRecovery && req.RecoveryWindowInDays != 0 {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "Cannot set RecoveryWindowInDays with ForceDeleteWithoutRecovery")
			return
		}
		window := req.RecoveryWindowInDays
		if window == 0 {
			window = 30
		}
		if !req.ForceDeleteWithoutRecovery && (window < 7 || window > 30) {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "RecoveryWindowInDays must be between 7 and 30")
			return
		}
		deletionDate, err := h.svc.SoftDelete(r.Context(), req.SecretId, window, req.ForceDeleteWithoutRecovery)
		if err != nil {
			mapAWSError(w, err)
			return
		}
		writeAWSJSON(w, http.StatusOK, map[string]any{
			"ARN":          secretARN(h.region, h.accountID, req.SecretId),
			"Name":         req.SecretId,
			"DeletionDate": awsDate(deletionDate),
		})
	case "secretsmanager.ListSecrets":
		list, err := h.svc.List(r.Context())
		if err != nil {
			mapAWSError(w, err)
			return
		}
		var req struct {
			MaxResults             int    `json:"MaxResults"`
			NextToken              string `json:"NextToken"`
			IncludePlannedDeletion bool   `json:"IncludePlannedDeletion"`
			Filters                []struct {
				Key    string   `json:"Key"`
				Values []string `json:"Values"`
			} `json:"Filters"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.MaxResults < 0 {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "MaxResults must be positive")
			return
		}
		if req.IncludePlannedDeletion {
			list, err = h.svc.ListAll(r.Context())
			if err != nil {
				mapAWSError(w, err)
				return
			}
		}
		filtered := make([]domain.SecretSummary, 0, len(list))
		for _, s := range list {
			tags, _ := h.svc.ListTags(r.Context(), s.Name)
			if matchesFilters(s, tags, req.Filters) {
				filtered = append(filtered, s)
			}
		}
		start := 0
		if req.NextToken != "" {
			off, err := strconv.Atoi(req.NextToken)
			if err != nil || off < 0 || off > len(filtered) {
				writeAWSError(w, http.StatusBadRequest, "InvalidNextTokenException", "Invalid NextToken")
				return
			}
			start = off
		}
		max := req.MaxResults
		if max <= 0 || max > 100 {
			max = 100
		}
		end := start + max
		if end > len(filtered) {
			end = len(filtered)
		}
		page := filtered[start:end]

		out := make([]map[string]any, 0, len(page))
		for _, item := range page {
			out = append(out, toListEntry(h.region, h.accountID, item))
		}
		resp := map[string]any{"SecretList": out}
		if end < len(filtered) {
			resp["NextToken"] = strconv.Itoa(end)
		}
		writeAWSJSON(w, http.StatusOK, resp)
	case "secretsmanager.DescribeSecret":
		var req struct {
			SecretId string `json:"SecretId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.SecretId) == "" {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "SecretId is required")
			return
		}
		out, err := h.svc.Get(r.Context(), req.SecretId)
		if err != nil {
			mapAWSError(w, err)
			return
		}
		versions, _ := h.svc.ListVersions(r.Context(), req.SecretId)
		versionMap := map[string][]string{}
		for _, v := range versions {
			versionMap[v.VersionID] = v.VersionStages
		}
		tags, _ := h.svc.ListTags(r.Context(), req.SecretId)
		tagPayload := make([]map[string]string, 0, len(tags))
		for _, t := range tags {
			tagPayload = append(tagPayload, map[string]string{"Key": t.Key, "Value": t.Value})
		}
		resp := map[string]any{
			"ARN":                secretARN(h.region, h.accountID, out.Name),
			"Name":               out.Name,
			"Description":        out.Description,
			"KmsKeyId":           out.KmsKeyID,
			"VersionIdsToStages": versionMap,
			"Tags":               tagPayload,
			"LastChangedDate":    awsDate(out.UpdatedAt),
			"CreatedDate":        awsDate(out.CreatedAt),
		}
		if out.DeletedAt != nil {
			resp["DeletedDate"] = awsDate(*out.DeletedAt)
		}
		writeAWSJSON(w, http.StatusOK, resp)
	case "secretsmanager.RestoreSecret":
		var req struct {
			SecretId string `json:"SecretId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.SecretId) == "" {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "SecretId is required")
			return
		}
		if err := h.svc.Restore(r.Context(), req.SecretId); err != nil {
			mapAWSError(w, err)
			return
		}
		writeAWSJSON(w, http.StatusOK, map[string]any{
			"ARN":  secretARN(h.region, h.accountID, req.SecretId),
			"Name": req.SecretId,
		})
	case "secretsmanager.TagResource":
		var req struct {
			SecretId string `json:"SecretId"`
			Tags     []struct {
				Key   string `json:"Key"`
				Value string `json:"Value"`
			} `json:"Tags"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.SecretId) == "" {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "SecretId is required")
			return
		}
		tags := make([]domain.SecretTag, 0, len(req.Tags))
		for _, t := range req.Tags {
			tags = append(tags, domain.SecretTag{Key: t.Key, Value: t.Value})
		}
		if err := h.svc.UpsertTags(r.Context(), req.SecretId, tags); err != nil {
			mapAWSError(w, err)
			return
		}
		writeAWSJSON(w, http.StatusOK, map[string]any{})
	case "secretsmanager.UntagResource":
		var req struct {
			SecretId string   `json:"SecretId"`
			TagKeys  []string `json:"TagKeys"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.SecretId) == "" {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "SecretId is required")
			return
		}
		if err := h.svc.DeleteTags(r.Context(), req.SecretId, req.TagKeys); err != nil {
			mapAWSError(w, err)
			return
		}
		writeAWSJSON(w, http.StatusOK, map[string]any{})
	case "secretsmanager.ListSecretVersionIds":
		var req struct {
			SecretId string `json:"SecretId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.SecretId) == "" {
			writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", "SecretId is required")
			return
		}
		versions, err := h.svc.ListVersions(r.Context(), req.SecretId)
		if err != nil {
			mapAWSError(w, err)
			return
		}
		outVersions := make([]map[string]any, 0, len(versions))
		for _, v := range versions {
			outVersions = append(outVersions, map[string]any{
				"VersionId":     v.VersionID,
				"VersionStages": v.VersionStages,
				"CreatedDate":   awsDate(v.CreatedAt),
			})
		}
		writeAWSJSON(w, http.StatusOK, map[string]any{"Versions": outVersions, "ARN": secretARN(h.region, h.accountID, req.SecretId), "Name": req.SecretId})
	default:
		writeAWSError(w, http.StatusBadRequest, "UnknownOperationException", "operation not supported")
	}
}

func matchesFilters(s domain.SecretSummary, tags []domain.SecretTag, filters []struct {
	Key    string   `json:"Key"`
	Values []string `json:"Values"`
}) bool {
	for _, f := range filters {
		k := strings.ToLower(strings.TrimSpace(f.Key))
		if len(f.Values) == 0 {
			continue
		}
		ok := false
		for _, v := range f.Values {
			switch k {
			case "name":
				if strings.Contains(strings.ToLower(s.Name), strings.ToLower(v)) {
					ok = true
				}
			case "description":
				if strings.Contains(strings.ToLower(s.Description), strings.ToLower(v)) {
					ok = true
				}
			case "tag-key":
				if hasTagKey(tags, v) {
					ok = true
				}
			case "tag-value":
				if hasTagValue(tags, v) {
					ok = true
				}
			case "all":
				if strings.Contains(strings.ToLower(s.Name), strings.ToLower(v)) || strings.Contains(strings.ToLower(s.Description), strings.ToLower(v)) || hasTagKey(tags, v) || hasTagValue(tags, v) {
					ok = true
				}
			}
			if ok {
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func hasTagKey(tags []domain.SecretTag, key string) bool {
	for _, t := range tags {
		if strings.EqualFold(t.Key, key) {
			return true
		}
	}
	return false
}

func hasTagValue(tags []domain.SecretTag, value string) bool {
	for _, t := range tags {
		if strings.EqualFold(t.Value, value) {
			return true
		}
	}
	return false
}

func containsStage(stages []string, stage string) bool {
	for _, s := range stages {
		if strings.EqualFold(s, stage) {
			return true
		}
	}
	return false
}
