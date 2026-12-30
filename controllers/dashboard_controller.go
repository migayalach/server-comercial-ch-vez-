package controllers

import (
	"net/http"
	"server-comercial-ch-vez/services"
	"server-comercial-ch-vez/utils"
)

func GetDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := services.GetDashboardStats()
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error getting dashboard statistics")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Dashboard statistics retrieved successfully",
		stats,
	)
}
