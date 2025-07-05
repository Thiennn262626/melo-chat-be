package dependencies

import (
	"melo-chat-be/config"
	"melo-chat-be/core/apis/controllers"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/apis/services"
)

type Container struct {
	AuthController *controllers.AuthController
	UserController *controllers.UserController
}

func InitContainer() *Container {
	authRepo := repositories.NewAuthRepository(config.MongoDatabase)
	authService := &services.AuthService{Repo: authRepo}
	authController := &controllers.AuthController{Service: authService}

	userRepo := repositories.NewUserRepository(config.MongoDatabase)
	userService := &services.UserService{Repo: userRepo}
	userController := &controllers.UserController{Service: userService}
	return &Container{
		AuthController: authController,
		UserController: userController,
	}
}
