package controllers

import (
	"encoding/json"
	"melo-chat-be/core/apis/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	Service *services.AuthService
}

var InstanceAuthController = &AuthController{}

func (uc *AuthController) RegisterHandler(ctx *gin.Context) {
	var req services.RegisterRequest
	err := json.NewDecoder(ctx.Request.Body).Decode(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := uc.Service.Register(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.Header("Content-Type", "application/json")

	ctx.JSON(http.StatusOK, user)
}

// func Login(c *gin.Context) {
// 	userCollection := config.GetCollection("users")
// 	var input models.User
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	var user models.User
// 	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 	defer cancel()

// 	err := userCollection.FindOne(ctx, bson.M{"username": input.Username}).Decode(&user)
// 	if err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sai tài khoản hoặc mật khẩu"})
// 		return
// 	}

// 	if !utils.CheckPasswordHash(input.Password, user.Password) {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sai tài khoản hoặc mật khẩu"})
// 		return
// 	}

// 	token, err := utils.JWT.GenerateAccessToken(user.ID.String())
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không tạo được token"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"token": token})
// }
