package controllers

import (
	"math"
	"net/http"
	"strconv"

	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
)

// --- MEMBER SIDE ---

func CreateTicket(c *gin.Context) {
	var input struct {
		Subject string `json:"subject" binding:"required"`
		Message string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
		return
	}

	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(uint)

	ticket := models.Ticket{
		UserID:  userID,
		Subject: input.Subject,
		Status:  "open",
	}

	if err := config.DB.Create(&ticket).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat tiket"})
		return
	}

	reply := models.TicketReply{
		TicketID: ticket.ID,
		UserID:   userID,
		Message:  input.Message,
	}
	config.DB.Create(&reply)

	c.JSON(http.StatusOK, gin.H{"message": "Tiket berhasil dibuat", "data": ticket})
}

func GetMyTickets(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(uint)

	var tickets []models.Ticket
	config.DB.Where("user_id = ?", userID).Order("updated_at desc").Find(&tickets)

	c.JSON(http.StatusOK, gin.H{"data": tickets})
}

func GetTicketDetails(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(uint)
	ticketID := c.Param("id")

	var ticket models.Ticket
	if err := config.DB.Preload("Replies.User").Where("id = ? AND user_id = ?", ticketID, userID).First(&ticket).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": ticket})
}

func ReplyTicket(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(uint)
	ticketID := c.Param("id")

	var input struct {
		Message string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pesan wajib diisi"})
		return
	}

	var ticket models.Ticket
	if err := config.DB.Where("id = ? AND user_id = ?", ticketID, userID).First(&ticket).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}

	reply := models.TicketReply{
		TicketID: ticket.ID,
		UserID:   userID,
		Message:  input.Message,
	}
	config.DB.Create(&reply)

	ticket.Status = "open" // Ubah kembali ke open karena user membalas
	config.DB.Save(&ticket)

	c.JSON(http.StatusOK, gin.H{"message": "Balasan berhasil dikirim", "data": reply})
}

// --- ADMIN SIDE ---

func GetAllTickets(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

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
	// Hitung total tiket di database
	config.DB.Model(&models.Ticket{}).Count(&total)

	var tickets []models.Ticket
	// Ambil tiket beserta relasi User, urutkan dari yang terakhir diupdate
	if err := config.DB.Preload("User").Order("updated_at desc").Limit(limit).Offset(offset).Find(&tickets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data tiket"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data tiket",
		"data":    tickets,
		"meta": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": int(math.Ceil(float64(total) / float64(limit))),
		},
	})
}

func GetAdminTicketDetails(c *gin.Context) {
	ticketID := c.Param("id")

	var ticket models.Ticket
	// Coba ambil tiket tanpa relasi user lebih dulu
	if err := config.DB.Preload("Replies.User").First(&ticket, ticketID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}

	// Coba preload relasi user, jika gagal, biarkan user nil
	_ = config.DB.Model(&ticket).Association("User").Find(&ticket.User)

	c.JSON(http.StatusOK, gin.H{"data": ticket})
}

func AdminReplyTicket(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	adminID := userIDRaw.(uint)
	ticketID := c.Param("id")

	var input struct {
		Message string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pesan wajib diisi"})
		return
	}

	var ticket models.Ticket
	if err := config.DB.First(&ticket, ticketID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}

	reply := models.TicketReply{
		TicketID: ticket.ID,
		UserID:   adminID, // Admin yg balas
		Message:  input.Message,
	}
	config.DB.Create(&reply)

	ticket.Status = "answered" // Ubah status menjadi dijawab admin
	config.DB.Save(&ticket)

	c.JSON(http.StatusOK, gin.H{"message": "Balasan berhasil dikirim ke user", "data": reply})
}

func CloseTicket(c *gin.Context) {
	ticketID := c.Param("id")

	var ticket models.Ticket
	if err := config.DB.First(&ticket, ticketID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}

	ticket.Status = "closed"
	config.DB.Save(&ticket)

	c.JSON(http.StatusOK, gin.H{"message": "Tiket berhasil ditutup"})
}
