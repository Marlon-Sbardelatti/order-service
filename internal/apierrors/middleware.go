package apierrors

import (
	"errors"

	"github.com/gin-gonic/gin"
)

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		err := c.Errors[0].Err
		var apiErr APIError
		if !errors.As(err, &apiErr) {
			apiErr = Internal().WithCause(err)
		}
		Write(c, apiErr)
	}
}
