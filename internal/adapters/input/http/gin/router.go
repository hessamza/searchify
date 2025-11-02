package gin

import (
	"github.com/gin-gonic/gin"
)

// HandlerInterface is the interface for registering HTTP routes (generic for all handlers)
type HandlerInterface interface {
	RegisterRoutes(rg *gin.RouterGroup)
}

// BuildEngine creates and configures a Gin engine with registered handlers
func BuildEngine(handlers ...HandlerInterface) *gin.Engine {
	engine := gin.Default()

	api := engine.Group("/api/v1")
	for _, handler := range handlers {
		handler.RegisterRoutes(api)
	}

	return engine
}
