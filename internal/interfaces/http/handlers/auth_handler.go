package handlers

import (
	"net/http"

	"freshmarket-backend/internal/app/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}
func (h *AuthHandler) Login(c *gin.Context) {
	var request services.LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Try to read tenant_id if middleware set it
	var orgID string
	if tenantIDVal, exists := c.Get("tenant_id"); exists {
		switch v := tenantIDVal.(type) {
		case uuid.UUID:
			orgID = v.String()
		case string:
			orgID = v
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant_id type"})
			return
		}
	}

	// Pass orgID along (can be empty)
	resp, err := h.authService.Login(request, orgID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// optional: echo tenant slug for the client
	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := anyToString(c, "user_id")
	orgID := anyToString(c, "organization_id")
	role := anyToString(c, "role")
	perms, _ := c.Get("permissions")

	c.JSON(http.StatusOK, gin.H{
		"user_id":         userID,
		"organization_id": orgID,
		"role":            role,
		"permissions":     perms,
	})
}

// helper: normalize uuid.UUID or string to string
func anyToString(c *gin.Context, key string) string {
	if v, ok := c.Get(key); ok {
		switch t := v.(type) {
		case uuid.UUID:
			return t.String()
		case string:
			return t
		}
	}
	return ""
}
