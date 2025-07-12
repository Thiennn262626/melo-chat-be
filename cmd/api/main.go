package main

import (
	"melo-chat-be/config"
	"melo-chat-be/core/apis/routes"
	"melo-chat-be/core/dependencies"
	"melo-chat-be/core/ws"

	"github.com/gin-gonic/gin"
)

func main() {
	err := config.LoadEnv()
	if err != nil {
		panic(err)
	}
	config.ConnectDB()
	config.InitRedis()

	container := dependencies.InitContainer()
	router := gin.Default()
	routes.SetupRoutes(router, container)

	ws.WsManager.StartTokenMonitor()

	port := config.GetPort()
	router.Run(":" + port)

}
