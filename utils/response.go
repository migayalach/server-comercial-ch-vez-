package utils

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Type    string      `json:"type"`
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Info    interface{} `json:"info,omitempty"`
}

func JSONResponse(w http.ResponseWriter, statusCode int, responseType string, success bool, message string, info interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := APIResponse{
		Type:    responseType,
		Success: success,
		Message: message,
		Info:    info,
	}

	json.NewEncoder(w).Encode(response)
}

func SuccessResponse(w http.ResponseWriter, statusCode int, message string, info interface{}) {
	JSONResponse(w, statusCode, "success", true, message, info)
}

func ErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	JSONResponse(w, statusCode, "error", false, message, nil)
}

func WarningResponse(w http.ResponseWriter, statusCode int, message string, info interface{}) {
	JSONResponse(w, statusCode, "warning", true, message, info)
}
