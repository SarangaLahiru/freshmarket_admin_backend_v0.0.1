package handlers

import (
	"net/http"
	"strconv"

	"freshmarket-backend/internal/app/services"
	"freshmarket-backend/internal/domain/entities"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProductHandler struct {
	productService  *services.ProductService
	categoryService *services.CategoryService
}

type CreateProductRequest struct {
	Name          string   `json:"name" binding:"required"`
	Description   *string  `json:"description"`
	Price         float64  `json:"price" binding:"required,min=0"`
	OriginalPrice *float64 `json:"original_price"`
	CategoryID    string   `json:"category_id" binding:"required"`
	Image         *string  `json:"image"`
	Unit          string   `json:"unit" binding:"required"`
	StockCount    int64    `json:"stock_count"`
	IsFeatured    *bool    `json:"is_featured"`
	IsOnSale      *bool    `json:"is_on_sale"`
}

type UpdateProductRequest struct {
	Name          *string  `json:"name"`
	Description   *string  `json:"description"`
	Price         *float64 `json:"price"`
	OriginalPrice *float64 `json:"original_price"`
	CategoryID    *string  `json:"category_id"`
	Image         *string  `json:"image"`
	Unit          *string  `json:"unit"`
	StockCount    *int64   `json:"stock_count"`
	IsFeatured    *bool    `json:"is_featured"`
	IsOnSale      *bool    `json:"is_on_sale"`
	IsActive      *bool    `json:"is_active"`
}

func NewProductHandler(productService *services.ProductService, categoryService *services.CategoryService) *ProductHandler {
	return &ProductHandler{
		productService:  productService,
		categoryService: categoryService,
	}
}

func (h *ProductHandler) GetProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	categoryID := c.Query("category")
	search := c.Query("search")

	orgID, _ := c.Get("tenant_id")

	products, total, err := h.productService.GetAll(orgID.(string), page, limit, categoryID, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	pages := (int(total) + limit - 1) / limit

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"total":    total,
		"pages":    pages,
		"page":     page,
		"limit":    limit,
	})
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")
	orgID, _ := c.Get("tenant_id")

	product, err := h.productService.GetByID(id, orgID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var request CreateProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgID, _ := c.Get("tenant_id")

	// Verify category exists
	_, err := h.categoryService.GetByID(request.CategoryID, orgID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category"})
		return
	}

	product := &entities.Product{
		ID:             uuid.New().String(),
		OrganizationID: orgID.(string),
		Name:           request.Name,
		Description:    request.Description,
		Price:          request.Price,
		OriginalPrice:  request.OriginalPrice,
		CategoryID:     request.CategoryID,
		Image:          request.Image,
		Unit:           request.Unit,
		StockCount:     request.StockCount,
		Rating:         0,
		ReviewCount:    0,
		IsFeatured:     request.IsFeatured != nil && *request.IsFeatured,
		IsOnSale:       request.IsOnSale != nil && *request.IsOnSale,
		InStock:        request.StockCount > 0,
		IsActive:       true,
	}

	if err := h.productService.Create(product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var request UpdateProductRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgID, _ := c.Get("tenant_id")

	// Get existing product
	product, err := h.productService.GetByID(id, orgID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// Update fields
	if request.Name != nil {
		product.Name = *request.Name
	}
	if request.Description != nil {
		product.Description = request.Description
	}
	if request.Price != nil {
		product.Price = *request.Price
	}
	if request.OriginalPrice != nil {
		product.OriginalPrice = request.OriginalPrice
	}
	if request.CategoryID != nil {
		// Verify category exists
		_, err := h.categoryService.GetByID(*request.CategoryID, orgID.(string))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category"})
			return
		}
		product.CategoryID = *request.CategoryID
	}
	if request.Image != nil {
		product.Image = request.Image
	}
	if request.Unit != nil {
		product.Unit = *request.Unit
	}
	if request.StockCount != nil {
		product.StockCount = *request.StockCount
	}
	if request.IsFeatured != nil {
		product.IsFeatured = *request.IsFeatured
	}
	if request.IsOnSale != nil {
		product.IsOnSale = *request.IsOnSale
	}
	if request.IsActive != nil {
		product.IsActive = *request.IsActive
	}

	if err := h.productService.Update(product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	orgID, _ := c.Get("tenant_id")

	if err := h.productService.Delete(id, orgID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

func (h *ProductHandler) GetFeaturedProducts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	orgID, _ := c.Get("tenant_id")

	products, err := h.productService.GetFeatured(orgID.(string), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"products": products})
}
