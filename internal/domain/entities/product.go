package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Product struct {
	ID             string     `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID string     `json:"organization_id" gorm:"type:char(36);not null;index"`
	Name           string     `json:"name" gorm:"type:longtext;not null"`
	Slug           string     `json:"slug" gorm:"type:longtext;not null"`
	Description    *string    `json:"description" gorm:"type:longtext"`
	Price          float64    `json:"price" gorm:"type:decimal(10,2);not null"`
	OriginalPrice  *float64   `json:"original_price" gorm:"type:decimal(10,2)"`
	CategoryID     string     `json:"category_id" gorm:"type:char(36);not null;index"`
	Image          *string    `json:"image" gorm:"type:longtext"`
	Unit           string     `json:"unit" gorm:"type:longtext;not null"`
	StockCount     int64      `json:"stock_count" gorm:"default:0"`
	Rating         float32    `json:"rating" gorm:"type:decimal(3,1);default:0.0"`
	ReviewCount    int64      `json:"review_count" gorm:"default:0"`
	IsFeatured     bool       `json:"is_featured" gorm:"default:false"`
	IsOnSale       bool       `json:"is_on_sale" gorm:"default:false"`
	InStock        bool       `json:"in_stock" gorm:"default:true"`
	IsActive       bool       `json:"is_active" gorm:"default:true"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-" gorm:"index"`

	// Relationships
	Organization *Organization   `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
	Category     *Category       `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Images       []ProductImage  `json:"images,omitempty" gorm:"foreignKey:ProductID"`
	Tags         []ProductTag    `json:"tags,omitempty" gorm:"foreignKey:ProductID"`
	Reviews      []ProductReview `json:"reviews,omitempty" gorm:"foreignKey:ProductID"`
}

func (p *Product) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

type Category struct {
	ID             string     `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID string     `json:"organization_id" gorm:"type:char(36);not null;index"`
	Name           string     `json:"name" gorm:"type:longtext;not null"`
	Slug           string     `json:"slug" gorm:"type:longtext;not null"`
	Image          *string    `json:"image" gorm:"type:longtext"`
	ProductCount   int64      `json:"product_count" gorm:"default:0"`
	IsActive       bool       `json:"is_active" gorm:"default:true"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-" gorm:"index"`

	// Relationships
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
	Products     []Product     `json:"products,omitempty" gorm:"foreignKey:CategoryID"`
}

func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

type ProductImage struct {
	ID        string     `json:"id" gorm:"type:char(36);primaryKey"`
	ProductID string     `json:"product_id" gorm:"type:char(36);not null;index"`
	ImageURL  string     `json:"image_url" gorm:"type:longtext;not null"`
	AltText   *string    `json:"alt_text" gorm:"type:longtext"`
	IsPrimary bool       `json:"is_primary" gorm:"default:false"`
	SortOrder int64      `json:"sort_order" gorm:"default:0"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-" gorm:"index"`

	// Relationships
	Product *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

func (pi *ProductImage) BeforeCreate(tx *gorm.DB) error {
	if pi.ID == "" {
		pi.ID = uuid.New().String()
	}
	return nil
}

type ProductTag struct {
	ID        string     `json:"id" gorm:"type:char(36);primaryKey"`
	ProductID string     `json:"product_id" gorm:"type:char(36);not null;index"`
	Tag       string     `json:"tag" gorm:"type:longtext;not null"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-" gorm:"index"`

	// Relationships
	Product *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

func (pt *ProductTag) BeforeCreate(tx *gorm.DB) error {
	if pt.ID == "" {
		pt.ID = uuid.New().String()
	}
	return nil
}

type ProductReview struct {
	ID             string     `json:"id" gorm:"type:char(36);primaryKey"`
	ProductID      string     `json:"product_id" gorm:"type:char(36);not null;index"`
	UserID         string     `json:"user_id" gorm:"type:char(36);not null;index"`
	OrganizationID string     `json:"organization_id" gorm:"type:char(36);not null;index"`
	Rating         int        `json:"rating" gorm:"not null;check:rating >= 1 AND rating <= 5"`
	Comment        *string    `json:"comment" gorm:"type:longtext"`
	IsVerified     bool       `json:"is_verified" gorm:"default:false"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-" gorm:"index"`

	// Relationships
	Product      *Product      `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	User         *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (pr *ProductReview) BeforeCreate(tx *gorm.DB) error {
	if pr.ID == "" {
		pr.ID = uuid.New().String()
	}
	return nil
}
