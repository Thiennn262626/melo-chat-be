package main

import (
	"melo-chat-be/internal/apis"
	"melo-chat-be/internal/apis/routes"
	"melo-chat-be/internal/configs"
	"melo-chat-be/internal/dependencies"
)

func main() {
	err := configs.LoadEnv()
	if err != nil {
		panic(err)
	}
	configs.ConnectDB()
	configs.InitRedis()

	container := dependencies.InitContainer()
	engine := apis.Setup()
	routes.SetupRoutes(engine, container)

	// ws.WsManager.StartTokenMonitor()

	port := configs.GetPort()
	engine.Run(":" + port)

}
