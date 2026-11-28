// Package response menyediakan helper JSON yang seragam untuk API.
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Kode error yang dipakai lintas fitur.
const (
	CodeValidation   = "VALIDATION"
	CodeRateLimited  = "RATE_LIMITED"
	CodeBodyTooLarge = "BODY_TOO_LARGE"
	CodeUpstream     = "UPSTREAM"
)

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JSON menulis respons dengan status dan payload tertentu.
func JSON(c *gin.Context, status int, data any) {
	c.JSON(status, data)
}

// OK menulis respons 200 dengan payload.
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}

// Error menulis respons error dengan bentuk {"error":{"code","message"}}.
func Error(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorBody{
		Error: errorDetail{Code: code, Message: message},
	})
}
