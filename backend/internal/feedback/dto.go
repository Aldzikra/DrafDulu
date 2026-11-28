package feedback

// ValidationError menandai input request yang tidak valid.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// FeedbackRequest adalah body POST /api/feedback.
type FeedbackRequest struct {
	DraftID string `json:"draft_id"`
	Rating  int    `json:"rating"`
	Copied  bool   `json:"copied"`
}

// Validate memeriksa request feedback dan mengembalikan error jika tidak valid.
func (r FeedbackRequest) Validate() error {
	if r.DraftID == "" {
		return &ValidationError{Field: "draft_id", Message: "draft_id wajib diisi"}
	}
	if r.Rating != 1 && r.Rating != -1 {
		return &ValidationError{Field: "rating", Message: "rating harus 1 (setuju) atau -1 (tidak setuju)"}
	}
	return nil
}

// FeedbackResponse adalah respons JSON setelah rating disimpan.
type FeedbackResponse struct {
	ID      int64  `json:"id"`
	DraftID string `json:"draft_id"`
	Rating  string `json:"rating"`
	Message string `json:"message"`
}