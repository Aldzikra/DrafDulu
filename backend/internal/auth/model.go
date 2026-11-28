package auth

import "time"

type User struct {
	Id        string    `json:"id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` // hash bcrypt, jangan pernah dikirim ke klien
	Jenjang   string    `json:"jenjang"`
	Sekolah   string    `json:"sekolah"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Jenjang yang valid; harus sama dengan CHECK di migrations/0001_init.up.sql.
var Jenjangs = map[string]bool{
	"SMA / SMK / MA":    true,
	"Mahasiswa D3 / D4": true,
	"Mahasiswa S1":      true,
	"Pascasarjana":      true,
}
