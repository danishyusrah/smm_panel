package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// UpdatePasswordInput untuk validasi ganti password
type UpdatePasswordInput struct {
	OldPassword     string `json:"old_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword"`
}

// GenerateAPIKey menghasilkan string acak untuk kunci API
func GenerateAPIKey(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// Menghasilkan 32 byte acak
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat kunci API"})
		return
	}
	newKey := hex.EncodeToString(bytes)

	// Simpan ke database
	if err := config.DB.Model(&models.User{}).Where("id = ?", userID).Update("api_key", newKey).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan kunci API"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Kunci API berhasil diperbarui",
		"api_key": newKey,
	})
}

// UpdatePassword menangani perubahan kata sandi user
func UpdatePassword(c *gin.Context) {
	var input UpdatePasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid atau konfirmasi password salah"})
		return
	}

	userID, _ := c.Get("user_id")
	var user models.User
	config.DB.First(&user, userID)

	// Validasi password lama
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.OldPassword)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Kata sandi lama salah"})
		return
	}

	// Hash password baru
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.NewPassword), 10)
	user.Password = string(hashedPassword)
	config.DB.Save(&user)

	c.JSON(http.StatusOK, gin.H{"message": "Kata sandi berhasil diubah"})
}
