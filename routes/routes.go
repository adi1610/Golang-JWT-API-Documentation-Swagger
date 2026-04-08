package routes

import (
	"golang-api/controllers"
	"golang-api/middleware"
	_ "golang-api/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func RegisterRoutes(router *gin.Engine) {
	// Swagger Dokumentasi URI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Publik routes
	router.POST("/api/register", controllers.Register)
	router.POST("/api/login", controllers.Login)

	// Protected routes
	apiRoutes := router.Group("/api")
	apiRoutes.Use(middleware.RequireAuth)
	{
		// Akses profil auth
		apiRoutes.GET("/profile", func(c *gin.Context) {
			user, _ := c.Get("user")
			c.JSON(200, gin.H{
				"message": "Welcome to your profile",
				"user":    user,
			})
		})

		// Logika CRUD untuk Produk (Semua wajib login sesuai permintaan)
		apiRoutes.GET("/products", controllers.GetProducts)
		apiRoutes.GET("/products/:id", controllers.GetProductByID)
		apiRoutes.POST("/products", controllers.CreateProduct)
		apiRoutes.PUT("/products/:id", controllers.UpdateProduct)
		apiRoutes.DELETE("/products/:id", controllers.DeleteProduct)
	}
}
