package handlers

import (
	"net/http"
	"time"

	"freshmarket-backend/internal/app/services"
	"freshmarket-backend/internal/domain/entities"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OfferHandler struct {
	offerService *services.OfferService
}

type CreateOfferRequest struct {
	Type        string    `json:"type" binding:"required,oneof=percentage fixed_amount buy_one_get_one flash_sale bundle"`
	Title       string    `json:"title" binding:"required"`
	Description *string   `json:"description"`
	Value       float64   `json:"value" binding:"required,min=0"`
	ValidUntil  time.Time `json:"valid_until" binding:"required"`
	UsageLimit  *int64    `json:"usage_limit"`
	MinPurchase *float64  `json:"min_purchase"`
	MaxDiscount *float64  `json:"max_discount"`
}

type UpdateOfferRequest struct {
	Type        *string    `json:"type"`
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Value       *float64   `json:"value"`
	ValidUntil  *time.Time `json:"valid_until"`
	UsageLimit  *int64     `json:"usage_limit"`
	MinPurchase *float64   `json:"min_purchase"`
	MaxDiscount *float64   `json:"max_discount"`
	IsActive    *bool      `json:"is_active"`
}

func NewOfferHandler(offerService *services.OfferService) *OfferHandler {
	return &OfferHandler{offerService: offerService}
}

func (h *OfferHandler) GetOffers(c *gin.Context) {
	orgID, _ := c.Get("tenant_id")

	offers, err := h.offerService.GetAll(orgID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, offers)
}

func (h *OfferHandler) GetOffer(c *gin.Context) {
	id := c.Param("id")
	orgID, _ := c.Get("tenant_id")

	offer, err := h.offerService.GetByID(id, orgID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Offer not found"})
		return
	}

	c.JSON(http.StatusOK, offer)
}

func (h *OfferHandler) CreateOffer(c *gin.Context) {
	var request CreateOfferRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgID, _ := c.Get("tenant_id")

	offer := &entities.Offer{
		ID:             uuid.New().String(),
		OrganizationID: orgID.(string),
		Type:           request.Type,
		Title:          request.Title,
		Description:    request.Description,
		Value:          request.Value,
		ValidUntil:     request.ValidUntil,
		UsageLimit:     request.UsageLimit,
		UsedCount:      0,
		IsActive:       true,
		MinPurchase:    request.MinPurchase,
		MaxDiscount:    request.MaxDiscount,
	}

	if err := h.offerService.Create(offer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, offer)
}

func (h *OfferHandler) UpdateOffer(c *gin.Context) {
	id := c.Param("id")
	var request UpdateOfferRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgID, _ := c.Get("tenant_id")

	// Get existing offer
	offer, err := h.offerService.GetByID(id, orgID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Offer not found"})
		return
	}

	// Update fields
	if request.Type != nil {
		offer.Type = *request.Type
	}
	if request.Title != nil {
		offer.Title = *request.Title
	}
	if request.Description != nil {
		offer.Description = request.Description
	}
	if request.Value != nil {
		offer.Value = *request.Value
	}
	if request.ValidUntil != nil {
		offer.ValidUntil = *request.ValidUntil
	}
	if request.UsageLimit != nil {
		offer.UsageLimit = request.UsageLimit
	}
	if request.MinPurchase != nil {
		offer.MinPurchase = request.MinPurchase
	}
	if request.MaxDiscount != nil {
		offer.MaxDiscount = request.MaxDiscount
	}
	if request.IsActive != nil {
		offer.IsActive = *request.IsActive
	}

	if err := h.offerService.Update(offer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, offer)
}

func (h *OfferHandler) DeleteOffer(c *gin.Context) {
	id := c.Param("id")
	orgID, _ := c.Get("tenant_id")

	if err := h.offerService.Delete(id, orgID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Offer deleted successfully"})
}

func (h *OfferHandler) GetActiveOffers(c *gin.Context) {
	orgID, _ := c.Get("tenant_id")

	offers, err := h.offerService.GetActive(orgID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, offers)
}