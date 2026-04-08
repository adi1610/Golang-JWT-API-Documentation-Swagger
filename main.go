package main

import (
	"golang-api/config"
	"golang-api/models"
	"golang-api/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func init() {
	// Koneksi ke Database pada saat inisialisasi awal
	config.ConnectDB()

	// Menjalankan auto-migrasi untuk tabel yang ditentukan
	err := config.DB.AutoMigrate(&models.User{}, &models.Product{})
	if err != nil {
		log.Fatal("Failed to auto-migrate database. \n", err)
	}
	log.Println("Database migration completed")

	// SEEDING: Menambahkan 10 data Dummy produk apabila tabel kosong
	var count int64
	config.DB.Model(&models.Product{}).Count(&count)
	
	if count == 0 {
		log.Println("Seeding 10 dummy products into database...")
		
		dummyProducts := []models.Product{
			{Name: "Laptop ROG Zephyrus", Description: "Laptop gaming asus terbaru", Price: 25000000, Stock: 10},
			{Name: "MacBook Pro M3", Description: "Apple laptop super cepat", Price: 30000000, Stock: 5},
			{Name: "Logitech MX Master 3S", Description: "Mouse wireless produktivitas", Price: 1500000, Stock: 20},
			{Name: "Mechanical Keyboard Keychron K2", Description: "Keyboard brown switch tactile", Price: 1200000, Stock: 15},
			{Name: "Monitor Dell UltraSharp", Description: "Monitor 27 inch resolusi 4K", Price: 8500000, Stock: 8},
			{Name: "Headset Sony WH-1000XM5", Description: "Noise cancelling wireless headset", Price: 5000000, Stock: 12},
			{Name: "Webcam Logitech C920", Description: "Kamera Full HD untuk meeting online", Price: 1000000, Stock: 25},
			{Name: "Mousepad Rexus Kvlar", Description: "Mousepad besar untuk kebutuhan gaming", Price: 150000, Stock: 50},
			{Name: "Kabel HDMI UGREEN", Description: "Kabel HDMI braided 2 meter", Price: 85000, Stock: 100},
			{Name: "Flashdisk SanDisk 64GB", Description: "Flashdisk portabel USB 3.0", Price: 110000, Stock: 40},
		}

		if err := config.DB.Create(&dummyProducts).Error; err != nil {
			log.Println("Failed to seed dummy products \n", err)
		} else {
			log.Println("Seeding completed successfully")
		}
	}
}

// @title Golang API Documentation
// @version 1.0
// @description Ini merupakan auto-generated API Docs menggunakan Swagger untuk proyek RESTful Golang
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	router := gin.Default()

	// Registrasi Rute
	routes.RegisterRoutes(router)

	// Tentukan Port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server is starting on port %s...", port)
	err := router.Run(":" + port)
	if err != nil {
		log.Fatal("Failed to run server: ", err)
	}
}
