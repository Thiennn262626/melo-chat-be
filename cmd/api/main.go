package main

import (
	"melo-chat-be/config"
	"melo-chat-be/core/apis/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	err := config.LoadEnv()
	if err != nil {
		panic(err)
	}
	config.ConnectDB()
	config.InitRedis()

	router := gin.Default()
	routes.SetupRoutes(router)

	port := config.GetPort()
	router.Run(":" + port)
}
