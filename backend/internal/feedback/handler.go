package feedback

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/pkg/response"
)

// HandlerFeedback menanganai POST /api/feedback.
type HandlerFeedback struct {
	repo FeedbackRepository
}

// NewHandlerFeedback membuat handler feedback.
func NewHandlerFeedback(repo FeedbackRepository) *HandlerFeedback {
	return &HandlerFeedback{repo: repo}
}

// NewHandler membuat handler feedback.
func NewHandler(repo FeedbackRepository) *HandlerFeedback {
	return &HandlerFeedback{repo: repo}
}

// Save menyimpan feedback ke repository.
func (h *HandlerFeedback) Save(ctx context.Context, f Feedback) error {
	return h.repo.Save(ctx, f)
}

// Create menangani request rating dan menyimpan ke database.
func (h *HandlerFeedback) Create(c *gin.Context) {
	var req FeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidation, "Input tidak valid: "+err.Error())
		return
	}

	if err := req.Validate(); err != nil {
		var ve *ValidationError
		if !errors.As(err, &ve) {
			response.Error(c, http.StatusBadRequest, response.CodeValidation, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, ve.Field, ve.Message)
		return
	}

	if err := h.Save(c.Request.Context(), Feedback{
		DraftID:    req.DraftID,
		Rating:    req.Rating,
		Copied:    req.Copied,
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeUpstream, "Gagal menyimpan rating")
		return
	}

	resp := FeedbackResponse{
		ID:       1,
		DraftID:  req.DraftID,
		Rating:   RatingName(req.Rating),
		Message:  "Terima kasih atas feedbackmu!",
	}
	c.JSON(http.StatusOK, resp)
}

// RatingName mengubah nilai rating menjadi string.
func RatingName(r int) string {
	if r == 1 {
		return "👍 setuju"
	}
	return "👎 tidak setuju"
}

// NewService membuat service feedback.
func NewService(repo FeedbackRepository) *HandlerFeedback {
	return &HandlerFeedback{repo: repo}
}
