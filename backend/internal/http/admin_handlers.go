package httpx

import (
	"encoding/json"
	"net/http"
	"strings"

	"emule-aws/backend/internal/secretsmanager/domain"
	"emule-aws/backend/internal/secretsmanager/service"
)

type AdminHandler struct {
	svc *service.Service
}

func NewAdminHandler(svc *service.Service) *AdminHandler {
	return &AdminHandler{svc: svc}
}

func (h *AdminHandler) RegisterService(mux *http.ServeMux) {
	mux.HandleFunc("/admin/api/secrets", h.handleSecrets)
	mux.HandleFunc("/admin/api/secrets/", h.handleSecretByName)
}

func (h *AdminHandler) handleSecrets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		out, err := h.svc.List(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, out)
	case http.MethodPost:
		var req struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_payload", "invalid payload")
			return
		}
		sec, err := h.svc.Create(r.Context(), req.Name, req.Value)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, sec)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}

type putReq struct {
	Value             string `json:"value"`
	ExpectedVersionID string `json:"expected_version_id"`
}

func (h *AdminHandler) handleSecretByName(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/admin/api/secrets/")
	if name == "" {
		writeError(w, http.StatusBadRequest, "invalid_name", "missing secret name")
		return
	}

	switch r.Method {
	case http.MethodGet:
		sec, err := h.svc.Get(r.Context(), name)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, sec)
	case http.MethodPut:
		var req putReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_payload", "invalid payload")
			return
		}
		if req.ExpectedVersionID == "" {
			cur, err := h.svc.Get(r.Context(), name)
			if err == nil {
				req.ExpectedVersionID = cur.VersionID
			}
		}
		sec, err := h.svc.Update(r.Context(), domain.PutSecretInput{
			Name:              name,
			Value:             req.Value,
			ExpectedVersionID: req.ExpectedVersionID,
		})
		if err != nil {
			mapServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, sec)
	case http.MethodDelete:
		err := h.svc.Delete(r.Context(), name)
		if err != nil {
			mapServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	}
}
