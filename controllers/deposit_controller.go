package controllers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DepositInput untuk request pembuatan deposit dari user
type DepositInput struct {
	Amount float64 `json:"amount" binding:"required,gt=10000"` // Minimal deposit misal Rp 10.000
	Method string  `json:"method" binding:"required"`          // Contoh: "QRIS", "BCAVA"
}

// TripayCallbackPayload adalah struktur data yang dikirim Tripay saat user berhasil bayar
type TripayCallbackPayload struct {
	Reference     string `json:"reference"`      // ID Transaksi di Tripay
	MerchantRef   string `json:"merchant_ref"`   // ID Transaksi di database kita
	Status        string `json:"status"`         // "PAID", "UNPAID", "EXPIRED", "FAILED"
	TotalAmount   int    `json:"total_amount"`
}

// CreateDeposit menangani request top-up saldo dari user
func CreateDeposit(c *gin.Context) {
	var input DepositInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid: " + err.Error()})
		return
	}

	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(uint)

	// Simpan data deposit ke database (Status Pending)
	deposit := models.Deposit{
		UserID:          userID,
		Method:          input.Method,
		Amount:          input.Amount,
		BalanceReceived: input.Amount, // Asumsi rate 1:1, jika ada fee bisa dikurangi di sini
		Status:          "pending",
	}

	if err := config.DB.Create(&deposit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat request deposit"})
		return
	}

	// Buat Merchant Reference yang unik (misal: DEP-1, DEP-2)
	merchantRef := fmt.Sprintf("DEP-%d", deposit.ID)

	// TODO: Di sinilah Anda menembak API Tripay (Endpoint Create Transaction)
	// mengirimkan merchantRef, amount, dan method.
	// Tripay akan mengembalikan `checkout_url` atau `qr_url` untuk dibayar user.
	// Untuk saat ini kita simulasikan sukses membuat request lokal.

	deposit.ProviderReference = merchantRef
	config.DB.Save(&deposit)

	c.JSON(http.StatusOK, gin.H{
		"message": "Permintaan deposit berhasil dibuat",
		"data": gin.H{
			"deposit_id":   deposit.ID,
			"merchant_ref": merchantRef,
			"amount":       deposit.Amount,
			"status":       deposit.Status,
			// "checkout_url": url_dari_tripay_disini
		},
	})
}

// TripayCallback menerima notifikasi otomatis dari Tripay (Webhook)
func TripayCallback(c *gin.Context) {
	// 1. Ambil Signature dari header (Tripay-Signature)
	signature := c.GetHeader("Tripay-Signature")

	// 2. Baca body JSON asli (raw body)
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membaca body request"})
		return
	}

	// 3. Validasi Keamanan (Wajib!) - Membuat HMAC SHA256 dari body dan private key
	privateKey := os.Getenv("TRIPAY_PRIVATE_KEY") // Anda harus menambahkannya di .env
	mac := hmac.New(sha256.New, []byte(privateKey))
	mac.Write(bodyBytes)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	if signature != expectedSignature {
		c.JSON(http.StatusForbidden, gin.H{"error": "Signature tidak valid! Percobaan peretasan."})
		return
	}

	// 4. Parse JSON
	var payload TripayCallbackPayload
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON tidak valid"})
		return
	}

	// Cek apakah status dari Tripay adalah PAID (Sudah dibayar)
	if payload.Status == "PAID" {
		// TRANSAKSI DATABASE (Pessimistic Locking)
		err := config.DB.Transaction(func(tx *gorm.DB) error {
			var deposit models.Deposit

			// Ekstrak ID Deposit dari MerchantRef (misal: "DEP-1" -> ID 1)
			// (Asumsi payload.MerchantRef formatnya benar, pencarian menggunakan ProviderReference)
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("provider_reference = ?", payload.MerchantRef).First(&deposit).Error; err != nil {
				return err // Deposit tidak ditemukan
			}

			// Cegah double mutasi jika status sudah success sebelumnya
			if deposit.Status == "success" {
				return nil // Anggap sukses dan abaikan (idempotent)
			}

			// Update deposit menjadi sukses
			deposit.Status = "success"
			if err := tx.Save(&deposit).Error; err != nil {
				return err
			}

			// Tambah saldo User (Locking row user)
			var user models.User
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, deposit.UserID).Error; err != nil {
				return err
			}

			user.Balance += deposit.BalanceReceived
			if err := tx.Save(&user).Error; err != nil {
				return err
			}

			// Catat mutasi penambahan saldo
			logBalance := models.BalanceLog{
				UserID: user.ID,
				Type:   "credit",
				Amount: deposit.BalanceReceived,
				Note:   fmt.Sprintf("Deposit Otomatis Via Tripay (Ref: %s)", payload.Reference),
			}
			return tx.Create(&logBalance).Error
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal update database: " + err.Error()})
			return
		}
	} else if payload.Status == "EXPIRED" || payload.Status == "FAILED" {
		// Update status deposit jadi expired/canceled jika gagal bayar
		config.DB.Model(&models.Deposit{}).Where("provider_reference = ?", payload.MerchantRef).Update("status", "canceled")
	}

	// Tripay membutuhkan balasan JSON success: true agar tidak mengirim ulang webhook
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GetUserDeposits mengambil riwayat deposit khusus untuk user yang sedang login
func GetUserDeposits(c *gin.Context) {
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Tidak diotorisasi"})
		return
	}
	userID := userIDRaw.(uint)

	pageStr := c.Query("page")
	limitStr := c.Query("limit")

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
	config.DB.Model(&models.Deposit{}).Where("user_id = ?", userID).Count(&total)

	var deposits []models.Deposit
	if err := config.DB.Where("user_id = ?", userID).Order("created_at desc").Limit(limit).Offset(offset).Find(&deposits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil riwayat deposit"})
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil riwayat deposit",
		"data":    deposits,
		"meta": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}
