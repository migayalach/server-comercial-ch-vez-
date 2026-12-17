package routes

import (
	"net/http"

	"server-comercial-ch-vez/middlewares"
)

func SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	CategoryRoutes(mux)
	ProductRoutes(mux)
	SetupAuthRoutes(mux)

	return middlewares.LoggerMiddleware(mux)
}
