package routes

import (
	"product-management-mysql/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		products := api.Group("/products")
		{
			products.POST("/", controllers.CreateProduct)
			products.GET("/", controllers.GetAllProducts)
			products.GET("/:id", controllers.GetProductByID)
			products.PUT("/:id", controllers.UpdateProduct)
			products.PATCH("/:id/stock", controllers.UpdateStock)
			products.DELETE("/:id", controllers.DeleteProduct)
		}
	}
}