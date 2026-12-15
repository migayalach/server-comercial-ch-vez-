package routes

import (
    "net/http"
    "server-comercial-ch-vez/controllers"
)

func SetupRoutes() *http.ServeMux {

    mux := http.NewServeMux()

    mux.HandleFunc("GET /api/categories", controllers.GetCategories)
    mux.HandleFunc("GET /api/categories/{id}", controllers.GetCategoryByID)
    mux.HandleFunc("POST /api/categories", controllers.CreateCategory)
    mux.HandleFunc("PUT /api/categories/{id}", controllers.UpdateCategory)
    mux.HandleFunc("DELETE /api/categories/{id}", controllers.DeleteCategory)

    return mux
}