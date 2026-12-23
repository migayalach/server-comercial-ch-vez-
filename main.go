package main

import (
	"log"
	"net/http"

	"server-comercial-ch-vez/config"
	"server-comercial-ch-vez/database"
	"server-comercial-ch-vez/middlewares"
	"server-comercial-ch-vez/routes"
)

func main() {
	config.LoadEnv()

	database.Connect()
	database.ConnectRedis()

	router := routes.SetupRoutes()

	handler := middlewares.CORSMiddleware(router)

	log.Println("Server running on http://localhost" + config.PORT)

	err := http.ListenAndServe(config.PORT, handler)

	if err != nil {
		log.Fatal(err)
	}
}
