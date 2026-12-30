package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"server-comercial-ch-vez/models"
	"server-comercial-ch-vez/services"
	"server-comercial-ch-vez/utils"
)

func GetActiveProducts(w http.ResponseWriter, r *http.Request) {
	products, err := services.GetActiveProducts()

	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error retrieving active products")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Active products retrieved successfully",
		products,
	)
}

func GetProducts(w http.ResponseWriter, r *http.Request) {
	page, limit := utils.GetPagination(r)

	products, err := services.GetProducts()
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error retrieving products")
		return
	}

	if len(products) == 0 {
		utils.WarningResponse(
			w,
			http.StatusOK,
			"No products found",
			[]models.Products{},
		)
		return
	}

	utils.PaginatedJSONResponse(
		w,
		r,
		"Products retrieved successfully",
		products,
		len(products),
		page,
		limit,
	)
}

func GetProductByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	product, err := services.GetProductByID(id)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "Product not found")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Product retrieved successfully",
		product,
	)
}

func CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product models.Products

	err := json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	createdProduct, err := services.CreateProduct(product)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error creating product")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusCreated,
		"Product created successfully",
		createdProduct,
	)
}

func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var product models.Products

	err = json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	updatedProduct, err := services.UpdateProduct(id, product)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "Product not found")
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Product updated successfully",
		updatedProduct,
	)
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	product, err := services.GetProductByID(id)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "Product not found")
		return
	}

	if product.Image != nil && *product.Image != "" {
		err = services.DeleteCloudinaryImage(*product.Image)
		if err != nil {
			utils.ErrorResponse(
				w,
				http.StatusInternalServerError,
				"Error deleting product image",
			)
			return
		}
	}

	err = services.DeleteProduct(id)
	if err != nil {
		utils.ErrorResponse(
			w,
			http.StatusInternalServerError,
			"Error deleting product",
		)
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Product deleted successfully",
		product,
	)
}
