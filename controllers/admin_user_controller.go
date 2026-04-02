package controllers

import (
	"net/http"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
)

// GetAllUsers mengambil semua daftar pengguna untuk Admin
func GetAllUsers(c *gin.Context) {
	var users []models.User
	// Ambil semua user tanpa menyertakan password
	if err := config.DB.Order("id desc").Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data pengguna"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil",
		"data":    users,
	})
}

// UpdateUserBalance memperbarui saldo user secara manual oleh Admin
func UpdateUserBalance(c *gin.Context) {
	userId := c.Param("id")
	var input struct {
		Amount float64 `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan"})
		return
	}

	// Update Saldo
	user.Balance += input.Amount
	config.DB.Save(&user)

	// Catat log mutasi manual
	mutationType := "credit"
	if input.Amount < 0 {
		mutationType = "debit"
	}

	config.DB.Create(&models.BalanceLog{
		UserID: user.ID,
		Type:   mutationType,
		Amount: input.Amount,
		Note:   "Penyesuaian saldo manual oleh Admin",
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "Saldo berhasil diperbarui",
		"new_balance": user.Balance,
	})
}
