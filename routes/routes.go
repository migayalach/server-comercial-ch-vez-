package routes

import (
	"net/http"

	"server-comercial-ch-vez/middlewares"
	"server-comercial-ch-vez/utils"
)

func SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	CategoryRoutes(mux)
	ProductRoutes(mux)
	SetupAuthRoutes(mux)
	MagazineRoutes(mux)
	ProfileRoutes(mux)
	DashboardRoutes(mux)

	// 404 - Page Not Found
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		utils.ErrorResponse(w, http.StatusNotFound, "Page not found")
	})

	return middlewares.LoggerMiddleware(mux)
}
