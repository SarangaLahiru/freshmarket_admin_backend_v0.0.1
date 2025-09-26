package handlers

import (
	"net/http"

	"freshmarket-backend/internal/app/services"
	"freshmarket-backend/internal/domain/entities"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CategoryHandler struct {
	categoryService *services.CategoryService
}

type CreateCategoryRequest struct {
	Name  string  `json:"name" binding:"required"`
	Image *string `json:"image"`
}

type UpdateCategoryRequest struct {
	Name     *string `json:"name"`
	Image    *string `json:"image"`
	IsActive *bool   `json:"is_active"`
}

func NewCategoryHandler(categoryService *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

func (h *CategoryHandler) GetCategories(c *gin.Context) {
	orgID, _ := c.Get("tenant_id")

	categories, err := h.categoryService.GetAll(orgID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, categories)
}

func (h *CategoryHandler) GetCategory(c *gin.Context) {
	id := c.Param("id")
	orgID, _ := c.Get("tenant_id")

	category, err := h.categoryService.GetByID(id, orgID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	c.JSON(http.StatusOK, category)
}

func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var request CreateCategoryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgID, _ := c.Get("tenant_id")

	category := &entities.Category{
		ID:             uuid.New().String(),
		OrganizationID: orgID.(string),
		Name:           request.Name,
		Image:          request.Image,
		ProductCount:   0,
		IsActive:       true,
	}

	if err := h.categoryService.Create(category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, category)
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var request UpdateCategoryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgID, _ := c.Get("tenant_id")

	// Get existing category
	category, err := h.categoryService.GetByID(id, orgID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	// Update fields
	if request.Name != nil {
		category.Name = *request.Name
	}
	if request.Image != nil {
		category.Image = request.Image
	}
	if request.IsActive != nil {
		category.IsActive = *request.IsActive
	}

	if err := h.categoryService.Update(category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, category)
}

func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	id := c.Param("id")
	orgID, _ := c.Get("tenant_id")

	if err := h.categoryService.Delete(id, orgID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category deleted successfully"})
}