package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/danishyusrah/smmpanel/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// OrderInput adalah struktur untuk menangkap JSON dari pengguna saat membuat pesanan
type OrderInput struct {
	ServiceID uint   `json:"service_id" binding:"required"`
	Target    string `json:"target" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,gt=0"` // Kuantitas harus lebih dari 0
}

// mpOrderData adalah struktur untuk membaca balasan "data.id" pesanan dari Medanpedia.
// Medanpedia mengembalikan id sebagai integer, bukan string.
type mpOrderData struct {
	ID int `json:"id"`
}

// CreateOrder menangani proses pemotongan saldo, pembuatan pesanan, dan penembakan API Provider
func CreateOrder(c *gin.Context) {
	var input OrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid: " + err.Error()})
		return
	}

	// Ambil ID User dari context (sudah disisipkan oleh middleware RequireAuth)
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(uint)

	// 1. Validasi Layanan
	var service models.Service
	if err := config.DB.First(&service, input.ServiceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Layanan tidak ditemukan"})
		return
	}

	if service.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Layanan sedang tidak aktif"})
		return
	}

	// 2. Validasi Kuantitas (Min/Max)
	if input.Quantity < service.Min || input.Quantity > service.Max {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Kuantitas pemesanan harus antara %d dan %d", service.Min, service.Max),
		})
		return
	}

	// 3. Kalkulasi Harga (harga layanan per 1000 kuantitas)
	totalPrice := (service.Price / 1000.0) * float64(input.Quantity)

	var order models.Order

	// -------------------------------------------------------------------
	// TRANSAKSI 1: PEMOTONGAN SALDO & PEMBUATAN ORDER (PESSIMISTIC LOCKING)
	// Menggunakan FOR UPDATE agar tidak ada race condition antar request
	// -------------------------------------------------------------------
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User

		// Kunci baris user agar tidak ada proses lain yang mengubah saldo secara bersamaan
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, userID).Error; err != nil {
			return err
		}

		// Cek kecukupan saldo
		if user.Balance < totalPrice {
			return fmt.Errorf("saldo Anda tidak mencukupi. Saldo saat ini: Rp %.0f, dibutuhkan: Rp %.0f", user.Balance, totalPrice)
		}

		// Potong saldo user
		user.Balance -= totalPrice
		if err := tx.Save(&user).Error; err != nil {
			return err
		}

		// Buat record order dengan status awal "pending"
		order = models.Order{
			UserID:    userID,
			ServiceID: service.ID,
			Target:    input.Target,
			Quantity:  input.Quantity,
			Price:     totalPrice,
			Status:    "pending",
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		// Catat mutasi saldo (debit)
		balanceLog := models.BalanceLog{
			UserID: userID,
			Type:   "debit",
			Amount: totalPrice,
			Note:   fmt.Sprintf("Order #%d - %s (Qty: %d)", order.ID, service.Name, input.Quantity),
		}
		if err := tx.Create(&balanceLog).Error; err != nil {
			return err
		}

		return nil
	})

	// Jika pemotongan saldo gagal (misal: saldo tidak cukup)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// -------------------------------------------------------------------
	// PROSES API: TEMBAK KE MEDANPEDIA
	// Dilakukan di luar transaksi DB agar tidak menahan koneksi database
	// Endpoint: POST https://api.medanpedia.co.id/order
	// -------------------------------------------------------------------
	params := map[string]string{
		"service":  service.ProviderServiceID,
		"target":   input.Target,
		"quantity": strconv.Itoa(input.Quantity),
	}

	resp, errAPI := utils.CallMedanpediaAPI("order", params)

	// Jika terjadi network error ATAU Medanpedia menolak pesanan
	if errAPI != nil || !resp.Status {

		// -------------------------------------------------------------------
		// TRANSAKSI 2: REFUND SALDO OTOMATIS KARENA PROVIDER ERROR
		// -------------------------------------------------------------------
		config.DB.Transaction(func(tx *gorm.DB) error {
			var userToRefund models.User
			tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&userToRefund, userID)

			// Kembalikan dana yang sudah dipotong
			userToRefund.Balance += totalPrice
			tx.Save(&userToRefund)

			// Tandai order sebagai error
			order.Status = "error"
			tx.Save(&order)

			// Catat mutasi pengembalian dana (credit)
			refundLog := models.BalanceLog{
				UserID: userID,
				Type:   "credit",
				Amount: totalPrice,
				Note:   fmt.Sprintf("Refund Order #%d - Gagal diteruskan ke Provider", order.ID),
			}
			tx.Create(&refundLog)
			return nil
		})

		// Gunakan resp.Msg (bukan resp.Message) sesuai format JSON Medanpedia
		errMsg := "Gagal terhubung ke provider"
		if resp != nil && resp.Msg != "" {
			errMsg = resp.Msg
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Pesanan gagal diproses, saldo telah dikembalikan otomatis. Alasan: " + errMsg,
		})
		return
	}

	// -------------------------------------------------------------------
	// BERHASIL: Simpan Provider Order ID dari Medanpedia ke record order kita
	// Medanpedia mengembalikan id sebagai integer, konversi ke string untuk disimpan
	// -------------------------------------------------------------------
	var providerData mpOrderData
	if err := json.Unmarshal(resp.Data, &providerData); err == nil && providerData.ID > 0 {
		order.ProviderOrderID = strconv.Itoa(providerData.ID)
		order.Status = "pending"
		config.DB.Save(&order)
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": fmt.Sprintf("Pesanan #%d berhasil dibuat!", order.ID),
		"data":    order,
	})
}