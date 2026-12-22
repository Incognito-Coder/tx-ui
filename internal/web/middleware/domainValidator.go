package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func normalizeHost(host string) string {
	host = strings.TrimSpace(host)
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}
	return strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
}

func DomainValidatorMiddleware(domain string) gin.HandlerFunc {
	normalizedDomain := normalizeHost(domain)
	return func(c *gin.Context) {
		host := normalizeHost(c.Request.Host)

		if !strings.EqualFold(host, normalizedDomain) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		c.Next()
	}
}
