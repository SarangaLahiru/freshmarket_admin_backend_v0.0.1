package handlers

import (
	"net/http"

	"freshmarket-backend/internal/app/services"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	dashboardService *services.DashboardService
}

func NewDashboardHandler(dashboardService *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

func (h *DashboardHandler) GetStats(c *gin.Context) {
	orgID, _ := c.Get("tenant_id")

	stats, err := h.dashboardService.GetStats(orgID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *DashboardHandler) GetCustomerEngagement(c *gin.Context) {
	orgID, _ := c.Get("tenant_id")

	engagement, err := h.dashboardService.GetCustomerEngagement(orgID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, engagement)
}

func (h *DashboardHandler) GetProductAnalytics(c *gin.Context) {
	orgID, _ := c.Get("tenant_id")

	analytics, err := h.dashboardService.GetProductAnalytics(orgID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *DashboardHandler) GetCustomerAnalytics(c *gin.Context) {
	orgID, _ := c.Get("tenant_id")

	analytics, err := h.dashboardService.GetCustomerAnalytics(orgID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, analytics)
}