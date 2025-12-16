package routes

import (
	"go-auth-backend/controllers" // Import controller untuk akses fungsi Register & Login

	"github.com/gin-contrib/cors" // Library CORS untuk izin akses dari Vue
	"github.com/gin-gonic/gin"
)

// SetupRouter inisialisasi semua jalur URL API
func SetupRouter() *gin.Engine {
	// 1. Buat router default dari Gin
	r := gin.Default()

	// 2. Pengaturan CORS (Cross-Origin Resource Sharing)
	// Wajib ada supaya Frontend (Vue) di port beda bisa akses Backend (Go)
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true // Mengizinkan semua domain (Bagus untuk Development)
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}

	// Terapkan middleware CORS ke router
	r.Use(cors.New(corsConfig))

	// 3. Grouping Route "/api"
	// Artinya semua link di bawah ini akan diawali dengan /api/...
	api := r.Group("/api")
	{
		// URL: http://localhost:8000/api/signup
		// Mengarah ke fungsi Register di controller
		api.POST("/signup", controllers.Register)

		// URL: http://localhost:8000/api/login
		// Mengarah ke fungsi Login di controller
		api.POST("/login", controllers.Login)
	}

	// 4. (Opsional) Cek status server jalan/tidak
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Server Go-Auth Berjalan Normal!",
		})
	})

	return r
}
