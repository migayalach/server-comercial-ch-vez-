package routes

import (
	"net/http"

	"server-comercial-ch-vez/controllers"
)

func SetupAuthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/register", controllers.RegisterAuth)
	mux.HandleFunc("POST /api/auth/login", controllers.LoginAuth)
	mux.HandleFunc("POST /api/auth/refresh", controllers.RefreshAuth)
	mux.HandleFunc("POST /api/auth/logout", controllers.LogoutAuth)
}
