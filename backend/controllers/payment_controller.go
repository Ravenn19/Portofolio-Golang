package controllers

import (
	"backend/database"
	"backend/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func CreatePayment(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	var input struct {
		OrderID uint   `json:"order_id"`
		Method  string `json:"method"`
	}

	if err := c.BindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input format"})
		return
	}

	// Verify order exists and belongs to user
	var order models.Order
	if err := database.DB.First(&order, input.OrderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	if order.UserID != user.(models.User).ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not your order"})
		return
	}

	if order.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order already processed"})
		return
	}

	// Create payment
	payment := models.Payment{
		OrderID:     order.ID,
		Amount:      order.TotalPrice,
		Method:      input.Method,
		Status:      "pending",
		PaymentDate: time.Now().Format("2006-01-02 15:04:05"),
	}

	if err := database.DB.Create(&payment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create payment"})
		return
	}

	// Simulate payment processing (in real app, this would connect to payment gateway)
	go func() {
		time.Sleep(5 * time.Second) // Simulate processing delay
		database.DB.Model(&payment).Update("status", "success")
		database.DB.Model(&order).Update("status", "paid")
	}()

	c.JSON(http.StatusCreated, gin.H{
		"message": "Payment initiated",
		"payment": payment,
	})
}