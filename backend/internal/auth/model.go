package auth

import "time"

type User struct {
	Id        string    `json:"id" db:"id"`
	FullName  string    `json:"full_name" db:"full_name"`
	Email     string    `json:"email" db:"email"`
	Password  string    `json:"password" db:"password"`
	Jenjang   string    `json:"jenjang" db:"jenjang"`
	Sekolah   string    `json:"sekolah" db:"sekolah"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
