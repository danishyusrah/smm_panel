package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/danishyusrah/smmpanel/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// mpStatusData merepresentasikan detail status tiap pesanan dari Medanpedia.
// Tipe data disesuaikan dengan respons aktual API (int, bukan string).
type mpStatusData struct {
	Msg        string `json:"msg"`
	Status     string `json:"status"`
	Charge     int    `json:"charge"`
	StartCount int    `json:"start_count"`
	Remains    int    `json:"remains"`
}

// CheckOrderStatus adalah handler HTTP untuk memicu pengecekan status secara manual dari Admin
func CheckOrderStatus(c *gin.Context) {
	updatedCount := PerformInternalStatusCheck()

	c.JSON(http.StatusOK, gin.H{
		"message":        "Proses pengecekan status massal selesai",
		"orders_updated": updatedCount,
	})
}

// RequestRefill menangani permintaan isi ulang untuk pesanan yang drop (khusus layanan bergaransi)
// Endpoint Medanpedia: POST https://api.medanpedia.co.id/refill
func RequestRefill(c *gin.Context) {
	orderID := c.Param("id")
	userID, _ := c.Get("user_id")

	var order models.Order
	// Pastikan order milik user yang sedang login
	if err := config.DB.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
		return
	}

	// Hanya pesanan dengan status success yang dapat direfill
	if order.Status != "success" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya pesanan yang sudah 'Success' yang dapat mengajukan refill"})
		return
	}

	if order.ProviderOrderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pesanan ini tidak memiliki ID provider, tidak bisa direfill"})
		return
	}

	// Tembak API Medanpedia untuk action 'refill'
	params := map[string]string{"id": order.ProviderOrderID}
	resp, err := utils.CallMedanpediaAPI("refill", params)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal terhubung ke provider: " + err.Error()})
		return
	}

	if !resp.Status {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Msg})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Permintaan refill berhasil dikirim ke provider!",
		"info":    resp.Msg,
	})
}

// PerformInternalStatusCheck melakukan pengecekan status massal ke Medanpedia.
// Menggunakan teknik Bulk Check (kirim banyak ID sekaligus) untuk efisiensi.
// Endpoint Medanpedia: POST https://api.medanpedia.co.id/status
//
// Response Medanpedia:
//   - Single ID  → key "data"   (object)
//   - Multi ID   → key "orders" (map[string]mpStatusData)
func PerformInternalStatusCheck() int {
	var orders []models.Order
	var updatedCount int

	// 1. Ambil maksimal 50 pesanan yang masih aktif (Pending / Processing)
	err := config.DB.
		Where("status IN ?", []string{"pending", "processing"}).
		Where("provider_order_id != ?", "").
		Limit(50).
		Find(&orders).Error

	if err != nil || len(orders) == 0 {
		return 0
	}

	// 2. Kumpulkan semua Provider Order ID, buat map untuk lookup cepat
	var ids []string
	orderMap := make(map[string]*models.Order)
	for i := range orders {
		ids = append(ids, orders[i].ProviderOrderID)
		orderMap[orders[i].ProviderOrderID] = &orders[i]
	}
	joinedIDs := strings.Join(ids, ",")

	// 3. Panggil API Medanpedia sekali saja dengan semua ID (Bulk Request)
	params := map[string]string{"id": joinedIDs}
	resp, err := utils.CallMedanpediaAPI("status", params)

	if err != nil || !resp.Status {
		log.Printf("[StatusWorker] API Error: %v | Msg: %s", err, func() string {
			if resp != nil {
				return resp.Msg
			}
			return "-"
		}())
		return 0
	}

	// 4. Parse response:
	//    - Jika lebih dari 1 ID → Medanpedia mengembalikan key "orders" (map)
	//    - Jika hanya 1 ID      → Medanpedia mengembalikan key "data"   (object tunggal)
	var bulkData map[string]mpStatusData

	// Coba parse dari key "orders" terlebih dahulu (response bulk)
	if len(resp.Orders) > 0 && string(resp.Orders) != "null" {
		if err := json.Unmarshal(resp.Orders, &bulkData); err != nil {
			log.Printf("[StatusWorker] Gagal parse 'orders': %v", err)
			return 0
		}
	} else if len(resp.Data) > 0 && string(resp.Data) != "null" {
		// Fallback: parse dari key "data" (response single)
		var singleData mpStatusData
		if err := json.Unmarshal(resp.Data, &singleData); err != nil {
			log.Printf("[StatusWorker] Gagal parse 'data': %v", err)
			return 0
		}
		// Bungkus ke dalam map agar loop di bawah bisa dipakai secara seragam
		bulkData = map[string]mpStatusData{ids[0]: singleData}
	} else {
		log.Printf("[StatusWorker] Response tidak mengandung 'data' maupun 'orders'")
		return 0
	}

	// 5. Iterasi setiap hasil dan lakukan update / refund jika diperlukan
	for provID, data := range bulkData {
		order, exists := orderMap[provID]
		if !exists {
			continue
		}

		// Normalisasi status ke lowercase agar konsisten dengan enum DB
		newStatus := strings.ToLower(data.Status)
		if newStatus == "canceled" {
			newStatus = "error"
		}

		// Lewati jika status tidak berubah
		if newStatus == order.Status {
			continue
		}

		// Jika status berubah ke Partial atau Error → eksekusi refund ke user
		if newStatus == "error" || newStatus == "partial" {
			errRefund := config.DB.Transaction(func(tx *gorm.DB) error {
				var user models.User

				// Lock baris user untuk keamanan saldo (mencegah race condition)
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, order.UserID).Error; err != nil {
					return err
				}

				var refundAmount float64
				var note string

				if newStatus == "error" {
					// Error: kembalikan 100% harga pesanan
					refundAmount = order.Price
					note = fmt.Sprintf("Refund Otomatis Order #%d - Gagal (Error)", order.ID)
				} else if newStatus == "partial" {
					// Partial: kembalikan harga proporsional berdasarkan sisa kuantitas
					if order.Quantity > 0 {
						pricePerItem := order.Price / float64(order.Quantity)
						refundAmount = pricePerItem * float64(data.Remains)
					}
					note = fmt.Sprintf("Refund Partial Order #%d - Sisa %d kuantitas", order.ID, data.Remains)
				}

				if refundAmount > 0 {
					user.Balance += refundAmount
					if err := tx.Save(&user).Error; err != nil {
						return err
					}
					refundLog := models.BalanceLog{
						UserID: user.ID,
						Type:   "credit",
						Amount: refundAmount,
						Note:   note,
					}
					if err := tx.Create(&refundLog).Error; err != nil {
						return err
					}
				}

				// Update status, start_count, dan remains di order
				return tx.Model(order).Updates(map[string]interface{}{
					"status":      newStatus,
					"start_count": data.StartCount,
					"remains":     data.Remains,
				}).Error
			})

			if errRefund != nil {
				log.Printf("[StatusWorker] Gagal refund Order #%d: %v", order.ID, errRefund)
			} else {
				updatedCount++
				log.Printf("[StatusWorker] Order #%d diupdate ke '%s', refund diproses", order.ID, newStatus)
			}

		} else {
			// Update status normal (Success / Processing) tanpa refund
			result := config.DB.Model(order).Updates(map[string]interface{}{
				"status":      newStatus,
				"start_count": data.StartCount,
				"remains":     data.Remains,
			})
			if result.Error == nil {
				updatedCount++
				log.Printf("[StatusWorker] Order #%d diupdate ke '%s'", order.ID, newStatus)
			}
		}
	}

	log.Printf("[StatusWorker] Selesai. %d pesanan diperbarui dari %d yang diperiksa", updatedCount, len(orders))
	return updatedCount
}

// GetOrderStatusByID mengambil status terbaru satu pesanan langsung dari Medanpedia (on-demand)
// Endpoint Medanpedia: POST https://api.medanpedia.co.id/status
func GetOrderStatusByID(c *gin.Context) {
	orderID := c.Param("id")
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(uint)

	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pesanan tidak ditemukan"})
		return
	}

	if order.ProviderOrderID == "" {
		c.JSON(http.StatusOK, gin.H{
			"message": "Pesanan belum diteruskan ke provider",
			"data":    order,
		})
		return
	}

	// Tembak Medanpedia untuk status real-time
	params := map[string]string{"id": order.ProviderOrderID}
	resp, err := utils.CallMedanpediaAPI("status", params)

	if err != nil || !resp.Status {
		// Jika gagal, kembalikan data lokal saja
		c.JSON(http.StatusOK, gin.H{
			"message": "Status dari cache lokal (provider tidak dapat dihubungi)",
			"data":    order,
		})
		return
	}

	// Parse data status dari Medanpedia
	var statusData mpStatusData
	if err := json.Unmarshal(resp.Data, &statusData); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "Berhasil diambil dari cache lokal",
			"data":    order,
		})
		return
	}

	// Normalisasi dan update ke DB jika status berubah
	newStatus := strings.ToLower(statusData.Status)
	if newStatus == "canceled" {
		newStatus = "error"
	}

	if newStatus != order.Status {
		config.DB.Model(&order).Updates(map[string]interface{}{
			"status":      newStatus,
			"start_count": statusData.StartCount,
			"remains":     statusData.Remains,
		})
		order.Status = newStatus
		order.StartCount = statusData.StartCount
		order.Remains = statusData.Remains
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status pesanan berhasil diperbarui",
		"data": gin.H{
			"id":          order.ID,
			"status":      order.Status,
			"start_count": order.StartCount,
			"remains":     order.Remains,
			"charge":      strconv.FormatFloat(order.Price, 'f', 0, 64),
		},
	})
}