package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/danishyusrah/smmpanel/utils"
	"github.com/gin-gonic/gin"
)

// mpServiceStruct adalah struktur data sementara untuk membaca JSON dari Medanpedia.
// Tipe data disesuaikan dengan respons aktual API (int dan float64, bukan string).
type mpServiceStruct struct {
	ID          int     `json:"id"`
	Category    string  `json:"category"`
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Price       float64 `json:"price"`
	Min         int     `json:"min"`
	Max         int     `json:"max"`
	Refill      int     `json:"refill"`
	AverageTime string  `json:"average_time"`
	Description string  `json:"description"`
}

// GetAdminStats mengambil ringkasan statistik untuk dashboard admin
func GetAdminStats(c *gin.Context) {
	var userCount int64
	var orderCount int64
	var totalRevenue float64

	config.DB.Model(&models.User{}).Count(&userCount)
	config.DB.Model(&models.Order{}).Count(&orderCount)

	// COALESCE agar tidak NULL jika belum ada deposit sukses
	config.DB.Model(&models.Deposit{}).
		Where("status = ?", "success").
		Select("COALESCE(sum(amount), 0)").
		Row().Scan(&totalRevenue)

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil statistik admin",
		"stats": gin.H{
			"total_pengguna": userCount,
			"total_pesanan":  orderCount,
			"total_omzet":    totalRevenue,
		},
	})
}

// SyncServices menarik seluruh layanan dari Medanpedia lalu menyimpan / memperbarui ke database lokal.
// Endpoint Medanpedia: POST https://api.medanpedia.co.id/services
func SyncServices(c *gin.Context) {
	resp, err := utils.CallMedanpediaAPI("services", nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal terhubung ke API Medanpedia: " + err.Error()})
		return
	}

	if !resp.Status {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Medanpedia menolak permintaan: " + resp.Msg})
		return
	}

	var providerServices []mpServiceStruct
	if err := json.Unmarshal(resp.Data, &providerServices); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca data layanan dari provider"})
		return
	}

	newServices := 0
	updatedServices := 0

	for _, ps := range providerServices {
		// Markup harga jual 20% dari harga modal provider
		sellingPrice := ps.Price * 1.20

		// Pastikan kategori sudah ada di DB, jika belum buat otomatis
		var category models.Category
		config.DB.Where("name = ?", ps.Category).FirstOrCreate(&category, models.Category{
			Name:   ps.Category,
			Status: "active",
		})

		// ProviderServiceID disimpan sebagai string di model,
		// gunakan strconv.Itoa untuk konversi dari int
		providerServiceIDStr := strconv.Itoa(ps.ID)

		var service models.Service
		err := config.DB.Where("provider_service_id = ?", providerServiceIDStr).First(&service).Error

		if err != nil {
			// Layanan belum ada → INSERT baru
			newService := models.Service{
				CategoryID:        category.ID,
				Name:              ps.Name,
				Min:               ps.Min,
				Max:               ps.Max,
				Price:             sellingPrice,
				ProviderPrice:     ps.Price,
				ProviderID:        "medanpedia",
				ProviderServiceID: providerServiceIDStr,
				Status:            "active",
			}
			config.DB.Create(&newService)
			newServices++
		} else {
			// Layanan sudah ada → UPDATE data terkini
			service.Name          = ps.Name
			service.Min           = ps.Min
			service.Max           = ps.Max
			service.Price         = sellingPrice
			service.ProviderPrice = ps.Price
			config.DB.Save(&service)
			updatedServices++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Sinkronisasi layanan dari Medanpedia berhasil",
		"stats": gin.H{
			"total_diterima":  len(providerServices),
			"layanan_baru":    newServices,
			"layanan_diupdate": updatedServices,
		},
	})
}