package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details any    `json:"details,omitempty"`
}

type SuccessResponse struct {
	Data any `json:"data,omitempty"`
}

func JSON(c *gin.Context, status int, data any) {
	if data == nil {
		c.Status(status)
		return
	}

	c.JSON(status, data)
}

func Success(c *gin.Context, data any) {
	JSON(c, http.StatusOK, data)
}

func Created(c *gin.Context, data any) {
	JSON(c, http.StatusCreated, data)
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func BadRequest(c *gin.Context, message string) {
	JSON(c, http.StatusBadRequest, ErrorResponse{
		Error: message,
		Code:  "BAD_REQUEST",
	})
}

func Unauthorized(c *gin.Context, message string) {
	JSON(c, http.StatusUnauthorized, ErrorResponse{
		Error: message,
		Code:  "UNAUTHORIZED",
	})
}

func NotFound(c *gin.Context, message string) {
	JSON(c, http.StatusNotFound, ErrorResponse{
		Error: message,
		Code:  "NOT_FOUND",
	})
}

func InternalError(c *gin.Context, message string) {
	JSON(c, http.StatusInternalServerError, ErrorResponse{
		Error: message,
		Code:  "INTERNAL_ERROR",
	})
}

func ValidationError(c *gin.Context, details any) {
	JSON(c, http.StatusBadRequest, ErrorResponse{
		Error:   "validation failed",
		Code:    "VALIDATION_ERROR",
		Details: details,
	})
}
