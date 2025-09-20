package main

import (
	"melo-chat-be/config"
	"melo-chat-be/core/apis"
	"melo-chat-be/core/apis/routes"
	"melo-chat-be/core/dependencies"
)

func main() {
	err := config.LoadEnv()
	if err != nil {
		panic(err)
	}
	config.ConnectDB()
	config.InitRedis()

	container := dependencies.InitContainer()
	engine := apis.Setup()
	routes.SetupRoutes(engine, container)

	// ws.WsManager.StartTokenMonitor()

	port := config.GetPort()
	engine.Run(":" + port)

}
