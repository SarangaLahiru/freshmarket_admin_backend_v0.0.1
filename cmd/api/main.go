package main

import (
	"log"
	"net/http"
	"os"

	"freshmarket-backend/internal/app/services"
	"freshmarket-backend/internal/infrastructure/db"
	"freshmarket-backend/internal/infrastructure/repositories"
	"freshmarket-backend/internal/interfaces/http/handlers"
	"freshmarket-backend/internal/interfaces/http/middleware"
	"freshmarket-backend/internal/interfaces/http/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	// Initialize database
	database, err := db.Initialize()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Initialize repositories
	authRepo := repositories.NewAuthRepository(database)
	userRepo := repositories.NewUserRepository(database)
	orgRepo := repositories.NewOrganizationRepository(database)
	productRepo := repositories.NewProductRepository(database)
	categoryRepo := repositories.NewCategoryRepository(database)
	offerRepo := repositories.NewOfferRepository(database)
	bannerRepo := repositories.NewBannerRepository(database)
	dashboardRepo := repositories.NewDashboardRepository(database)

	// Initialize services
	authService := services.NewAuthService(authRepo, userRepo, orgRepo)
	userService := services.NewUserService(userRepo)
	productService := services.NewProductService(productRepo)
	categoryService := services.NewCategoryService(categoryRepo)
	offerService := services.NewOfferService(offerRepo)
	bannerService := services.NewBannerService(bannerRepo)
	dashboardService := services.NewDashboardService(dashboardRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	productHandler := handlers.NewProductHandler(productService, categoryService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	offerHandler := handlers.NewOfferHandler(offerService)
	bannerHandler := handlers.NewBannerHandler(bannerService)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)

	// Setup Gin router
	router := gin.Default()

	// CORS middleware
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{
		"http://localhost:3000",
		"http://localhost:3001",
		"http://localhost:5173",
		"http://localhost:4173",
	}
	config.AllowCredentials = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "X-Tenant-Id"}
	router.Use(cors.New(config))

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware()
	authMiddleware.SetAuthService(authService) // Set auth service for token validation
	tenantMiddleware := middleware.NewTenantMiddleware(orgRepo)

	// Setup routes
	routes.SetupRoutes(router, authHandler, userHandler, productHandler, categoryHandler, offerHandler, bannerHandler, dashboardHandler, authMiddleware, tenantMiddleware)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
