package middleware

import (
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"strings"

	"apex-monitor/src/models/error"
	"apex-monitor/src/utils/config"
	"apex-monitor/src/utils/logger"
)

// AuthMiddleware is a middleware function that checks for authentication
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the configuration
		cfg, err := config.GetConfig()
		if err != nil {
			logger.LogError(err)
			error.HandleError(c, error.InternalServerError)
			return
		}

		// Get the authentication token from the request header
		authToken := c.GetHeader("Authorization")

		// Check if the authentication token is empty
		if strings.TrimSpace(authToken) == "" {
			error.HandleError(c, error.Unauthorized)
			return
		}

		// Verify the authentication token
		if !verifyAuthToken(authToken, cfg.Auth.SecretKey) {
			error.HandleError(c, error.Unauthorized)
			return
		}

		// Proceed to the next handler
		c.Next()
	}
}

// verifyAuthToken verifies the authentication token
func verifyAuthToken(authToken, secretKey string) bool {
	// Hash the authentication token
		hashedToken, err := hashToken(authToken)
	if err != nil {
		logger.LogError(err)
		return false
	}

	// Compare the hashed token with the secret key
	return bcrypt.CompareHashAndPassword([]byte(secretKey), []byte(hashedToken)) == nil
}

// hashToken hashes the authentication token using bcrypt
func hashToken(token string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(token), 14)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
