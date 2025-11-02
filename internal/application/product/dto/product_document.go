package dto

// ProductDocument represents a product document for search indexing
type ProductDocument struct {
	ID          string `json:"productId"`
	Name        string `json:"productName"`
	Description string `json:"description"`
}
