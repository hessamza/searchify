package gin

import (
	"context"
	"log"
	"net/http"
	"searchify/internal/application/user"
	httpport "searchify/internal/ports/input/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// UserHandler handles HTTP requests for users
type UserHandler struct {
	indexUserUC     *user.IndexUserUseCase
	bulkIndexUserUC *user.BulkIndexUserUseCase

	run int32 // Atomic flag to prevent concurrent bulk operations
}

// NewUserHandler creates a new user HTTP handler
func NewUserHandler(
	indexUserUC *user.IndexUserUseCase,
	bulkIndexUserUC *user.BulkIndexUserUseCase,
) httpport.UserHandler {
	return &UserHandler{
		indexUserUC:     indexUserUC,
		bulkIndexUserUC: bulkIndexUserUC,
	}
}

// RegisterRoutes registers HTTP routes for users
func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/users/bulk", h.triggerBulk)
}

// triggerBulk starts a bulk indexing job for users
func (h *UserHandler) triggerBulk(c *gin.Context) {
	// Prevent concurrent bulk operations
	if !atomic.CompareAndSwapInt32(&h.run, 0, 1) {
		c.JSON(http.StatusConflict, gin.H{"status": "already_running"})
		return
	}

	defer func() {
		go func() {
			defer atomic.StoreInt32(&h.run, 0)

			// Panic recovery
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Bulk index job panicked: %v", r)
				}
			}()

			ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
			defer cancel()

			log.Println("Starting bulk index job for users...")
			if err := h.bulkIndexUserUC.Run(ctx); err != nil {
				log.Printf("Bulk index job failed: %v", err)
			} else {
				log.Println("Bulk index job completed successfully")
			}
		}()
	}()

	c.JSON(http.StatusAccepted, gin.H{"status": "started"})
}
