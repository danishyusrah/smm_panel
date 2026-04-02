package middlewares

import (
	"github.com/gin-gonic/gin"
)

// CORSMiddleware mengatur header HTTP agar API Golang bisa diakses oleh frontend (HTML/JS)
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Mengizinkan semua domain ("*") untuk mengakses API Anda selama masa development.
		// CATATAN: Saat aplikasi live (production), sangat disarankan mengubah "*"
		// menjadi domain website Anda, misalnya "https://smm-panel-anda.com"
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

		// Mengizinkan kredensial (seperti cookies atau authorization header)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		// Mengizinkan header spesifik yang biasanya dikirim oleh frontend (fetch/axios)
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")

		// Mengizinkan metode HTTP yang dibutuhkan
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")

		// Jika request adalah preflight (OPTIONS) dari browser, langsung kembalikan status 204 No Content
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		// Teruskan ke proses selanjutnya jika bukan preflight
		c.Next()
	}
}
