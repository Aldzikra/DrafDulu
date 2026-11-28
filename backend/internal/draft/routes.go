package draft

import "github.com/gin-gonic/gin"

// RegisterRoutes mendaftar route POST /api/draft ke router Gin.
func RegisterRoutes(r *gin.Engine, h *Handler) {
	group := r.Group("/api/draft")
	{
		group.POST("", h.Create)
	}
}