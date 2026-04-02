package main

import (
	"log"
	"os"
	"time"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/controllers"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/danishyusrah/smmpanel/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Inisialisasi Koneksi Database
	// Membaca file .env dan membuka koneksi ke MySQL melalui package config
	config.ConnectDB()

	// 2. Auto-Migrate Models
	// GORM akan secara otomatis membuat atau memperbarui tabel di database
	// sesuai dengan struktur struct yang telah kita definisikan.
	log.Println("Menjalankan migrasi database otomatis...")
	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Service{},
		&models.Order{},
		&models.BalanceLog{},
		&models.Deposit{},
		// Tambahkan model lain di sini jika Anda sudah membuat models/ticket.go atau models/news.go
	)
	if err != nil {
		log.Fatalf("Gagal melakukan migrasi database: %v", err)
	}
	log.Println("Migrasi database berhasil!")

	// 3. Background Worker (Tugas Otomatis)
	// Menjalankan fungsi pengecekan status pesanan masal secara otomatis di latar belakang.
	// Menggunakan goroutine agar tidak memblokir jalannya server utama.
	go func() {
		// Interval pengecekan (contoh: setiap 10 menit)
		ticker := time.NewTicker(10 * time.Minute)
		log.Println("Worker Otomatis: Pengecekan status pesanan diaktifkan (Setiap 10 menit)")

		for range ticker.C {
			log.Println("Worker: Memulai sinkronisasi status pesanan ke provider...")
			// Memanggil fungsi PerformInternalStatusCheck yang ada di controllers/status_controller.go (Canvas)
			updatedCount := controllers.PerformInternalStatusCheck()
			log.Printf("Worker: Selesai. %d pesanan berhasil diperbarui.", updatedCount)
		}
	}()

	// 4. Konfigurasi Mode Gin
	// Mengatur mode Gin menjadi 'release' jika aplikasi berjalan di environment produksi
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Inisialisasi router default dari framework Gin
	router := gin.Default()

	// 5. Endpoint Health Check
	// Berguna untuk memastikan server berjalan tanpa harus melewati middleware auth
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "success",
			"message": "Server SMM Panel Aktif",
			"app":     os.Getenv("APP_NAME"),
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// 6. Daftarkan Seluruh Routing API
	// Memanggil SetupRoutes dari package routes untuk mendaftarkan endpoint Member & Admin
	routes.SetupRoutes(router)

	// 7. Jalankan Server
	// Mengambil port dari environment variable, default ke 8080 jika tidak diset
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Aplikasi %s berjalan pada port :%s", os.Getenv("APP_NAME"), port)

	// Menjalankan HTTP server
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
