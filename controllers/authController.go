package controllers

import (
	"golang-api/config"
	"golang-api/models"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Name     string `json:"name" binding:"required" example:"Budi"`
	Email    string `json:"email" binding:"required,email" example:"budi@example.com"`
	Password string `json:"password" binding:"required,min=6" example:"rahasia123"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email" example:"budi@example.com"`
	Password string `json:"password" binding:"required" example:"rahasia123"`
}

// Register godoc
// @Summary Daftar Akun Baru
// @Description Menyimpan data user baru ke database beserta verifikasi hashing password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param body body RegisterInput true "Informasi Pendaftaran User"
// @Success 201 {object} map[string]interface{} "User terdaftar dengan sukses"
// @Failure 400 {object} map[string]interface{} "Format input salah"
// @Failure 409 {object} map[string]interface{} "Email sudah terdaftar"
// @Failure 500 {object} map[string]interface{} "Kesalahan server internal"
// @Router /api/register [post]
func Register(c *gin.Context) {
	var body RegisterInput

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Cek apakah email sudah terdaftar
	var existingUser models.User
	if err := config.DB.Where("email = ?", body.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		return
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Buat user
	user := models.User{
		Name:     body.Name,
		Email:    body.Email,
		Password: string(hash),
	}

	result := config.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully", "data": gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	}})
}

// Login godoc
// @Summary Autentikasi Login
// @Description Melakukan pengecekan email dan password untuk menerbitkan Token JWT
// @Tags Authentication
// @Accept json
// @Produce json
// @Param body body LoginInput true "Kredensial Login"
// @Success 200 {object} map[string]interface{} "Login sukses mengembalikan Bearer Token"
// @Failure 400 {object} map[string]interface{} "Format input salah"
// @Failure 401 {object} map[string]interface{} "Email atau password salah"
// @Failure 500 {object} map[string]interface{} "Gagal menerbitkan token"
// @Router /api/login [post]
func Login(c *gin.Context) {
	var body LoginInput

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Cari user berdasarkan email
	var user models.User
	config.DB.Where("email = ?", body.Email).First(&user)

	if user.ID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Bandingkan password ter-hash
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Generate JWT Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Minute * 10).Unix(), // Token berlaku 10 menit
	})

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default_secret"
	}

	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   tokenString,
	})
}
