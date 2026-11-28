package draft

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/pkg/response"
)

// Handler menanganai POST /api/draft.
type Handler struct {
	service Service
}

// NewHandler membuat handler draft.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Create menanganai POST /api/draft.
func (h *Handler) Create(c *gin.Context) {
	var req CreateDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeValidation, "Input tidak valid: "+err.Error())
		return
	}

	in, err := req.Validate()
	if err != nil {
		var ve *ValidationError
		if !errors.As(err, &ve) {
			response.Error(c, http.StatusBadRequest, response.CodeValidation, err.Error())
			return
		}
		response.Error(c, http.StatusBadRequest, response.CodeValidation, ve.Field+": "+ve.Message)
		return
	}

	draftRes, err := h.service.Create(c.Request.Context(), in)
	if err != nil {
		if errors.Is(err, ErrUnsupportedMode) {
			response.Error(c, http.StatusBadRequest, response.CodeValidation, err.Error())
			return
		}
		if errors.Is(err, ErrUpstream) {
			response.Error(c, http.StatusBadGateway, response.CodeUpstream, "LLM gagal. Coba lagi nanti.")
			return
		}
		response.Error(c, http.StatusInternalServerError, response.CodeUpstream, "Terjadi kesalahan sistem.")
		return
	}

	resp := NewCreateDraftResponse(draftRes)
	c.JSON(http.StatusOK, resp)
}