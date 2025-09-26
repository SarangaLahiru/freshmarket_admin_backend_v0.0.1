package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Banner struct {
	ID             string     `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID string     `json:"organization_id" gorm:"type:char(36);not null;index"`
	Title          string     `json:"title" gorm:"type:longtext;not null"`
	Subtitle       *string    `json:"subtitle" gorm:"type:longtext"`
	Description    *string    `json:"description" gorm:"type:longtext"`
	Image          string     `json:"image" gorm:"type:longtext;not null"`
	ImageAlt       *string    `json:"image_alt" gorm:"type:longtext"`
	Icon           *string    `json:"icon" gorm:"type:longtext"`
	IsActive       bool       `json:"is_active" gorm:"default:true"`
	SortOrder      int64      `json:"sort_order" gorm:"default:0"`
	LinkURL        *string    `json:"link_url" gorm:"type:varchar(500)"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-" gorm:"index"`

	// Relationships
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (b *Banner) BeforeCreate(tx *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.New().String()
	}
	return nil
}