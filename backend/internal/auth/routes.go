package auth

import "github.com/gin-gonic/gin"

func AuthRoutes(r *gin.RouterGroup, h *Handler) {
	r.POST("/register", h.Register)
}
