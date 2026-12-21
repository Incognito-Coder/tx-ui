package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func DomainValidatorMiddleware(domain string) gin.HandlerFunc {
	domain = strings.TrimSuffix(strings.TrimPrefix(domain, "["), "]")
	return func(c *gin.Context) {
		host := c.Request.Host
		if parsedHost, _, err := net.SplitHostPort(host); err == nil {
			host = parsedHost
		}
		host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")

		if !strings.EqualFold(host, domain) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		c.Next()
	}
}
