package routes

import (
	"net/http"
	"server-comercial-ch-vez/controllers"
	"server-comercial-ch-vez/middlewares"
)

func MagazineRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/magazine", middlewares.AuthMiddleware(http.HandlerFunc(controllers.GetListMagazines)))
}
