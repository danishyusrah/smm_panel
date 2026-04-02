package controllers

import (
	"net/http"
	"github.com/danishyusrah/smmpanel/config"
	"github.com/danishyusrah/smmpanel/models"
	"github.com/gin-gonic/gin"
)

func GetLatestNews(c *gin.Context) {
	var news []models.News
	config.DB.Order("id desc").Limit(5).Find(&news)
	c.JSON(http.StatusOK, gin.H{"data": news})
}

func CreateNews(c *gin.Context) {
	var input models.News
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
		return
	}
	config.DB.Create(&input)
	c.JSON(http.StatusCreated, gin.H{"message": "Berita berhasil diterbitkan"})
}

func DeleteNews(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.News{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Berita dihapus"})
}
