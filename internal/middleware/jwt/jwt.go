package jwt

import (
	"net/http"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
	"github.com/EDDYCJY/go-gin-example/internal/service/auth"
)

const bearerPrefix = "Bearer "

// JWT is jwt middleware
func JWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		var code int
		var data interface{}

		code = errcode.SUCCESS
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			code = errcode.INVALID_PARAMS
		} else {
			token := strings.TrimSpace(strings.TrimPrefix(authHeader, bearerPrefix))
			if token == "" {
				code = errcode.INVALID_PARAMS
			} else {
				_, err := auth.ParseToken(token)
				if err != nil {
					if validationErr, ok := err.(*jwt.ValidationError); ok && validationErr.Errors == jwt.ValidationErrorExpired {
						code = errcode.ERROR_AUTH_CHECK_TOKEN_TIMEOUT
					} else {
						code = errcode.ERROR_AUTH_CHECK_TOKEN_FAIL
					}
				}
			}
		}

		if code != errcode.SUCCESS {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": code,
				"msg":  errcode.GetMsg(code),
				"data": data,
			})

			c.Abort()
			return
		}

		c.Next()
	}
}
