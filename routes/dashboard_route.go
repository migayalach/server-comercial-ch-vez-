package routes

import (
	"net/http"
	"server-comercial-ch-vez/controllers"
	"server-comercial-ch-vez/middlewares"
)

func DashboardRoutes(mux *http.ServeMux) {
	mux.Handle(
		"GET /api/dashboard",
		middlewares.AuthMiddleware(http.HandlerFunc(controllers.GetDashboard)),
	)
}
