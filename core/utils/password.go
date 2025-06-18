package utils

import "golang.org/x/crypto/bcrypt"

// Hash mật khẩu khi đăng ký
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// So sánh mật khẩu khi đăng nhập
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
