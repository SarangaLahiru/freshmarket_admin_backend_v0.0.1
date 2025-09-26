package repositories

type DashboardStats struct {
	TotalProducts     int64   `json:"totalProducts"`
	TotalUsers        int64   `json:"totalUsers"`
	TotalOrders       int64   `json:"totalOrders"`
	TotalRevenue      float64 `json:"totalRevenue"`
	GrowthRate        float64 `json:"growthRate"`
	ActiveOffers      int64   `json:"activeOffers"`
	ActiveBanners     int64   `json:"activeBanners"`
	LowStockProducts  int64   `json:"lowStockProducts"`
}

type EngagementData struct {
Name  string `json:"name"`
	Value int64  `json:"value"`
}

type CustomerEngagement struct {
	Daily   []EngagementData `json:"daily"`
	Weekly  []EngagementData `json:"weekly"`
	Monthly []EngagementData `json:"monthly"`
	Yearly  []EngagementData `json:"yearly"`
}

type ProductAnalyticsItem struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Sales    int64   `json:"sales"`
	Revenue  float64 `json:"revenue"`
}

type CategoryPerformance struct {
	Category string  `json:"category"`
	Products int64   `json:"products"`
	Sales    int64   `json:"sales"`
	Revenue  float64 `json:"revenue"`
}

type StockAnalysis struct {
	Product      string `json:"product"`
	CurrentStock int64  `json:"current_stock"`
	Threshold    int64  `json:"threshold"`
	Status       string `json:"status"`
}

type ProductAnalytics struct {
	TopSellingProducts  []ProductAnalyticsItem `json:"topSellingProducts"`
	CategoryPerformance []CategoryPerformance  `json:"categoryPerformance"`
	StockAnalysis       []StockAnalysis        `json:"stockAnalysis"`
}

type TopCustomer struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Email       string  `json:"email"`
	TotalOrders int64   `json:"total_orders"`
	TotalSpent  float64 `json:"total_spent"`
	LastOrder   string  `json:"last_order"`
}

type CustomerSegment struct {
	Segment    string  `json:"segment"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

type CustomerAnalytics struct {
	TopCustomers         []TopCustomer       `json:"topCustomers"`
	CustomerGrowth       []EngagementData    `json:"customerGrowth"`
	CustomerSegmentation []CustomerSegment   `json:"customerSegmentation"`
}

type DashboardRepository interface {
	GetStats(orgID string) (*DashboardStats, error)
	GetCustomerEngagement(orgID string) (*CustomerEngagement, error)
	GetProductAnalytics(orgID string) (*ProductAnalytics, error)
	GetCustomerAnalytics(orgID string) (*CustomerAnalytics, error)
}