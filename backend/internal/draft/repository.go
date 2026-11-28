package draft

import "context"

// Repository menyimpan metadata draf. Teks pesan pengguna tidak disimpan.
type Repository interface {
	Save(ctx context.Context, draft Draft) error
}
