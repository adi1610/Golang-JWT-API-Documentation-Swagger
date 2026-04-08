package controllers

import (
	"golang-api/config"
	"golang-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProductInput struct {
	Name        string  `json:"name" binding:"required" example:"Mouse Gaming"`
	Description string  `json:"description" example:"Mouse berkualitas tinggi"`
	Price       float64 `json:"price" binding:"required" example:"150000"`
	Stock       int     `json:"stock" example:"10"`
}

type ProductUpdateInput struct {
	Name        string  `json:"name" example:"Mouse Gaming Pro"`
	Description string  `json:"description" example:"Mouse wireless bluetooth"`
	Price       float64 `json:"price" example:"250000"`
	Stock       int     `json:"stock" example:"8"`
}

// GetProducts godoc
// @Summary Mengambil Daftar Produk
// @Description Mengambil semua baris data dari tabel produk (diwajibkan menggunakan Token JWT)
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{} "Tidak terautentikasi (Token invalid/hilang)"
// @Failure 500 {object} map[string]interface{} "Kesalahan server internal"
// @Router /api/products [get]
func GetProducts(c *gin.Context) {
	var products []models.Product
	if err := config.DB.Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": products})
}

// GetProductByID godoc
// @Summary Mengambil Satu Produk
// @Description Mengambil spesifik data produk berdasarkan Parameter ID yang dilempar
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID Produk"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{} "Tidak terautentikasi"
// @Failure 404 {object} map[string]interface{} "Produk tidak ditemukan"
// @Router /api/products/{id} [get]
func GetProductByID(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": product})
}

// CreateProduct godoc
// @Summary Membuat Produk Baru
// @Description Memasukkan satu baris entri data yang dikirimkan melalui payload HTTP Body menunju ke tabel Products
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body ProductInput true "Detail Data Produk Baru"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{} "Isian tidak rapi atau ditolak validator"
// @Failure 401 {object} map[string]interface{} "Tidak terautentikasi"
// @Failure 500 {object} map[string]interface{} "Kesalahan server internal"
// @Router /api/products [post]
func CreateProduct(c *gin.Context) {
	var body ProductInput

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
		return
	}

	product := models.Product{
		Name:        body.Name,
		Description: body.Description,
		Price:       body.Price,
		Stock:       body.Stock,
	}

	if err := config.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Product created successfully", "data": product})
}

// UpdateProduct godoc
// @Summary Update Data Produk
// @Description Mengubah secara paksa field tertentu atau secara penuh pada sebuah Produk
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID Produk yang ingin diubah"
// @Param body body ProductUpdateInput true "Nilai property pengganti"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{} "Format JSON melanggar aturan"
// @Failure 401 {object} map[string]interface{} "Tidak terautentikasi"
// @Failure 404 {object} map[string]interface{} "Produk tidak ditemukan"
// @Router /api/products/{id} [put]
func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	var body ProductUpdateInput

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
		return
	}

	config.DB.Model(&product).Updates(models.Product{
		Name:        body.Name,
		Description: body.Description,
		Price:       body.Price,
		Stock:       body.Stock,
	})

	c.JSON(http.StatusOK, gin.H{"message": "Product updated successfully", "data": product})
}

// DeleteProduct godoc
// @Summary Menghapus Produk
// @Description Memusnahkan (Soft Delete) data barang dari tabel berdasarkan Parameter ID
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID Produk yang dicari"
// @Success 200 {object} map[string]interface{} "Perintah hapus berhasil tereksekusi"
// @Failure 401 {object} map[string]interface{} "Tidak terautentikasi"
// @Failure 404 {object} map[string]interface{} "Pencarian ID buntu (Barang tidak ditemukan)"
// @Failure 500 {object} map[string]interface{} "Kesalahan pada sisi mesin database"
// @Router /api/products/{id} [delete]
func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	if err := config.DB.Delete(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete product"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}
