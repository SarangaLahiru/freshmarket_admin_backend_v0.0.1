package handlers

import (
	"net/http"

	"freshmarket-backend/internal/app/services"
	"freshmarket-backend/internal/domain/entities"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BannerHandler struct {
	bannerService *services.BannerService
}

type CreateBannerRequest struct {
	Title       string  `json:"title" binding:"required"`
	Subtitle    *string `json:"subtitle"`
	Description *string `json:"description"`
	Image       string  `json:"image" binding:"required"`
	ImageAlt    *string `json:"image_alt"`
	Icon        *string `json:"icon"`
	SortOrder   *int64  `json:"sort_order"`
	LinkURL     *string `json:"link_url"`
}

type UpdateBannerRequest struct {
	Title       *string `json:"title"`
	Subtitle    *string `json:"subtitle"`
	Description *string `json:"description"`
	Image       *string `json:"image"`
	ImageAlt    *string `json:"image_alt"`
	Icon        *string `json:"icon"`
	SortOrder   *int64  `json:"sort_order"`
	LinkURL     *string `json:"link_url"`
	IsActive    *bool   `json:"is_active"`
}

func NewBannerHandler(bannerService *services.BannerService) *BannerHandler {
	return &BannerHandler{bannerService: bannerService}
}

func (h *BannerHandler) GetBanners(c *gin.Context) {
	orgID, _ := c.Get("tenant_id")

	banners, err := h.bannerService.GetAll(orgID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, banners)
}

func (h *BannerHandler) GetBanner(c *gin.Context) {
	id := c.Param("id")
	orgID, _ := c.Get("tenant_id")

	banner, err := h.bannerService.GetByID(id, orgID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Banner not found"})
		return
	}

	c.JSON(http.StatusOK, banner)
}

func (h *BannerHandler) CreateBanner(c *gin.Context) {
	var request CreateBannerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgID, _ := c.Get("tenant_id")

	sortOrder := int64(0)
	if request.SortOrder != nil {
		sortOrder = *request.SortOrder
	}

	banner := &entities.Banner{
		ID:             uuid.New().String(),
		OrganizationID: orgID.(string),
		Title:          request.Title,
		Subtitle:       request.Subtitle,
		Description:    request.Description,
		Image:          request.Image,
		ImageAlt:       request.ImageAlt,
		Icon:           request.Icon,
		IsActive:       true,
		SortOrder:      sortOrder,
		LinkURL:        request.LinkURL,
	}

	if err := h.bannerService.Create(banner); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, banner)
}

func (h *BannerHandler) UpdateBanner(c *gin.Context) {
	id := c.Param("id")
	var request UpdateBannerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgID, _ := c.Get("tenant_id")

	// Get existing banner
	banner, err := h.bannerService.GetByID(id, orgID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Banner not found"})
		return
	}

	// Update fields
	if request.Title != nil {
		banner.Title = *request.Title
	}
	if request.Subtitle != nil {
		banner.Subtitle = request.Subtitle
	}
	if request.Description != nil {
		banner.Description = request.Description
	}
	if request.Image != nil {
		banner.Image = *request.Image
	}
	if request.ImageAlt != nil {
		banner.ImageAlt = request.ImageAlt
	}
	if request.Icon != nil {
		banner.Icon = request.Icon
	}
	if request.SortOrder != nil {
		banner.SortOrder = *request.SortOrder
	}
	if request.LinkURL != nil {
		banner.LinkURL = request.LinkURL
	}
	if request.IsActive != nil {
		banner.IsActive = *request.IsActive
	}

	if err := h.bannerService.Update(banner); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, banner)
}

func (h *BannerHandler) DeleteBanner(c *gin.Context) {
	id := c.Param("id")
	orgID, _ := c.Get("tenant_id")

	if err := h.bannerService.Delete(id, orgID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Banner deleted successfully"})
}

func (h *BannerHandler) GetActiveBanners(c *gin.Context) {
	orgID, _ := c.Get("tenant_id")

	banners, err := h.bannerService.GetActive(orgID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, banners)
}