package controllers

import (
	"net/http"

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

	userID, _ := c.Get("user_id")

	ticket := models.Ticket{
		UserID:  userID.(uint),
		Subject: input.Subject,
		Status:  "open",
	}

	if err := config.DB.Create(&ticket).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat tiket"})
		return
	}

	message := models.TicketMessage{
		TicketID: ticket.ID,
		UserID:   userID.(uint),
		Message:  input.Message,
	}
	config.DB.Create(&message)

	c.JSON(http.StatusCreated, gin.H{"message": "Tiket berhasil dibuat", "id": ticket.ID})
}

func GetMyTickets(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var tickets []models.Ticket
	config.DB.Where("user_id = ?", userID).Order("id desc").Find(&tickets)
	c.JSON(http.StatusOK, gin.H{"data": tickets})
}

func GetTicketDetails(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	var ticket models.Ticket

	if err := config.DB.Preload("Messages.User").Where("id = ? AND user_id = ?", id, userID).First(&ticket).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": ticket})
}

func ReplyTicket(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	var input struct {
		Message string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pesan wajib diisi"})
		return
	}

	var ticket models.Ticket
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&ticket).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}

	if ticket.Status == "closed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tiket sudah ditutup"})
		return
	}

	message := models.TicketMessage{
		TicketID: ticket.ID,
		UserID:   userID.(uint),
		Message:  input.Message,
	}
	config.DB.Create(&message)

	// Update status kembali ke open jika member membalas
	ticket.Status = "open"
	config.DB.Save(&ticket)

	c.JSON(http.StatusOK, gin.H{"message": "Pesan terkirim"})
}

// --- ADMIN SIDE ---

func GetAllTickets(c *gin.Context) {
	var tickets []models.Ticket
	config.DB.Preload("User").Order("id desc").Find(&tickets)
	c.JSON(http.StatusOK, gin.H{"data": tickets})
}

func GetAdminTicketDetails(c *gin.Context) {
	id := c.Param("id")
	var ticket models.Ticket
	if err := config.DB.Preload("Messages.User").Preload("User").First(&ticket, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ticket})
}

func AdminReplyTicket(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	var input struct {
		Message string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pesan wajib diisi"})
		return
	}

	var ticket models.Ticket
	if err := config.DB.First(&ticket, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}

	message := models.TicketMessage{
		TicketID: ticket.ID,
		UserID:   userID.(uint),
		Message:  input.Message,
	}
	config.DB.Create(&message)

	ticket.Status = "answered"
	config.DB.Save(&ticket)

	c.JSON(http.StatusOK, gin.H{"message": "Balasan terkirim"})
}

func CloseTicket(c *gin.Context) {
	id := c.Param("id")
	config.DB.Model(&models.Ticket{}).Where("id = ?", id).Update("status", "closed")
	c.JSON(http.StatusOK, gin.H{"message": "Tiket ditutup"})
}
