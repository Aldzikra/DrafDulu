package feedback

import "github.com/gin-gonic/gin"

// RegisterRoutes mendaftar route POST /api/feedback ke router Gin.
func RegisterRoutes(r *gin.Engine, h *HandlerFeedback) {
	group := r.Group("/api/feedback")
	{
		group.POST("", h.Create)
	}
}