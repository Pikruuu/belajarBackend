package main

import (
	"go-auth-backend/config"
	"go-auth-backend/routes" // Pastikan import path ini benar sesuai nama module
)

func main() {
	config.ConnectDatabase()
	r := routes.SetupRouter()
	r.Run(":8000")
}
