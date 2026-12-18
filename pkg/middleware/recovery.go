package middleware

import (
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/logger"
	"github.com/probus/absensi-probus-v2/pkg/response"
)

func Recovery(_ bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				reqID, _ := c.Get(HeaderXRequestID)
				reqIDStr, _ := reqID.(string)
				stack := string(debug.Stack())
				logger.Errorf("[Panic Recovered] req_id=%s method=%s path=%s error=%v\nStack trace:\n%s",
					reqIDStr, c.Request.Method, c.Request.URL.Path, err, stack)

				response.InternalError(c, "Internal Server Error", nil)
				c.Abort()
			}
		}()
		c.Next()
	}
}
