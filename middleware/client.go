package middleware

import (
	"net/http"

	"github.com/hoangviet99/vp-management-be/services/databaseService"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ClientMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		// get client from header "X-Client-UUID"
		clientUUID := c.GetHeader("X-Client-UUID")
		if clientUUID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "client uuid is required"})
			c.Abort()
			return
		}

		// check if client_uuid is valid
		if _, err := uuid.Parse(clientUUID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client uuid"})
			c.Abort()
			return
		}

		c.Set("client_uuid", clientUUID)

		// set client for request
		c.Request = c.Request.WithContext(databaseService.SetClientUUID(c.Request.Context(), clientUUID))
		c.Next()
	}
}
