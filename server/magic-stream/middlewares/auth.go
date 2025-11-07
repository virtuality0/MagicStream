package middlewares

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/virtuality0/magic-stream/server/magic-stream/utils"
)

func ValidateToken(tokenString string) (*utils.SignedDetails, error) {
	claims := &utils.SignedDetails{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(utils.SecretKey), nil
	})

	if err != nil {
		return nil, err
	}

	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, err
	}

	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, err
	}

	return claims, nil
}

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := utils.GetAccessToken(c)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"errors": "Authorization token is required"})
			c.Abort()
			return
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"errors": "Authorization token is required"})
			c.Abort()
			return
		}

		claims, err := ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"errors": "Authorization token is required"})
			c.Abort()
			return
		}

		// used to set key value pairs to the context
		c.Set("userId", claims.UserId)
		c.Set("role", claims.Role)
		c.Next()
	}
}
