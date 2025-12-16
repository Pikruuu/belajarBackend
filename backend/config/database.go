package config

import (
	"fmt"
	"go-auth-backend/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// Konfigurasi Username & Password MySQL Anda
	// Format: "username:password@tcp(host:port)/nama_database?charset=utf8mb4&parseTime=True&loc=Local"

	// Sesuaikan 'root', '', dan 'nama_database_anda' di bawah ini:
	dsn := "root:@tcp(127.0.0.1:3306)/voxsight?charset=utf8mb4&parseTime=True&loc=Local"

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Gagal koneksi ke database MySQL!")
	}

	// AutoMigrate akan otomatis membuat/mengupdate tabel
	// jika kolom password belum ada, perintah ini akan menambahkannya.
	database.AutoMigrate(&models.User{})

	DB = database
	fmt.Println("Database MySQL Connected!")
}