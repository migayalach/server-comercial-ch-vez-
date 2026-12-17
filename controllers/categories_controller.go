package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"server-comercial-ch-vez/models"
	"server-comercial-ch-vez/services"
	"server-comercial-ch-vez/utils"
)

func GetCategories(w http.ResponseWriter, r *http.Request) {
	page, limit := utils.GetPagination(r)

	categories, err := services.GetCategories()
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error retrieving categories")
		return
	}

	utils.PaginatedJSONResponse(
		w,
		r,
		"Categories retrieved successfully",
		categories,
		len(categories),
		page,
		limit,
	)
}

func GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	category, err := services.GetCategoryByID(id)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, err.Error())
		return
	}

	utils.InfoJSONResponse(w, "Category retrieved successfully", category)
}

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var category models.Category

	err := json.NewDecoder(r.Body).Decode(&category)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdCategory, err := services.CreateCategory(category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.InfoJSONResponse(w, "Category create successfully", createdCategory)
}

func UpdateCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	var category models.Category

	err = json.NewDecoder(r.Body).Decode(&category)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	updatedCategory, err := services.UpdateCategory(id, category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	utils.InfoJSONResponse(w, "Category update successfully", updatedCategory)
}

func DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	category, err := services.GetCategoryByID(id)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "Category not found")
		return
	}

	err = services.DeleteCategory(id)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.InfoJSONResponse(
		w,
		"Category deleted successfully",
		category,
	)
}
