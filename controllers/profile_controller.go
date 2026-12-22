package controllers

import (
	"encoding/json"
	"net/http"
	"server-comercial-ch-vez/middlewares"
	"server-comercial-ch-vez/models"
	"server-comercial-ch-vez/services"
	"server-comercial-ch-vez/utils"
)

func UpdatePassword(w http.ResponseWriter, r *http.Request) {

	id, ok := r.Context().Value(middlewares.UserIDKey).(int)

	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid user ID")
		return
	}

	var password models.UserPassword

	err := json.NewDecoder(r.Body).Decode(&password)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if password.NewPassword == "" {
		utils.ErrorResponse(w, http.StatusBadRequest, "New password is required")
		return
	}

	err = services.ChangePassword(id, password.NewPassword)

	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "User not found or inactive")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Password updated successfully",
		nil,
	)
}
