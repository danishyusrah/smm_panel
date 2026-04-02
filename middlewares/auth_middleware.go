package middlewares

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// RequireAuth adalah middleware untuk memastikan request memiliki JWT Token yang valid
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Akses ditolak. Token tidak ditemukan."})
			return
		}

		// Format token yang valid: "Bearer <token_anda_disini>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Format token tidak valid. Gunakan format: Bearer <token>"})
			return
		}
		tokenString := parts[1]

		// Parsing dan validasi token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Pastikan metode penandatanganan (signing method) sesuai dengan yang kita buat di utils/jwt.go
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("metode signing tidak valid: %v", token.Header["alg"])
			}
			// Gunakan secret key dari .env
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		// Jika error atau token tidak valid (termasuk kedaluwarsa)
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau sudah kedaluwarsa."})
			return
		}

		// Ekstrak data (claims) dari token
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// Simpan user_id dan role ke context Gin
			// Ini berguna agar Controller nanti tahu siapa user yang sedang mengakses API
			// Note: jwt.MapClaims menyimpan angka sebagai float64, jadi kita konversi ke uint
			c.Set("user_id", uint(claims["user_id"].(float64)))
			c.Set("role", claims["role"].(string))
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Gagal membaca data token."})
			return
		}

		// Jika semua aman, teruskan ke proses/controller selanjutnya
		c.Next()
	}
}

// RequireAdmin adalah middleware opsional yang dijalankan setelah RequireAuth
// untuk memastikan hanya role "admin" yang bisa mengakses
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Akses ditolak. Hanya admin yang diizinkan."})
			return
		}
		c.Next()
	}
}
