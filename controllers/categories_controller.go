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

	if len(categories) == 0 {
		utils.WarningResponse(
			w,
			http.StatusOK,
			"No categories found",
			[]models.Category{},
		)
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
		utils.ErrorResponse(w, http.StatusNotFound, "Category not found")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Category retrieved successfully",
		category,
	)
}

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category

	err := json.NewDecoder(r.Body).Decode(&category)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	createdCategory, err := services.CreateCategory(category)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error creating category")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusCreated,
		"Category created successfully",
		createdCategory,
	)
}

func UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var category models.Category

	err = json.NewDecoder(r.Body).Decode(&category)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	updatedCategory, err := services.UpdateCategory(id, category)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "Category not found")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Category updated successfully",
		updatedCategory,
	)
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
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error deleting category")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Category deleted successfully",
		category,
	)
}
