package dependencies

import (
	"melo-chat-be/internal/apis/controllers"
	"melo-chat-be/internal/apis/repositories"
	"melo-chat-be/internal/apis/services"
	"melo-chat-be/internal/configs"
	"melo-chat-be/internal/utils"
	"melo-chat-be/internal/ws"
	"melo-chat-be/internal/ws/ws_handlers"
)

type Container struct {
	AuthController    *controllers.AuthController
	UserController    *controllers.UserController
	RoomController    *controllers.RoomController
	MessageController *controllers.MessageController
	WSController      *ws.WSController
}

// db *mongo.Database, rdb *redis.Client
func InitContainer() *Container {
	db := configs.MongoDatabase
	rdb := utils.RedisService
	// userCtrl
	userRepo := repositories.NewUserRepository(db)
	roomRepo := repositories.NewRoomRepository(db)

	userSvc := services.NewUserService(roomRepo, userRepo, rdb)
	userCtrl := controllers.NewUserController(userSvc)

	// authCtrl
	authRepo := repositories.NewAuthRepository(db)
	authSvc := services.NewAuthService(authRepo, rdb)
	authCtrl := controllers.NewAuthController(authSvc)

	messRepo := repositories.NewMessageRepository(db)
	wsSvc := services.NewWSService(roomRepo, messRepo, userRepo, rdb)
	ws_handlers.RegisterAll()
	wsHub := ws.NewHub(wsSvc)
	wsCtrl := ws.NewWSController(wsHub)

	// userCtrl
	roomSvc := services.NewRoomService(roomRepo, userRepo, rdb)
	roomCtrl := controllers.NewRoomController(roomSvc)

	messCtrl := controllers.NewMessageController(wsSvc)

	return &Container{
		AuthController:    authCtrl,
		UserController:    userCtrl,
		WSController:      wsCtrl,
		RoomController:    roomCtrl,
		MessageController: messCtrl,
	}
}
