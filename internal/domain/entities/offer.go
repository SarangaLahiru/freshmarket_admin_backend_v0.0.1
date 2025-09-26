package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Offer struct {
	ID             string     `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID string     `json:"organization_id" gorm:"type:char(36);not null;index"`
	Type           string     `json:"type" gorm:"type:longtext;not null;check:type IN ('percentage','fixed_amount','buy_one_get_one','flash_sale','bundle')"`
	Title          string     `json:"title" gorm:"type:longtext;not null"`
	Description    *string    `json:"description" gorm:"type:longtext"`
	Value          float64    `json:"value" gorm:"type:decimal(10,2);not null"`
	ValidUntil     time.Time  `json:"valid_until" gorm:"not null"`
	UsageLimit     *int64     `json:"usage_limit"`
	UsedCount      int64      `json:"used_count" gorm:"default:0"`
	IsActive       bool       `json:"is_active" gorm:"default:true"`
	MinPurchase    *float64   `json:"min_purchase" gorm:"type:decimal(10,2)"`
	MaxDiscount    *float64   `json:"max_discount" gorm:"type:decimal(10,2)"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-" gorm:"index"`

	// Relationships
	Organization     *Organization     `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
	OfferProducts    []OfferProduct    `json:"offer_products,omitempty" gorm:"foreignKey:OfferID"`
	OfferCategories  []OfferCategory   `json:"offer_categories,omitempty" gorm:"foreignKey:OfferID"`
}

func (o *Offer) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		o.ID = uuid.New().String()
	}
	return nil
}

type OfferProduct struct {
	ID        string     `json:"id" gorm:"type:char(36);primaryKey"`
	OfferID   string     `json:"offer_id" gorm:"type:char(36);not null;index"`
	ProductID string     `json:"product_id" gorm:"type:char(36);not null;index"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-" gorm:"index"`

	// Relationships
	Offer   *Offer   `json:"offer,omitempty" gorm:"foreignKey:OfferID"`
	Product *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

func (op *OfferProduct) BeforeCreate(tx *gorm.DB) error {
	if op.ID == "" {
		op.ID = uuid.New().String()
	}
	return nil
}

type OfferCategory struct {
	ID         string     `json:"id" gorm:"type:char(36);primaryKey"`
	OfferID    string     `json:"offer_id" gorm:"type:char(36);not null;index"`
	CategoryID string     `json:"category_id" gorm:"type:char(36);not null;index"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"-" gorm:"index"`

	// Relationships
	Offer    *Offer    `json:"offer,omitempty" gorm:"foreignKey:OfferID"`
	Category *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
}

func (oc *OfferCategory) BeforeCreate(tx *gorm.DB) error {
	if oc.ID == "" {
		oc.ID = uuid.New().String()
	}
	return nil
}