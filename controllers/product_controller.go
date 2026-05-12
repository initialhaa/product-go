package controllers

import (
	"net/http"
	"product-management-mysql/config"
	"product-management-mysql/models"

	"github.com/gin-gonic/gin"
)

// CreateProduct
func CreateProduct(c *gin.Context) {
	var request models.CreateProductRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"details": err.Error(),
		})
		return
	}

	product := models.Product{
		Name:  request.Name,
		Price: request.Price,
		Stock: request.Stock,
	}

	result := config.DB.Create(&product)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create product",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Product created successfully",
		"data":    product,
	})
}

// GetAllProducts
func GetAllProducts(c *gin.Context) {
	var products []models.Product

	result := config.DB.Find(&products)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch products",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  products,
		"count": len(products),
	})
}

// GetProductByID
func GetProductByID(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	result := config.DB.First(&product, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Product not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": product,
	})
}

// UpdateProduct
func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	result := config.DB.First(&product, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Product not found",
		})
		return
	}

	var request models.UpdateProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request",
		})
		return
	}

	if request.Name != "" {
		product.Name = request.Name
	}
	if request.Price > 0 {
		product.Price = request.Price
	}
	if request.Stock >= 0 {
		product.Stock = request.Stock
	}

	config.DB.Save(&product)

	c.JSON(http.StatusOK, gin.H{
		"message": "Product updated successfully",
		"data":    product,
	})
}

// UpdateStock
func UpdateStock(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	result := config.DB.First(&product, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Product not found",
		})
		return
	}

	var request models.UpdateStockRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request",
		})
		return
	}

	product.Stock = request.Stock
	config.DB.Save(&product)

	c.JSON(http.StatusOK, gin.H{
		"message": "Stock updated successfully",
		"data":    product,
	})
}

// DeleteProduct
func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	result := config.DB.First(&product, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Product not found",
		})
		return
	}

	config.DB.Delete(&product)

	c.JSON(http.StatusOK, gin.H{
		"message": "Product deleted successfully",
	})
}
