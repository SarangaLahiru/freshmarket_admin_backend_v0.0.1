package repositories

import (
	"freshmarket-backend/internal/domain/repositories"
	"time"

	"gorm.io/gorm"
)

type dashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) repositories.DashboardRepository {
	return &dashboardRepository{db: db}
}

func (r *dashboardRepository) GetStats(orgID string) (*repositories.DashboardStats, error) {
	var stats repositories.DashboardStats

	// Count products
	r.db.Table("products").Where("organization_id = ? AND deleted_at IS NULL", orgID).Count(&stats.TotalProducts)

	// Count users
	r.db.Table("users").Where("organization_id = ? AND deleted_at IS NULL", orgID).Count(&stats.TotalUsers)

	// For now, using dummy data for orders and revenue since we don't have order tables
	stats.TotalOrders = 8945
	stats.TotalRevenue = 125630.50
	stats.GrowthRate = 12.5

	// Count active offers
	r.db.Table("offers").Where("organization_id = ? AND is_active = ? AND valid_until > ? AND deleted_at IS NULL", orgID, true, time.Now()).Count(&stats.ActiveOffers)

	// Count active banners
	r.db.Table("banners").Where("organization_id = ? AND is_active = ? AND deleted_at IS NULL", orgID, true).Count(&stats.ActiveBanners)

	// Count low stock products (less than 50)
	r.db.Table("products").Where("organization_id = ? AND stock_count < ? AND deleted_at IS NULL", orgID, 50).Count(&stats.LowStockProducts)

	return &stats, nil
}

func (r *dashboardRepository) GetCustomerEngagement(orgID string) (*repositories.CustomerEngagement, error) {
	// For now, return dummy data since we don't have order/engagement tracking tables
	engagement := &repositories.CustomerEngagement{
		Daily: []repositories.EngagementData{
			{Name: "Mon", Value: 240},
			{Name: "Tue", Value: 320},
			{Name: "Wed", Value: 180},
			{Name: "Thu", Value: 420},
			{Name: "Fri", Value: 380},
			{Name: "Sat", Value: 520},
			{Name: "Sun", Value: 490},
		},
		Weekly: []repositories.EngagementData{
			{Name: "Week 1", Value: 2100},
			{Name: "Week 2", Value: 2400},
			{Name: "Week 3", Value: 1800},
			{Name: "Week 4", Value: 2800},
		},
		Monthly: []repositories.EngagementData{
			{Name: "Jan", Value: 8500},
			{Name: "Feb", Value: 9200},
			{Name: "Mar", Value: 7800},
			{Name: "Apr", Value: 10400},
			{Name: "May", Value: 9800},
			{Name: "Jun", Value: 11200},
		},
		Yearly: []repositories.EngagementData{
			{Name: "2021", Value: 85000},
			{Name: "2022", Value: 102000},
			{Name: "2023", Value: 118000},
			{Name: "2024", Value: 125000},
		},
	}

	return engagement, nil
}

func (r *dashboardRepository) GetProductAnalytics(orgID string) (*repositories.ProductAnalytics, error) {
	analytics := &repositories.ProductAnalytics{
		TopSellingProducts: []repositories.ProductAnalyticsItem{
			{ID: "1", Name: "Organic Bananas", Category: "Fruits", Sales: 856, Revenue: 4280},
			{ID: "2", Name: "Free-Range Eggs", Category: "Dairy", Sales: 742, Revenue: 3710},
			{ID: "3", Name: "Whole Wheat Bread", Category: "Bakery", Sales: 698, Revenue: 2792},
			{ID: "4", Name: "Greek Yogurt", Category: "Dairy", Sales: 634, Revenue: 3804},
			{ID: "5", Name: "Avocados", Category: "Fruits", Sales: 589, Revenue: 3534},
		},
		CategoryPerformance: []repositories.CategoryPerformance{
			{Category: "Fruits", Products: 156, Sales: 4820, Revenue: 28920},
			{Category: "Vegetables", Products: 203, Sales: 4156, Revenue: 22858},
			{Category: "Dairy", Products: 89, Sales: 3945, Revenue: 25967},
			{Category: "Bakery", Products: 67, Sales: 2834, Revenue: 17004},
			{Category: "Meat", Products: 78, Sales: 1956, Revenue: 29340},
		},
	}

	// Get real stock analysis from database
	var stockAnalysis []repositories.StockAnalysis
	r.db.Raw(`
		SELECT 
			name as product,
			stock_count as current_stock,
			50 as threshold,
			CASE 
				WHEN stock_count < 25 THEN 'critical'
				WHEN stock_count < 50 THEN 'low'
				WHEN stock_count < 100 THEN 'adequate'
				ELSE 'high'
			END as status
		FROM products 
		WHERE organization_id = ? AND deleted_at IS NULL
		ORDER BY stock_count ASC
		LIMIT 10
	`, orgID).Scan(&stockAnalysis)

	analytics.StockAnalysis = stockAnalysis

	return analytics, nil
}

func (r *dashboardRepository) GetCustomerAnalytics(orgID string) (*repositories.CustomerAnalytics, error) {
	analytics := &repositories.CustomerAnalytics{
		TopCustomers: []repositories.TopCustomer{
			{ID: "1", Name: "Sarah Johnson", Email: "sarah@email.com", TotalOrders: 45, TotalSpent: 2850.75, LastOrder: "2024-01-15"},
			{ID: "2", Name: "Mike Chen", Email: "mike@email.com", TotalOrders: 38, TotalSpent: 2345.20, LastOrder: "2024-01-14"},
			{ID: "3", Name: "Emily Davis", Email: "emily@email.com", TotalOrders: 42, TotalSpent: 2156.80, LastOrder: "2024-01-13"},
			{ID: "4", Name: "John Smith", Email: "john@email.com", TotalOrders: 33, TotalSpent: 1985.45, LastOrder: "2024-01-12"},
			{ID: "5", Name: "Lisa Brown", Email: "lisa@email.com", TotalOrders: 29, TotalSpent: 1834.90, LastOrder: "2024-01-11"},
		},
		CustomerGrowth: []repositories.EngagementData{
			{Name: "Jan", Value: 1200},
			{Name: "Feb", Value: 1350},
			{Name: "Mar", Value: 1180},
			{Name: "Apr", Value: 1520},
			{Name: "May", Value: 1680},
			{Name: "Jun", Value: 1890},
		},
		CustomerSegmentation: []repositories.CustomerSegment{
			{Segment: "Premium Customers", Count: 1250, Percentage: 8},
			{Segment: "Regular Customers", Count: 8450, Percentage: 54},
			{Segment: "Occasional Customers", Count: 4670, Percentage: 30},
			{Segment: "New Customers", Count: 1302, Percentage: 8},
		},
	}

	return analytics, nil
}