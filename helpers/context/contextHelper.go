package contextHelper

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserContext struct {
	ID             uuid.UUID
	ClientId       uuid.UUID
	Username       string
	Name           string
	Email          string
	IsAdmin        bool
	PlaceIDs       []int64
	DestinationCDs []string
}

func GetUserFromContext(c *gin.Context) UserContext {
	userContext, exists := c.Get("user")
	if exists != true {
		return UserContext{}
	}
	user := userContext.(UserContext)
	return user
}

func GetIPAndUserAgent(c *gin.Context) (string, string, string, string) {
	// Get the real client IP from the "Cloudfront-Viewer-Address" header if available, else from RemoteAddr
	cloudfrontViewAddress := c.Request.Header.Get("Cloudfront-Viewer-Address")
	var ip string
	if cloudfrontViewAddress != "" {
		ip = cloudfrontViewAddress
	} else {
		// Fallback to RemoteAddr
		ip = c.Request.RemoteAddr
	}
	viewerCountry := c.Request.Header.Get("CloudFront-Viewer-Country")
	// Get the User-Agent header
	userAgent := c.Request.UserAgent()
	region := c.Request.Header.Get("Cloudfront-Viewer-Country-Region")

	return ip, userAgent, viewerCountry, region
}
