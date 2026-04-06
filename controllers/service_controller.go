package controllers

import (
	"net/http"
	"strconv"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/gin-gonic/gin"
)

// ServiceResponse adalah struktur flat untuk response layanan.
// Kita TIDAK embed struct models.Service agar tidak trigger N+1 query dari GORM Preload.
// Semua field diambil langsung via SELECT + JOIN dalam satu query tunggal.
type ServiceResponse struct {
	ID                uint    `json:"id"`
	Name              string  `json:"name"`
	Category          string  `json:"category"`     // Langsung dari JOIN, bukan nested object
	CategoryID        uint    `json:"category_id"`
	Price             float64 `json:"price"`
	ProviderPrice     float64 `json:"provider_price"`
	Min               int     `json:"min"`
	Max               int     `json:"max"`
	Status            string  `json:"status"`
	ProviderServiceID string  `json:"provider_service_id"`
}

// GetServices mengambil daftar layanan aktif dengan JOIN ke tabel categories.
//
// Optimasi yang diterapkan:
//  1. Gunakan Joins("JOIN") + Select kolom spesifik → 1 query tunggal (bukan 2 query N+1)
//  2. Hanya ambil kolom yang dibutuhkan frontend → kurangi transfer data
//  3. Pagination (default 50 per halaman) → tidak load semua 1000+ baris sekaligus
//  4. Scan ke DTO (ServiceResponse) → tidak load relasi GORM yang tidak perlu
func GetServices(c *gin.Context) {

	// --- Pagination ---
	pageStr  := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "50")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 50
	} else if limit > 10000 {
		limit = 10000 // Naikkan batas maksimal menjadi 10.000
	}
	offset := (page - 1) * limit

	// --- Filter opsional berdasarkan nama kategori ---
	categoryFilter := c.Query("category") // ?category=Instagram

	// --- Hitung total untuk metadata pagination ---
	var total int64
	countQuery := config.DB.Table("services").
		Where("services.status = ? AND services.deleted_at IS NULL", "active")
	if categoryFilter != "" {
		countQuery = countQuery.
			Joins("JOIN categories ON categories.id = services.category_id").
			Where("categories.name = ?", categoryFilter)
	}
	countQuery.Count(&total)

	// --- Query utama: 1 JOIN, pilih kolom spesifik ---
	// Ini menggantikan Preload("Category") yang menghasilkan 2 query terpisah.
	// Dengan JOIN, MySQL menggabungkan data dalam satu eksekusi query.
	query := config.DB.Table("services").
		Select(`
			services.id,
			services.name,
			categories.name  AS category,
			services.category_id,
			services.price,
			services.provider_price,
			services.min,
			services.max,
			services.status,
			services.provider_service_id
		`).
		Joins("JOIN categories ON categories.id = services.category_id AND categories.deleted_at IS NULL").
		Where("services.status = ? AND services.deleted_at IS NULL", "active").
		Order("categories.name ASC, services.name ASC").
		Limit(limit).
		Offset(offset)

	if categoryFilter != "" {
		query = query.Where("categories.name = ?", categoryFilter)
	}

	var services []ServiceResponse
	if err := query.Scan(&services).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar layanan"})
		return
	}

	// Kembalikan data beserta metadata pagination
	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data layanan",
		"meta": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
		"data": services,
	})
}
