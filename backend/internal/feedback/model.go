package feedback

import "time"

// Feedback adalah data rating yang disimpan di Postgres.
type Feedback struct {
	ID        int64     `json:"id" db:"id"`
	DraftID   string    `json:"draft_id" db:"draft_id"`
	Rating    int       `json:"rating" db:"rating"`
	Copied    bool      `json:"copied" db:"copied"`
	InputText string    `json:"input_text" db:"input_text"`
	OutputText string    `json:"output_text" db:"output_text"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}