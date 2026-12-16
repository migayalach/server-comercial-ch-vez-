package routes

import "net/http"

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	CategoryRoutes(mux)
	ProductRoutes(mux)
	SetupAuthRoutes(mux)

	return mux
}
