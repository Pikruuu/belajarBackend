package controllers

import (
	"go-auth-backend/config"
	"go-auth-backend/models"
	"go-auth-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var input models.RegisterInput

	// Validasi input JSON dari Vue
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal hash password"})
		return
	}

	// MAPPING PENTING:
	// Memindahkan data dari Input Form ke Model Database sesuai nama kolom gambar
	user := models.User{
		Username:       input.Name,  // Input "Name" masuk ke kolom "username"
		Gmail:          input.Email, // Input "Email" masuk ke kolom "gmail"
		NomorHandphone: input.Phone, // Input "Phone" masuk ke kolom "nomor_Handphone"
		Password:       hashedPassword,
	}

	// Simpan ke Database
	result := config.DB.Create(&user)
	if result.Error != nil {
		// Error biasanya karena duplikat gmail atau nomor hp
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email (Gmail) atau Nomor Handphone sudah terdaftar!"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Akun berhasil dibuat!", "data": user})
}

func Login(c *gin.Context) {
	var input models.LoginInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User

	// LOGIC QUERY KHUSUS:
	// Frontend mengirim "Identity" (bisa email atau hp).
	// Kita cek ke kolom 'gmail' ATAU kolom 'nomor_Handphone'
	// Perhatikan penggunaan nama kolom database di string query gorm "gmail = ?" bukan User.Gmail
	err := config.DB.Where("gmail = ? OR nomor_Handphone = ?", input.Identity, input.Identity).First(&user).Error

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email/Nomor HP tidak ditemukan!"})
		return
	}

	// Cek Password
	if !utils.CheckPasswordHash(input.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Password salah!"})
		return
	}

	// Generate Token JWT
	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login Berhasil",
		"token":   token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username, // Mengembalikan username sesuai tabel
			"gmail":    user.Gmail,
		},
	})
}
