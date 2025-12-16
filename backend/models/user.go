package models

import "time"

// User merepresentasikan tabel di database Anda
type User struct {
	ID             uint      `gorm:"primaryKey;column:id" json:"id"`
	Username       string    `gorm:"column:username;type:varchar(20);not null" json:"username"`
	Gmail          string    `gorm:"column:gmail;type:varchar(99);not null;unique" json:"email"`
	NomorHandphone string    `gorm:"column:nomor_Handphone;type:varchar(15);not null;unique" json:"phone"`
	Password       string    `gorm:"column:password;not null" json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Menentukan nama tabel secara eksplisit agar tidak otomatis menjadi plural (users) jika diinginkan
// Jika nama tabel Anda di database adalah "user", ubah return menjadi "user"
func (User) TableName() string {
	return "users"
}

// ---------------------------------------------
// Struct Input (Data dari Form Vue JS Frontend)
// ---------------------------------------------

// Input dari Form Signup Vue
// Mapping:
// Vue "Nama" -> Backend Name -> DB Username
// Vue "Email" -> Backend Email -> DB Gmail
// Vue "No HP" -> Backend Phone -> DB nomor_Handphone
type RegisterInput struct {
	Name     string `json:"name" binding:"required,max=20"` // Max 20 sesuai db
	Email    string `json:"email" binding:"required,email,max=99"`
	Phone    string `json:"phone" binding:"required,max=15"`
	Password string `json:"password" binding:"required,min=8"`
}

// Input dari Form Login Vue
type LoginInput struct {
	Identity string `json:"identity" binding:"required"` // Bisa berisi Email atau No HP
	Password string `json:"password" binding:"required"`
}
