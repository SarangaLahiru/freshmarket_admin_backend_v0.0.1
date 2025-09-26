package routes

import (
	"freshmarket-backend/internal/interfaces/http/handlers"
	"freshmarket-backend/internal/interfaces/http/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	productHandler *handlers.ProductHandler,
	categoryHandler *handlers.CategoryHandler,
	offerHandler *handlers.OfferHandler,
	bannerHandler *handlers.BannerHandler,
	dashboardHandler *handlers.DashboardHandler,
	authMiddleware *middleware.AuthMiddleware,
	tenantMiddleware *middleware.TenantMiddleware,
) {
	api := router.Group("/api")

	// Health
	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// -----------------------------
	// Auth (no tenant required)
	// -----------------------------
	api.POST("/auth/login", authHandler.Login)
	api.POST("/auth/logout", authHandler.Logout)

	// -----------------------------
	// Public (tenant required, no auth)
	// -----------------------------
	public := api.Group("")
	public.Use(tenantMiddleware.ResolveTenant())
	{
		// Products
		public.GET("/products", productHandler.GetProducts) // list
		public.GET("/products/featured", productHandler.GetFeaturedProducts)
		public.GET("/products/:id", productHandler.GetProduct)

		// Categories
		public.GET("/categories", categoryHandler.GetCategories)

		// Offers
		public.GET("/offers/active", offerHandler.GetActiveOffers)

		// Banners
		public.GET("/banners/active", bannerHandler.GetActiveBanners)
	}

	// -----------------------------
	// Protected (tenant + auth)
	// -----------------------------
	protected := api.Group("")
	protected.Use(tenantMiddleware.ResolveTenant(), authMiddleware.RequireAuth())
	{
		// Auth info
		protected.GET("/auth/me", authHandler.Me)

		// Dashboard (permissioned)
		dashboard := protected.Group("/dashboard")
		dashboard.Use(authMiddleware.RequirePermission("analytics:view"))
		{
			dashboard.GET("/stats", dashboardHandler.GetStats)
			dashboard.GET("/customer-engagement", dashboardHandler.GetCustomerEngagement)
			dashboard.GET("/product-analytics", dashboardHandler.GetProductAnalytics)
			dashboard.GET("/customer-analytics", dashboardHandler.GetCustomerAnalytics)
		}

		// Users (no trailing slash on collection)
		users := protected.Group("/users")
		{
			users.GET("", authMiddleware.RequirePermission("users:view"), userHandler.GetUsers) // list
			users.GET("/:id", authMiddleware.RequirePermission("users:view"), userHandler.GetUser)
			users.POST("", authMiddleware.RequirePermission("users:create"), userHandler.CreateUser)
			users.PUT("/:id", authMiddleware.RequirePermission("users:update"), userHandler.UpdateUser)
			users.DELETE("/:id", authMiddleware.RequirePermission("users:delete"), userHandler.DeleteUser)
		}

		// Products
		products := protected.Group("/products")
		{
			products.POST("", authMiddleware.RequirePermission("products:create"), productHandler.CreateProduct)
			products.PUT("/:id", authMiddleware.RequirePermission("products:update"), productHandler.UpdateProduct)
			products.DELETE("/:id", authMiddleware.RequirePermission("products:delete"), productHandler.DeleteProduct)
		}

		// Categories
		categories := protected.Group("/categories")
		{
			categories.GET("/:id", authMiddleware.RequirePermission("products:view"), categoryHandler.GetCategory)
			categories.POST("", authMiddleware.RequirePermission("products:create"), categoryHandler.CreateCategory)
			categories.PUT("/:id", authMiddleware.RequirePermission("products:update"), categoryHandler.UpdateCategory)
			categories.DELETE("/:id", authMiddleware.RequirePermission("products:delete"), categoryHandler.DeleteCategory)
		}

		// Offers
		offers := protected.Group("/offers")
		{
			offers.GET("", authMiddleware.RequirePermission("offers:view"), offerHandler.GetOffers) // list
			offers.GET("/:id", authMiddleware.RequirePermission("offers:view"), offerHandler.GetOffer)
			offers.POST("", authMiddleware.RequirePermission("offers:create"), offerHandler.CreateOffer)
			offers.PUT("/:id", authMiddleware.RequirePermission("offers:update"), offerHandler.UpdateOffer)
			offers.DELETE("/:id", authMiddleware.RequirePermission("offers:delete"), offerHandler.DeleteOffer)
		}

		// Banners
		banners := protected.Group("/banners")
		{
			banners.GET("", authMiddleware.RequirePermission("banners:view"), bannerHandler.GetBanners) // list
			banners.GET("/:id", authMiddleware.RequirePermission("banners:view"), bannerHandler.GetBanner)
			banners.POST("", authMiddleware.RequirePermission("banners:create"), bannerHandler.CreateBanner)
			banners.PUT("/:id", authMiddleware.RequirePermission("banners:update"), bannerHandler.UpdateBanner)
			banners.DELETE("/:id", authMiddleware.RequirePermission("banners:delete"), bannerHandler.DeleteBanner)
		}
	}
}
