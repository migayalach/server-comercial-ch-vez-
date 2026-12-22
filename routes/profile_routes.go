package routes

import (
	"net/http"
	"server-comercial-ch-vez/controllers"
	"server-comercial-ch-vez/middlewares"
)

func ProfileRoutes(mux *http.ServeMux) {
	mux.Handle("POST /api/changePassword", middlewares.AuthMiddleware(http.HandlerFunc(controllers.UpdatePassword)))
}
