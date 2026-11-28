package auth

// Batas panjang mengikuti kolom tabel users.
type RegisterRequest struct {
	FullName string `json:"full_name" binding:"required,min=3,max=35"`
	Email    string `json:"email" binding:"required,email,max=50"`
	Jenjang  string `json:"jenjang" binding:"required"`
	Sekolah  string `json:"sekolah" binding:"max=60"`
	Password string `json:"password" binding:"required,max=72"` // bcrypt maks 72 byte
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
