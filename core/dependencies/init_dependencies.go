package dependencies

import (
	"melo-chat-be/config"
	"melo-chat-be/core/apis/controllers"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/apis/services"
	"melo-chat-be/core/utils"
)

type Container struct {
	AuthController *controllers.AuthController
	UserController *controllers.UserController
}

func InitContainer() *Container {
	mongo := config.MongoDatabase
	redis := utils.RedisService

	authRepo := repositories.NewAuthRepository(mongo, redis)
	authService := &services.AuthService{Repo: authRepo}
	authController := &controllers.AuthController{Service: authService}

	userRepo := repositories.NewUserRepository(mongo, redis)
	userService := &services.UserService{Repo: userRepo}
	userController := &controllers.UserController{Service: userService}

	return &Container{
		AuthController: authController,
		UserController: userController,
	}
}
