package controllers

import (
	"math"
	"net/http"
	"strconv"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
)

// GetAllDeposits mengambil semua riwayat deposit untuk Admin dengan pagination
func GetAllDeposits(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var total int64
	// Hitung total seluruh deposit di database
	config.DB.Model(&models.Deposit{}).Count(&total)

	var deposits []models.Deposit

	// Ambil semua deposit beserta relasi User, urutkan dari yang terbaru
	if err := config.DB.Preload("User").Order("id desc").Limit(limit).Offset(offset).Find(&deposits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data deposit"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data deposit",
		"data":    deposits,
		"meta": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": int(math.Ceil(float64(total) / float64(limit))),
		},
	})
}

// UpdateDepositStatus memungkinkan admin mengubah status deposit secara manual
func UpdateDepositStatus(c *gin.Context) {
	depositID := c.Param("id")

	var input struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid: status wajib diisi"})
		return
	}

	var deposit models.Deposit
	if err := config.DB.First(&deposit, depositID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Deposit tidak ditemukan"})
		return
	}

	// Update status deposit
	deposit.Status = input.Status
	if err := config.DB.Save(&deposit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status deposit"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status deposit berhasil diperbarui",
		"data":    deposit,
	})
}
