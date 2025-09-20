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
	AuthController *controllers.AuthController
	UserController *controllers.UserController
	WSController   *ws.WSController
}

// db *mongo.Database, rdb *redis.Client
func InitContainer() *Container {
	db := config.MongoDatabase
	rdb := utils.RedisService
	// repos
	userRepo := repositories.NewUserRepository(db)
	authRepo := repositories.NewAuthRepository(db)
	chatRepo := repositories.NewChatRepository(db)
	// uow := repositories.NewUoW(db.Client())

	// services (dùng interface)
	authSvc := services.NewAuthService(authRepo, rdb) // implements domain/auth.AuthService
	userSvc := services.NewUserService(userRepo, rdb) // implements domain/user.UserService
	wsSvc := services.NewWSService(chatRepo, rdb)     // pub/sub/presence nếu cần

	// controllers
	authCtrl := controllers.NewAuthController(authSvc)
	userCtrl := controllers.NewUserController(userSvc)
	wsCtrl := ws.NewWSController(wsSvc)

	return &Container{AuthController: authCtrl, UserController: userCtrl, WSController: wsCtrl}
	// mongo := config.MongoDatabase
	// redis := utils.RedisService

	// authRepo := repositories.NewAuthRepository(mongo)
	// authService := &services.AuthService{Repo: authRepo, Redis: redis}
	// authController := &controllers.AuthController{Service: authService}

	// userRepo := repositories.NewUserRepository(mongo)
	// userService := &services.UserService{Repo: userRepo, Redis: redis}
	// userController := &controllers.UserController{Service: userService}

	// wsRepo := ws.NewWSRepository(mongo)
	// wsService := &ws.WSService{Repo: wsRepo}
	// wsController := &ws.WSController{Service: wsService}

	// return &Container{
	// 	AuthController: authController,
	// 	UserController: userController,
	// 	WSController:   wsController,
	// }
}
