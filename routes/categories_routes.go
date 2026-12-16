package routes

import (
	"net/http"

	"server-comercial-ch-vez/controllers"
	"server-comercial-ch-vez/middlewares"
)

func CategoryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/categories", controllers.GetCategories)
	mux.HandleFunc("GET /api/categories/{id}", controllers.GetCategoryByID)

	mux.Handle("POST /api/categories", middlewares.AuthMiddleware(http.HandlerFunc(controllers.CreateCategory)))
	mux.Handle("PUT /api/categories/{id}", middlewares.AuthMiddleware(http.HandlerFunc(controllers.UpdateCategory)))
	mux.Handle("DELETE /api/categories/{id}", middlewares.AuthMiddleware(http.HandlerFunc(controllers.DeleteCategory)))
}
