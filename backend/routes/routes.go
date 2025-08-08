package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"backend/controllers"
	"backend/middleware"
	"os"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// CORS Configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000"} // Sesuaikan dengan frontend Anda
	config.AllowCredentials = true
	r.Use(cors.New(config))

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-key" // Hanya untuk development
	}

	authController := controllers.NewAuthController(jwtSecret)

	// Public routes
	r.POST("/api/register", authController.Register)
	r.POST("/api/login", authController.Login)
	r.GET("/api/products/search", controllers.SearchProducts)
	r.GET("/api/products/:id", controllers.GetProductDetails)

	// Protected routes
	auth := r.Group("/api")
	auth.Use(middleware.AuthMiddleware(jwtSecret))
	{
		auth.GET("/dashboard", authController.Dashboard)
		auth.POST("/orders",controllers.CreateOrder)
		auth.GET("/orders", controllers.GetUserOrders)
		auth.POST("/payments", controllers.CreatePayment)
	}

	return r
}