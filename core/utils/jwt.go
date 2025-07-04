package utils

import (
	"errors"
	"fmt"
	"log"
	"melo-chat-be/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type jwt_utils struct{}

var JWT = &jwt_utils{}

func (j *jwt_utils) GenerateAccessToken(userID string) (string, error) {
	jwtKey := []byte(config.ENV.JWTKey.JwtSecretAccess)
	if len(jwtKey) == 0 {
		log.Fatal("JWT_SECRET is not set in environment variables")
	}
	exp := jwt.NewNumericDate(time.Now().Add(time.Duration(config.ENV.JWTKey.AccessTokenExpires) * time.Second))
	return GenerateJWT(userID, jwtKey, exp)
}

// func (j *jwt_utils) GenerateRefreshToken(user types.User) (string, error) {
// 	jwtKey := []byte(config.ENV.JWTKey.JwtSecretRefresh)
// 	if len(jwtKey) == 0 {
// 		log.Fatal("JWT_SECRET is not set in environment variables")
// 	}
// 	exp := jwt.NewNumericDate(time.Now().Add(time.Duration(config.ENV.JWTKey.RefreshTokenExpires) * time.Second))
// 	return GenerateJWT(user, jwtKey, exp)
// }

func (j *jwt_utils) DecodeAccessToken(tokenString string) (*jwt.RegisteredClaims, error) {
	jwtKey := []byte(config.ENV.JWTKey.JwtSecretAccess)
	if len(jwtKey) == 0 {
		log.Fatal("JWT_SECRET_ACCESS is not set in environment variables")
	}
	return Decode(tokenString, jwtKey)
}

// func (j *jwt_utils) DecodeRefreshToken(tokenString string) (*jwt.RegisteredClaims, error) {
// 	jwtKey := []byte(config.ENV.JWTKey.JwtSecretRefresh)
// 	if len(jwtKey) == 0 {
// 		log.Fatal("JWT_SECRET_REFRESH is not set in environment variables")
// 	}
// 	return Decode(tokenString, jwtKey)
// }

func GenerateJWT(userID string, jwtKey []byte, exp *jwt.NumericDate) (string, error) {
	// Tạo UUID cho "jit" (JWT ID)
	jitUUID, err := uuid.NewUUID()
	if err != nil {
		return "", err
	}
	// Tạo claims cho JWT
	claims := jwt.RegisteredClaims{
		ExpiresAt: exp,
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ID:        jitUUID.String(),
		Subject:   userID,
	}

	// Tạo token với claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Ký token với khóa bí mật
	return token.SignedString(jwtKey)
}

// Decode kiểm tra và giải mã token JWT
func Decode(tokenString string, jwtKey []byte) (*jwt.RegisteredClaims, error) {
	// Phân tích token
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return jwtKey, nil
	})
	// Kiểm tra lỗi khi phân tích token
	if err != nil {
		if errors.Is(err, jwt.ErrTokenMalformed) {
			return nil, errors.New("invalid token format")
		}
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errors.New("token has expired")
		}
		if errors.Is(err, jwt.ErrTokenNotValidYet) {
			return nil, errors.New("token not valid yet")
		}
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}
	// Lấy claims nếu token hợp lệ
	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	// Validate required fields
	if claims.Subject == "" {
		return nil, errors.New("missing user id in token claims")
	}

	return claims, nil
}
