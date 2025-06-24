package utils

import (
	"log"
	"melo-chat-be/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func GenerateJWT(username string) (string, error) {
	exp := jwt.NewNumericDate(time.Now().Add(time.Duration(config.ENV.JWTKey.RefreshTokenExpires) * time.Second))

	// Tạo UUID cho "jit" (JWT ID)
	jitUUID, err := uuid.NewUUID()
	if err != nil {
		return "", err
	}

	jwtKey := []byte(config.ENV.JWTKey.JwtSecretRefresh)
	if len(jwtKey) == 0 {
		log.Fatal("JWT_SECRET is not set in environment variables")
	}

	claims := &jwt.RegisteredClaims{
		ExpiresAt: exp,
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ID:        jitUUID.String(),
		Subject:   username,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}
