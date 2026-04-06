package routes

import (
	"github.com/danishyusrah/smmpanel/controllers"
	"github.com/danishyusrah/smmpanel/middlewares"
	"github.com/gin-gonic/gin"
)

// SetupRoutes mendefinisikan seluruh endpoint API untuk sistem SMM Panel
func SetupRoutes(router *gin.Engine) {
	// Middleware CORS untuk mengizinkan akses dari frontend (HTML/JS)
	router.Use(middlewares.CORSMiddleware())

	// Prefix utama untuk seluruh API
	api := router.Group("/api")
	{
		// --------------------------------------------------
		// RUTE PUBLIK (Tanpa Login)
		// --------------------------------------------------

		// Grup Autentikasi
		auth := api.Group("/auth")
		{
			auth.POST("/register", controllers.Register)
			auth.POST("/login", controllers.Login)
		}

		// Webhook untuk Payment Gateway (Tripay)
		api.POST("/callback/tripay", controllers.TripayCallback)

		// API v1 untuk Reseller (Autentikasi via API Key di Body)
		// Ini adalah endpoint tunggal yang menangani 'action' seperti di dokumentasi
		api.POST("/v1", controllers.HandleResellerAPI)

		// --------------------------------------------------
		// RUTE MEMBER (Wajib JWT Token)
		// --------------------------------------------------
		protected := api.Group("/")
		protected.Use(middlewares.RequireAuth())
		{
			// Profil & Pengaturan Akun
			protected.GET("/profile", controllers.GetProfile)
			protected.POST("/user/api-key", controllers.GenerateAPIKey)
			protected.PATCH("/user/password", controllers.UpdatePassword)

			// Berita & Informasi
			protected.GET("/news", controllers.GetLatestNews)

			// Fitur Utama SMM
			protected.GET("/services", controllers.GetServices)
			protected.POST("/order", controllers.CreateOrder)
			protected.GET("/history", controllers.GetOrderHistory)

			// Fitur Deposit (Isi Saldo)
			protected.POST("/deposit", controllers.CreateDeposit)
			protected.GET("/deposits", controllers.GetUserDeposits) // Tambahan rute untuk riwayat deposit member

			// Sistem Tiket Bantuan (Member)
			protected.POST("/tickets", controllers.CreateTicket)
			protected.GET("/tickets", controllers.GetMyTickets)
			protected.GET("/tickets/:id", controllers.GetTicketDetails)
			protected.POST("/tickets/:id/reply", controllers.ReplyTicket)
		}

		// --------------------------------------------------
		// RUTE ADMIN (Wajib Login & Role Admin)
		// --------------------------------------------------
		admin := api.Group("/admin")
		admin.Use(middlewares.RequireAuth())
		admin.Use(middlewares.RequireAdmin())
		{
			// Ringkasan Statistik
			admin.GET("/dashboard", controllers.GetAdminStats)

			// Manajemen Pengguna
			admin.GET("/users", controllers.GetAllUsers)
			admin.PATCH("/users/:id/balance", controllers.UpdateUserBalance)

			// Manajemen Berita (Admin)
			admin.POST("/news", controllers.CreateNews)
			admin.DELETE("/news/:id", controllers.DeleteNews)

			// Manajemen Pesanan & Deposit
			admin.GET("/orders", controllers.GetAllOrders)
			admin.GET("/deposits", controllers.GetAllDeposits)
			admin.PATCH("/deposits/:id", controllers.UpdateDepositStatus)

			// Manajemen Tiket (Admin Side)
			admin.GET("/tickets", controllers.GetAllTickets)
			admin.GET("/tickets/:id", controllers.GetAdminTicketDetails)
			admin.POST("/tickets/:id/reply", controllers.AdminReplyTicket)
			admin.PATCH("/tickets/:id/close", controllers.CloseTicket)

			// Otomasi Provider (Medanpedia)
			admin.POST("/services/sync", controllers.SyncServices)
			admin.POST("/orders/check-status", controllers.CheckOrderStatus)
		}
	}
}
