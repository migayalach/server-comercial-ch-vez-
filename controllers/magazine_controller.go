package controllers

import (
	"net/http"

	"server-comercial-ch-vez/models"
	"server-comercial-ch-vez/services"
	"server-comercial-ch-vez/utils"
)

func GetListMagazines(w http.ResponseWriter, r *http.Request) {
	list, err := services.GetListMagazines()
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error retrieving magazines")
		return
	}

	if len(list) == 0 {
		utils.WarningResponse(
			w,
			http.StatusOK,
			"No magazines found",
			[]models.Magazine{},
		)
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Magazine list retrieved successfully",
		list,
	)
}
