package middleware

import (
	"errors"
	"net/http"

	apphttp "github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/response"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader("X-Request-ID")
		if traceID == "" {
			traceID = uuid.NewString()
		}
		c.Set("traceId", traceID)
		c.Writer.Header().Set("X-Request-ID", traceID)

		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		err := c.Errors.Last().Err
		var appErr *domain.AppError
		if errors.As(err, &appErr) {
			status, title, typ := mapAppError(appErr.Kind)
			c.JSON(status, apphttp.ProblemDetails{
				Type:    typ,
				Title:   title,
				Status:  status,
				Detail:  appErr.Message,
				Errors:  appErr.Errors,
				TraceID: traceID,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, apphttp.ProblemDetails{
			Type:    "https://errors.policyhub/internal-server-error",
			Title:   "Internal Server Error",
			Status:  http.StatusInternalServerError,
			Detail:  "an unexpected error occurred",
			TraceID: traceID,
		})
	}
}

func mapAppError(kind domain.ErrorKind) (int, string, string) {
	switch kind {
	case domain.ErrorKindValidation:
		return http.StatusBadRequest, "Validation Failed", "https://errors.policyhub/validation"
	case domain.ErrorKindNotFound:
		return http.StatusNotFound, "Not Found", "https://errors.policyhub/not-found"
	case domain.ErrorKindConflict:
		return http.StatusConflict, "Conflict", "https://errors.policyhub/conflict"
	default:
		return http.StatusInternalServerError, "Internal Server Error", "https://errors.policyhub/internal-server-error"
	}
}
