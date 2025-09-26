package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartItem struct {
	ID             string     `json:"id" gorm:"type:char(36);primaryKey"`
	UserID         string     `json:"user_id" gorm:"type:char(36);not null;index"`
	ProductID      string     `json:"product_id" gorm:"type:char(36);not null;index"`
	OrganizationID string     `json:"organization_id" gorm:"type:char(36);not null;index"`
	Quantity       int64      `json:"quantity" gorm:"not null;check:quantity > 0"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-" gorm:"index"`

	// Relationships
	User         *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Product      *Product      `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (ci *CartItem) BeforeCreate(tx *gorm.DB) error {
	if ci.ID == "" {
		ci.ID = uuid.New().String()
	}
	return nil
}

type Address struct {
	ID             string     `json:"id" gorm:"type:char(36);primaryKey"`
	UserID         string     `json:"user_id" gorm:"type:char(36);not null;index"`
	OrganizationID *string    `json:"organization_id" gorm:"type:char(36);index"`
	Type           string     `json:"type" gorm:"type:longtext;not null;check:type IN ('home','work','other')"`
	Street         string     `json:"street" gorm:"type:longtext;not null"`
	City           string     `json:"city" gorm:"type:longtext;not null"`
	State          string     `json:"state" gorm:"type:longtext;not null"`
	ZipCode        string     `json:"zip_code" gorm:"type:longtext;not null"`
	IsDefault      bool       `json:"is_default" gorm:"default:false"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-" gorm:"index"`

	// Relationships
	User         *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (a *Address) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

type OTP struct {
	ID             string     `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID *string    `json:"organization_id" gorm:"type:char(36);index"`
	Email          *string    `json:"email" gorm:"type:longtext"`
	Phone          *string    `json:"phone" gorm:"type:varchar(20)"`
	OTPCode        string     `json:"otp_code" gorm:"type:longtext;not null"`
	ExpiresAt      time.Time  `json:"expires_at" gorm:"not null"`
	IsUsed         bool       `json:"is_used" gorm:"default:false"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-" gorm:"index"`

	// Relationships
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (o *OTP) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		o.ID = uuid.New().String()
	}
	return nil
}