package routes

import (
	"net/http"

	"server-comercial-ch-vez/controllers"
	"server-comercial-ch-vez/middlewares"
)

func ProductRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/product", controllers.GetProducts)
	mux.HandleFunc("GET /api/product/{id}", controllers.GetProductByID)

	mux.Handle("GET /api/product/magazine", middlewares.AuthMiddleware(http.HandlerFunc(controllers.GetActiveProducts)))
	mux.Handle("POST /api/product", middlewares.AuthMiddleware(http.HandlerFunc(controllers.CreateProduct)))
	mux.Handle("PUT /api/product/{id}", middlewares.AuthMiddleware(http.HandlerFunc(controllers.UpdateProduct)))
	mux.Handle("DELETE /api/product/{id}", middlewares.AuthMiddleware(http.HandlerFunc(controllers.DeleteProduct)))
}
