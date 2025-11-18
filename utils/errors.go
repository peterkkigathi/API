package utils

import (
	"github.com/gin-gonic/gin"
)

type ErrorCode string

const (
	ErrorCodeBadRequest           ErrorCode = "BAD_REQUEST"
	ErrorCodeAuthenticationNeeded ErrorCode = "AUTHENTICATION_REQUIRED"
	ErrorCodeForbidden            ErrorCode = "FORBIDDEN"
	ErrorCodeNotFound             ErrorCode = "NOT_FOUND"
	ErrorCodeConflict             ErrorCode = "CONFLICT"
	ErrorCodeValidation           ErrorCode = "VALIDATION_ERROR"
	ErrorCodeRateLimited          ErrorCode = "RATE_LIMITED"
	ErrorCodeServerError          ErrorCode = "SERVER_ERROR"
	ErrorCodeProPlanRequired      ErrorCode = "PRO_PLAN_REQUIRED"
)

// JSONError writes a standardized error response that is safe to show to end users.
// It preserves the traditional "error" field used by the current frontend, and also
// includes a machine-readable "code" and optional "details" and per-field errors.
func JSONError(
	c *gin.Context,
	status int,
	code ErrorCode,
	message string,
	details interface{},
	fields map[string]string,
) {
	payload := gin.H{
		"error": message,
		"code":  string(code),
	}
	if details != nil {
		payload["details"] = details
	}
	if len(fields) > 0 {
		payload["fields"] = fields
	}
	c.JSON(status, payload)
}
