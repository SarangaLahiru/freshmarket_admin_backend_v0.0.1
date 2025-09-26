package middleware

import (
	"net/http"

	"freshmarket-backend/internal/domain/repositories"

	"github.com/gin-gonic/gin"
)

type TenantMiddleware struct {
	orgRepo repositories.OrganizationRepository
}

func NewTenantMiddleware(orgRepo repositories.OrganizationRepository) *TenantMiddleware {
	return &TenantMiddleware{orgRepo: orgRepo}
}

func (m *TenantMiddleware) ResolveTenant() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantSlug := c.GetHeader("X-Tenant-Id")
		if tenantSlug == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "X-Tenant-Id header required"})
			c.Abort()
			return
		}

		// Resolve organization by slug
		org, err := m.orgRepo.GetBySlug(tenantSlug)
		if err != nil {
			// Try by ID as fallback
			org, err = m.orgRepo.GetByID(tenantSlug)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "Organization not found"})
				c.Abort()
				return
			}
		}

		if !org.IsActive {
			c.JSON(http.StatusForbidden, gin.H{"error": "Organization is inactive"})
			c.Abort()
			return
		}

		// Set organization in context
		c.Set("tenant_id", org.ID.String())
		c.Set("tenant_slug", org.Slug)
		c.Set("organization", org)

		c.Next()
	}
}
