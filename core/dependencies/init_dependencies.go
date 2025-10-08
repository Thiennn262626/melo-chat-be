package dependencies

import (
	"melo-chat-be/config"
	"melo-chat-be/core/apis/controllers"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/apis/services"
	"melo-chat-be/core/utils"
	"melo-chat-be/core/ws"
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
	db := config.MongoDatabase
	rdb := utils.RedisService
	// userCtrl
	userRepo := repositories.NewUserRepository(db)
	userSvc := services.NewUserService(userRepo, rdb)
	userCtrl := controllers.NewUserController(userSvc)

	// authCtrl
	authRepo := repositories.NewAuthRepository(db)
	authSvc := services.NewAuthService(authRepo, rdb)
	authCtrl := controllers.NewAuthController(authSvc)

	roomRepo := repositories.NewRoomRepository(db)
	messRepo := repositories.NewMessageRepository(db)
	wsSvc := services.NewWSService(roomRepo, messRepo, userRepo, rdb)
	wsCtrl := ws.NewWSController(wsSvc)

	// userCtrl
	// roomRepo := repositories.NewRoomRepository(db)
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
