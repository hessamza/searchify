package http

import "github.com/gin-gonic/gin"

// ProductHandler defines the interface for HTTP handlers
type ProductHandler interface {
	RegisterRoutes(rg *gin.RouterGroup)
}
