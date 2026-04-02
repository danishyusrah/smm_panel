package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// ConnectDB menginisialisasi koneksi ke database MySQL menggunakan GORM
func ConnectDB() {
	// Memuat variabel dari file .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Mengambil konfigurasi dari environment variables
	dbUser     := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost     := os.Getenv("DB_HOST")
	dbPort     := os.Getenv("DB_PORT")
	dbName     := os.Getenv("DB_NAME")

	// Format DSN (Data Source Name) untuk MySQL
	// parseTime=true dibutuhkan agar GORM bisa memparsing tipe data waktu dengan benar
	// interpolateParams=true mengurangi round-trip ke server untuk prepared statements
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&interpolateParams=true",
		dbUser, dbPassword, dbHost, dbPort, dbName,
	)

	// Konfigurasi logger GORM:
	// - Gunakan mode Warn (bukan Info) agar hanya query LAMBAT yang di-log ke terminal
	// - Threshold 200ms: query di atas 200ms dianggap slow query
	// - Ini mencegah terminal banjir log untuk setiap SELECT biasa
	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond, // Threshold slow query
			LogLevel:                  logger.Warn,            // Hanya log slow query & error
			IgnoreRecordNotFoundError: true,                   // Jangan log error "record not found"
			Colorful:                  true,                   // Warnai output log
		},
	)

	// Membuka koneksi menggunakan GORM
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger:                                   gormLogger,
		PrepareStmt:                              true,  // Cache prepared statements → query lebih cepat
		DisableForeignKeyConstraintWhenMigrating: false,
	})
	if err != nil {
		log.Fatal("Gagal terhubung ke database:", err)
	}

	// -----------------------------------------------------------------------
	// KONFIGURASI CONNECTION POOL
	// Tanpa ini, GORM default hanya membuat 2 koneksi → bottleneck parah
	// saat banyak request masuk bersamaan (terutama saat ada 1000+ layanan)
	// -----------------------------------------------------------------------
	sqlDB, err := database.DB()
	if err != nil {
		log.Fatal("Gagal mengambil instance sql.DB:", err)
	}

	// Jumlah koneksi idle yang dipertahankan di pool
	// Koneksi idle siap pakai tanpa overhead membuka koneksi baru
	sqlDB.SetMaxIdleConns(10)

	// Jumlah maksimum koneksi aktif yang boleh dibuka ke database sekaligus
	// Sesuaikan dengan kapasitas MySQL server Anda (biasanya max_connections = 151)
	sqlDB.SetMaxOpenConns(100)

	// Berapa lama sebuah koneksi boleh dipakai sebelum ditutup & dibuat ulang
	// Mencegah koneksi "basi" yang sudah timeout dari sisi MySQL
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Berapa lama koneksi idle boleh nganggur sebelum ditutup
	sqlDB.SetConnMaxIdleTime(30 * time.Minute)

	fmt.Println("✅ Koneksi database berhasil! Pool: 10 idle / 100 max koneksi")

	// Menyimpan instance database ke variabel global DB
	DB = database
}