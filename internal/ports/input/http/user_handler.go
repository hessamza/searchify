package http

import "github.com/gin-gonic/gin"

// UserHandler defines the interface for HTTP handlers
type UserHandler interface {
	RegisterRoutes(rg *gin.RouterGroup)
}
