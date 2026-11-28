package auth

import "github.com/gin-gonic/gin"

// RegisterRoutes mendaftar POST /api/auth/register dan /api/auth/login.
func RegisterRoutes(r *gin.Engine, h *Handler) {
	group := r.Group("/api/auth")
	{
		group.POST("/register", h.Register)
		group.POST("/login", h.Login)
	}
}
