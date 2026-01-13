package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/hoangviet99/vp-management-be/contexts"
)

func VerifyAuth(svCtx *contexts.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		//token := c.Request.Header.Get("X-TOKEN")

		c.Next()
	}
}
