package controllers

import (
	"backend/database"
	"backend/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func SearchProducts(c *gin.Context) {
	query := c.Query("q")
	minPrice := c.Query("min_price")
	maxPrice := c.Query("max_price")

	var products []models.Product
	db := database.DB.Model(&models.Product{})

	if query != "" {
		db = db.Where("name LIKE ?", "%"+query+"%")
	}

	if minPrice != "" {
		min, err := strconv.ParseFloat(minPrice, 64)
		if err == nil {
			db = db.Where("price >= ?", min)
		}
	}

	if maxPrice != "" {
		max, err := strconv.ParseFloat(maxPrice, 64)
		if err == nil {
			db = db.Where("price <= ?", max)
		}
	}

	if err := db.Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search products"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"products": products})
}

func GetProductDetails(c *gin.Context) {
	id := c.Param("id")

	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}