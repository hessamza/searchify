package gin

import (
	"context"
	"log"
	"net/http"
	"searchify/internal/application/product"
	"searchify/internal/application/product/dto"
	httpport "searchify/internal/ports/input/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// ProductHandler handles HTTP requests for products
type ProductHandler struct {
	indexProductUC     *product.IndexProductUseCase
	bulkIndexProductUC *product.BulkIndexProductUseCase
	searchProductUC    *product.SearchProductUseCase
	statsProductUC     *product.StatsProductUseCase

	run int32 // Atomic flag to prevent concurrent bulk operations
}

// NewProductHandler creates a new product HTTP handler
func NewProductHandler(
	indexProductUC *product.IndexProductUseCase,
	bulkIndexProductUC *product.BulkIndexProductUseCase,
	searchProductUC *product.SearchProductUseCase,
	statsProductUC *product.StatsProductUseCase,
) httpport.ProductHandler {
	return &ProductHandler{
		indexProductUC:     indexProductUC,
		bulkIndexProductUC: bulkIndexProductUC,
		searchProductUC:    searchProductUC,
		statsProductUC:     statsProductUC,
	}
}

// RegisterRoutes registers HTTP routes for products
func (h *ProductHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/products/bulk", h.triggerBulk)
	rg.POST("/products", h.indexProduct)
	rg.GET("/products/search", h.searchProducts)
	rg.GET("/products/stats", h.getStats)
}

// triggerBulk starts a bulk indexing job
func (h *ProductHandler) triggerBulk(c *gin.Context) {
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

			log.Println("Starting bulk index job...")
			if err := h.bulkIndexProductUC.Run(ctx); err != nil {
				log.Printf("Bulk index job failed: %v", err)
			} else {
				log.Println("Bulk index job completed successfully")
			}
		}()
	}()

	c.JSON(http.StatusAccepted, gin.H{"status": "started"})
}

func (h *ProductHandler) indexProduct(c *gin.Context) {
	var product dto.ProductEvent
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.indexProductUC.Execute(c.Request.Context(), product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "indexed"})
}

// searchProducts handles product search requests
func (h *ProductHandler) searchProducts(c *gin.Context) {
	// Get query parameters
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'q' is required"})
		return
	}

	// Log the search query for debugging
	log.Printf("Search query received: %s", query)

	// Parse pagination parameters
	from := 0
	size := 20 // Default page size

	if fromStr := c.Query("from"); fromStr != "" {
		if val, err := strconv.Atoi(fromStr); err == nil && val >= 0 {
			from = val
		}
	}

	if sizeStr := c.Query("size"); sizeStr != "" {
		if val, err := strconv.Atoi(sizeStr); err == nil && val > 0 && val <= 100 {
			size = val
		}
	}

	// Execute search
	results, err := h.searchProductUC.Execute(c.Request.Context(), query, from, size)
	if err != nil {
		log.Printf("Search error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Search completed: found %d results", results.Total)
	c.JSON(http.StatusOK, results)
}

// getStats returns statistics about the product index
func (h *ProductHandler) getStats(c *gin.Context) {
	stats, err := h.statsProductUC.Execute(c.Request.Context())
	if err != nil {
		log.Printf("Stats error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}
