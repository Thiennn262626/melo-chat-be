package configs

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type EnvConfig struct {
	Environment   string
	CookieSetting CookieSetting
	JWTKey        JWTKey
	MongoDB       MongoDB
}
type JWTKey struct {
	JwtSecretAccess     string
	JwtSecretRefresh    string
	AccessTokenExpires  int // tính theo giây
	RefreshTokenExpires int // tính theo giây
}

type MongoDB struct {
	URI  string
	NAME string
}

type CookieSetting struct {
	Domain   string
	EndPoint string
}

var ENV *EnvConfig

func LoadEnv() error {
	// Chỉ load file .env nếu APP_ENV chưa được set
	if os.Getenv("APP_ENV") == "" {
		if err := godotenv.Load(); err != nil {
			// logger.Fatalf("Error loading .env file: %v", err)
			return err
		}
		log.Println(".env loaded successfully")
	}
	accessExpires, err := strconv.Atoi(os.Getenv("ACCESS_TOKEN_EXPIRES"))
	if err != nil {
		accessExpires = 900 // mặc định 15p
	}
	refreshExpires, err := strconv.Atoi(os.Getenv("REFRESH_TOKEN_EXPIRES"))
	if err != nil {
		refreshExpires = 2592000 // mặc định 30 ngày
	}
	// Gán giá trị từ env vào struct
	ENV = &EnvConfig{
		Environment: os.Getenv("APP_ENV"),
		CookieSetting: CookieSetting{
			Domain:   os.Getenv("COOKIE_DOMAIN"),
			EndPoint: os.Getenv("COOKIE_ENDPOINT"),
		},
		JWTKey: JWTKey{
			JwtSecretAccess:     os.Getenv("JWT_SECRET_ACCESS"),
			JwtSecretRefresh:    os.Getenv("JWT_SECRET_REFRESH"),
			AccessTokenExpires:  accessExpires,
			RefreshTokenExpires: refreshExpires,
		},
		MongoDB: MongoDB{
			URI:  os.Getenv("MONGODB_URI"),
			NAME: os.Getenv("MONGODB_DATABASE"),
		},
	}

	return nil
}
