package controllers

import (
	"math"
	"net/http"
	"strconv"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
)

// GetAllUsers mengambil semua daftar pengguna untuk Admin
func GetAllUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var total int64
	config.DB.Model(&models.User{}).Count(&total)

	var users []models.User
	// Ambil semua user tanpa menyertakan password dengan pagination
	if err := config.DB.Order("id desc").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data pengguna"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil",
		"data":    users,
		"meta": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": int(math.Ceil(float64(total) / float64(limit))),
		},
	})
}

// UpdateUserBalance memperbarui saldo user secara manual oleh Admin
func UpdateUserBalance(c *gin.Context) {
	userID := c.Param("id")

	var input struct {
		Action string  `json:"action" binding:"required"` // "add" atau "deduct"
		Amount float64 `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid: " + err.Error()})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
		return
	}

	if input.Action == "add" {
		user.Balance += input.Amount
	} else if input.Action == "deduct" {
		if user.Balance < input.Amount {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Saldo pengguna tidak mencukupi untuk pemotongan"})
			return
		}
		user.Balance -= input.Amount
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Action harus 'add' atau 'deduct'"})
		return
	}

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui saldo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Saldo berhasil diperbarui",
		"data": gin.H{
			"user_id":     user.ID,
			"new_balance": user.Balance,
		},
	})
}
