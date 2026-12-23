package repository

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func requireAdmin(adminKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key, ok := strings.CutPrefix(
			c.GetHeader("Authorization"),
			"Bearer ",
		)

		if !ok || adminKey == "" ||
			subtle.ConstantTimeCompare(
				[]byte(key),
				[]byte(adminKey),
			) != 1 {

			c.Header("WWW-Authenticate", "Bearer")

			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "unauthorized",
				},
			)
			return
		}

		c.Next()
	}
}
