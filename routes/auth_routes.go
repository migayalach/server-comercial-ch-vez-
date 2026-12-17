package routes

import (
	"net/http"

	"server-comercial-ch-vez/controllers"
	"server-comercial-ch-vez/middlewares"
)

func SetupAuthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", controllers.LoginAuth)
	mux.Handle("POST /api/auth/register", middlewares.AuthMiddleware(http.HandlerFunc(controllers.RegisterAuth)))
	mux.Handle("POST /api/auth/refresh", middlewares.AuthMiddleware(http.HandlerFunc(controllers.RefreshAuth)))
	mux.Handle("POST /api/auth/logout", middlewares.AuthMiddleware(http.HandlerFunc(controllers.LogoutAuth)))
}
