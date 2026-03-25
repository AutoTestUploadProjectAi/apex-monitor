package middleware

import (
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

// ErrorHandlerMiddleware handles errors in the application
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ddefer func() {
			if err := recover(); err != nil {
				// Log the error
				log.Printf("Error: %v\n", err)

				// Return a JSON error response
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Internal Server Error",
					"message": "An unexpected error occurred",
				})
				// Abort the request to prevent further processing
				c.Abort()
			}
		}()
		// Call the next handler in the chain
		c.Next()
	}
}
