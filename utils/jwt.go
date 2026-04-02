package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken membuat JWT token baru untuk user yang login
func GenerateToken(userID uint, role string) (string, error) {
	// Mengambil secret key dari file .env
	secretKey := []byte(os.Getenv("JWT_SECRET"))

	// Membuat payload token (claims)
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // Token berlaku selama 24 jam
	}

	// Membuat token dengan algoritma HS256 dan claims di atas
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Menandatangani token menggunakan secret key
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
