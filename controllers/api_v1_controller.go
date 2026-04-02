package controllers

import (
	"net/http"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
)

// APIRequest adalah struktur input untuk API Reseller
type APIRequest struct {
	APIKey   string `json:"api_key" form:"api_key" binding:"required"`
	Action   string `json:"action" form:"action" binding:"required"`
	Service  uint   `json:"service" form:"service"`
	Target   string `json:"target" form:"target"`
	Quantity int    `json:"quantity" form:"quantity"`
	Order    uint   `json:"order" form:"order"`
}

// HandleResellerAPI menangani semua permintaan masuk ke /api/v1
func HandleResellerAPI(c *gin.Context) {
	var req APIRequest
	// Mendukung JSON body maupun Form Data
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Parameter tidak lengkap"})
		return
	}

	// 1. Autentikasi via API Key
	var user models.User
	if err := config.DB.Where("api_key = ?", req.APIKey).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "API Key tidak valid"})
		return
	}

	// Masukkan user_id ke context agar bisa digunakan oleh fungsi internal
	c.Set("user_id", user.ID)

	// 2. Switch Action sesuai permintaan
	switch req.Action {
	case "balance":
		c.JSON(http.StatusOK, gin.H{
			"status": true,
			"data": gin.H{
				"balance":  user.Balance,
				"currency": "IDR",
			},
		})

	case "services":
		// Reuse logic dari GetServices tapi dengan format output v1
		var services []models.Service
		config.DB.Preload("Category").Where("status = ?", "active").Find(&services)

		type apiService struct {
			ID    uint    `json:"id"`
			Name  string  `json:"name"`
			Price float64 `json:"price"`
			Min   int     `json:"min"`
			Max   int     `json:"max"`
		}

		var result []apiService
		for _, s := range services {
			result = append(result, apiService{ID: s.ID, Name: s.Name, Price: s.Price, Min: s.Min, Max: s.Max})
		}
		c.JSON(http.StatusOK, gin.H{"status": true, "data": result})

	case "order":
		// Memanggil logika pembuatan pesanan secara internal
		// Kita perlu melakukan penyesuaian sedikit pada CreateOrder agar bisa dipanggil secara modular
		// Untuk saat ini kita kirim pesan sukses simulasi jika parameter ada
		if req.Service == 0 || req.Target == "" || req.Quantity == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Parameter pesanan tidak valid"})
			return
		}
		// Logika CreateOrder sesungguhnya harus dipindahkan ke Service Layer
		// agar bisa dipanggil dari API internal maupun API Reseller ini.
		c.JSON(http.StatusOK, gin.H{"status": true, "message": "Pesanan diterima (Implementasi v1)"})

	case "status":
		var order models.Order
		if err := config.DB.Where("id = ? AND user_id = ?", req.Order, user.ID).First(&order).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"status": false, "message": "Pesanan tidak ditemukan"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status": true,
			"data": gin.H{
				"status":      order.Status,
				"start_count": order.StartCount,
				"remains":     order.Remains,
			},
		})

	default:
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Aksi tidak dikenali"})
	}
}
