package utils

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func GetClaims(ctx *gin.Context) (*jwt.RegisteredClaims, error) {
	userInfo, exists := ctx.Get("claims")
	if !exists {
		return nil, errors.New("missing user info")
	}

	claims, ok := userInfo.(*jwt.RegisteredClaims)
	if !ok {
		return nil, errors.New("invalid user info")
	}
	return claims, nil
}
