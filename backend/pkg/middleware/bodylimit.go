package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/pkg/response"
)

// DefaultMaxBodyBytes adalah batas ukuran body request (8 KB).
const DefaultMaxBodyBytes int64 = 8 << 10

// BodyLimit menolak request yang body-nya melebihi batas, termasuk body streaming.
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			response.Error(c, http.StatusRequestEntityTooLarge, response.CodeBodyTooLarge,
				"Ukuran permintaan terlalu besar.")
			return
		}

		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}

		c.Next()
	}
}
