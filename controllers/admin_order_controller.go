package controllers

import (
	"net/http"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
)

// GetAllOrders mengambil semua data pesanan di sistem untuk Admin
func GetAllOrders(c *gin.Context) {
	var orders []models.Order

	// Mengambil semua pesanan, diurutkan dari yang terbaru
	// Preload User dan Service agar kita tahu siapa yang pesan dan layanan apa
	if err := config.DB.Preload("User").Preload("Service").Order("id desc").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data pesanan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil semua pesanan",
		"data":    orders,
	})
}
