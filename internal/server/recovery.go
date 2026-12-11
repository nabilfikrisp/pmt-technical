package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		if c.FullPath() != HealthPath {
			logger.ErrorContext(c.Request.Context(), "http_panic",
				"request_id", c.Writer.Header().Get(requestIDHeader),
				"route", c.FullPath(),
				"panic_type", fmt.Sprintf("%T", recovered),
				"stack", string(debug.Stack()),
			)
		}
		c.AbortWithStatus(http.StatusInternalServerError)
	})
}
