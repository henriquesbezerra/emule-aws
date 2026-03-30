package httpx

import (
	"encoding/json"
	"errors"
	"hash/crc32"
	"net/http"
	"strconv"

	"emule-aws/backend/internal/secretsmanager/service"
)

func writeAWSJSON(w http.ResponseWriter, status int, v any) {
	payload, _ := json.Marshal(v)
	w.Header().Set("Content-Type", "application/x-amz-json-1.1")
	w.Header().Set("x-amz-crc32", strconv.FormatUint(uint64(crc32.ChecksumIEEE(payload)), 10))
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}

func writeAWSError(w http.ResponseWriter, status int, errType, message string) {
	payload := []byte(`{"__type":"` + errType + `","message":"` + message + `"}`)
	w.Header().Set("Content-Type", "application/x-amz-json-1.1")
	w.Header().Set("x-amz-crc32", strconv.FormatUint(uint64(crc32.ChecksumIEEE(payload)), 10))
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}

func mapAWSError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		writeAWSError(w, http.StatusBadRequest, "ResourceNotFoundException", err.Error())
	case errors.Is(err, service.ErrAlreadyExists):
		writeAWSError(w, http.StatusBadRequest, "ResourceExistsException", err.Error())
	case errors.Is(err, service.ErrConflict):
		writeAWSError(w, http.StatusBadRequest, "InvalidRequestException", err.Error())
	case errors.Is(err, service.ErrSecretTooLarge):
		writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", err.Error())
	case errors.Is(err, service.ErrInvalidArgument):
		writeAWSError(w, http.StatusBadRequest, "InvalidParameterException", err.Error())
	case errors.Is(err, service.ErrMarkedForDeletion):
		writeAWSError(w, http.StatusBadRequest, "InvalidRequestException", err.Error())
	default:
		writeAWSError(w, http.StatusInternalServerError, "InternalServiceError", err.Error())
	}
}
