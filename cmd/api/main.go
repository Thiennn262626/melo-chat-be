package main

import (
	"melo-chat-be/config"
	"melo-chat-be/core/apis/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()
	config.ConnectDB()

	router := gin.Default()

	routes.SetupRoutes(router)

	port := config.GetPort()

	router.Run(":" + port)
}
