package controllers

import (
	"net/http"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
)

// GetOrderHistory mengambil riwayat pesanan khusus untuk user yang sedang login
func GetOrderHistory(c *gin.Context) {
	// Ambil user_id dari context (didapat dari JWT token via middleware)
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Tidak diotorisasi"})
		return
	}
	userID := userIDRaw.(uint)

	var orders []models.Order

	// Ambil pesanan milik user ini saja, urutkan dari yang terbaru
	// Preload("Service") digunakan untuk mengambil detail layanan (nama layanan)
	if err := config.DB.Preload("Service").
		Where("user_id = ?", userID).
		Order("created_at desc").
		Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil riwayat pesanan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil riwayat pesanan",
		"data":    orders,
	})
}
