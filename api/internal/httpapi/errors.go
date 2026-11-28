package httpapi

import "github.com/gin-gonic/gin"

// WriteError writes {"error":{"code","message"}} and aborts the request.
func WriteError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}
