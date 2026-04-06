package main

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/controllers"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/danishyusrah/smmpanel/routes"
	"github.com/gin-gonic/gin"
)

// PERBAIKAN: Perintah untuk menanamkan folder frontend ke dalam binary
//
//go:embed frontend/*
var embedFrontend embed.FS

func main() {
	// 1. Koneksi Database
	config.ConnectDB()

	// 2. Auto-Migrate Models
	log.Println("Menjalankan migrasi database otomatis...")
	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Service{},
		&models.Order{},
		&models.BalanceLog{},
		&models.Deposit{},
		&models.News{},
		&models.Ticket{},
		&models.TicketReply{},
	)
	if err != nil {
		log.Fatalf("Gagal melakukan migrasi database: %v", err)
	}

	// 3. Background Worker
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		for range ticker.C {
			controllers.PerformInternalStatusCheck()
		}
	}()

	// 4. Konfigurasi Gin
	if os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// 5. Integrasi Frontend (HTML & Assets)
	// Kita ambil sub-folder "frontend" agar path di route lebih bersih
	frontendFiles, _ := fs.Sub(embedFrontend, "frontend")

	// Daftarkan template HTML dari file yang di-embed
	templ := template.Must(template.New("").ParseFS(embedFrontend, "frontend/*.html"))
	router.SetHTMLTemplate(templ)

	// Sajikan file statis (jika ada folder assets seperti css/js)
	router.StaticFS("/assets", http.FS(frontendFiles))

	// 6. Setup API & Page Routes
	routes.SetupRoutes(router)

	// 7. Route untuk Halaman Web (Agar user bisa buka langsung tanpa .html)
	// Halaman Utama/Landing
	router.GET("/", func(c *gin.Context) { c.HTML(http.StatusOK, "index.html", nil) })
	// Halaman Login & Register
	router.GET("/login", func(c *gin.Context) { c.HTML(http.StatusOK, "login.html", nil) })
	router.GET("/register", func(c *gin.Context) { c.HTML(http.StatusOK, "register.html", nil) })
	// Dashboard & Fitur
	router.GET("/home", func(c *gin.Context) { c.HTML(http.StatusOK, "home.html", nil) })
	router.GET("/order", func(c *gin.Context) { c.HTML(http.StatusOK, "order.html", nil) })
	router.GET("/history", func(c *gin.Context) { c.HTML(http.StatusOK, "history.html", nil) })
	router.GET("/services", func(c *gin.Context) { c.HTML(http.StatusOK, "services.html", nil) })
	router.GET("/deposit", func(c *gin.Context) { c.HTML(http.StatusOK, "deposit.html", nil) })
	router.GET("/tickets", func(c *gin.Context) { c.HTML(http.StatusOK, "tickets.html", nil) })
	router.GET("/ticket-detail", func(c *gin.Context) { c.HTML(http.StatusOK, "ticket_detail.html", nil) })
	router.GET("/settings", func(c *gin.Context) { c.HTML(http.StatusOK, "settings.html", nil) })
	router.GET("/api-docs", func(c *gin.Context) { c.HTML(http.StatusOK, "api_docs.html", nil) })

	// Route Admin
	admin := router.Group("/admin")
	{
		admin.GET("/", func(c *gin.Context) { c.HTML(http.StatusOK, "admin_index.html", nil) })
		admin.GET("/users", func(c *gin.Context) { c.HTML(http.StatusOK, "admin_users.html", nil) })
		admin.GET("/orders", func(c *gin.Context) { c.HTML(http.StatusOK, "admin_orders.html", nil) })
		admin.GET("/deposits", func(c *gin.Context) { c.HTML(http.StatusOK, "admin_deposits.html", nil) })
		admin.GET("/tickets", func(c *gin.Context) { c.HTML(http.StatusOK, "admin_tickets.html", nil) })
	}

	// 8. Jalankan Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server menyatu berjalan di: http://localhost:%s", port)
	router.Run(":" + port)
}
