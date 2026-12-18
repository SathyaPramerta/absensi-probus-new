package middleware

import (
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/logger"
	"github.com/probus/absensi-probus-v2/pkg/response"
)

// IsIPAllowed checks whether clientIP matches any entry in allowedIPs (supports wildcards such as 192.168.192.*).
func IsIPAllowed(clientIP string, allowedIPs []string) bool {
	if clientIP == "::1" {
		for _, allowed := range allowedIPs {
			trimmed := strings.TrimSpace(allowed)
			if trimmed == "127.0.0.1" || trimmed == "::1" {
				return true
			}
		}
	}

	for _, allowed := range allowedIPs {
		patternStr := strings.TrimSpace(allowed)
		if patternStr == "" {
			continue
		}
		if strings.Contains(patternStr, "*") {
			escaped := regexp.QuoteMeta(patternStr)
			regexPattern := "^" + strings.ReplaceAll(escaped, `\*`, `.*`) + "$"
			if matched, err := regexp.MatchString(regexPattern, clientIP); err == nil && matched {
				return true
			}
		} else if clientIP == patternStr {
			return true
		}
	}

	return false
}

// IPFilter restricts endpoint access to whitelisted IPs when enabled.
func IPFilter(enabled bool, allowedIPs []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !enabled {
			c.Next()
			return
		}

		clientIP := c.ClientIP()
		if !IsIPAllowed(clientIP, allowedIPs) {
			logger.Errorf("[IPFilter] Access denied for IP %s on %s", clientIP, c.Request.URL.Path)
			response.Forbidden(c, "Akses ditolak: IP Anda tidak diizinkan mengakses endpoint ini.")
			c.Abort()
			return
		}

		c.Next()
	}
}
