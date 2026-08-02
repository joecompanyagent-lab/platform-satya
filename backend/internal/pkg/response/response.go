package response

import (
	"time"

	"github.com/gin-gonic/gin"
)

type SuccessEnvelope struct {
	Code      string      `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp string      `json:"timestamp"`
}

type ErrorEnvelope struct {
	Code       string        `json:"code"`
	Message    string        `json:"message"`
	StatusCode int           `json:"status_code"`
	Timestamp  string        `json:"timestamp"`
	TraceID    string        `json:"trace_id,omitempty"`
	Details    []ErrorDetail `json:"details,omitempty"`
}

type ErrorDetail struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
}

func JSONSuccess(c *gin.Context, httpStatus int, code, message string, data interface{}) {
	c.JSON(httpStatus, SuccessEnvelope{
		Code:      code,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

func JSONError(c *gin.Context, httpStatus int, code, message string, details []ErrorDetail) {
	c.JSON(httpStatus, ErrorEnvelope{
		Code:       code,
		Message:    message,
		StatusCode: httpStatus,
		Timestamp:  time.Now().Format(time.RFC3339),
		TraceID:    c.GetString("trace_id"),
		Details:    details,
	})
}
