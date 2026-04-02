package controllers

import (
	"net/http"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
)

// GetAllDeposits mengambil semua riwayat deposit untuk Admin
func GetAllDeposits(c *gin.Context) {
	var deposits []models.Deposit

	// Ambil semua deposit, urutkan dari yang terbaru, sertakan data User
	if err := config.DB.Preload("User").Order("id desc").Find(&deposits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data deposit"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data deposit",
		"data":    deposits,
	})
}

// UpdateDepositStatus memungkinkan admin mengubah status deposit secara manual
// (Misalnya membatalkan deposit yang sudah lama pending)
func UpdateDepositStatus(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Status string `json:"status" binding:"required"` // 'success' atau 'canceled'
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status tidak valid"})
		return
	}

	var deposit models.Deposit
	if err := config.DB.First(&deposit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data deposit tidak ditemukan"})
		return
	}

	// Jika status sudah success, tidak boleh diubah lagi untuk keamanan saldo
	if deposit.Status == "success" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Deposit yang sudah sukses tidak dapat diubah statusnya"})
		return
	}

	deposit.Status = input.Status
	config.DB.Save(&deposit)

	c.JSON(http.StatusOK, gin.H{
		"message": "Status deposit berhasil diperbarui ke " + input.Status,
	})
}
