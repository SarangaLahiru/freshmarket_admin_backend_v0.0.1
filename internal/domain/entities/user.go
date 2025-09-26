package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID             uuid.UUID `json:"id"  gorm:"type:char(36);primaryKey"`
	OrganizationID *string   `json:"organizationID"  gorm:"type:char(36);index"`
	Name           string    `json:"name"  gorm:"type:varchar(191);not null"`
	Email          string    `json:"email"  gorm:"type:varchar(191);not null;uniqueIndex:uniq_user_email"`
	Phone          *string   `json:"phone"  gorm:"type:varchar(32)"`
	PasswordHash   string    `json:"passwordHash"  gorm:"type:longtext;not null"`
	Avatar         *string   `json:"avatar"  gorm:"type:longtext"`
	IsVerified     bool      `json:"isVerified"  gorm:"default:false"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `json:"deletedAt" gorm:"index"`

	Organization *Organization
	UserRoles    []UserRole
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type Role struct {
	ID          uuid.UUID `json:"id" gorm:"type:char(36);primaryKey"`
	Name        string    `json:"name" gorm:"type:varchar(191);not null;uniqueIndex:uniq_role_name"`
	Description *string   `json:"description" gorm:"type:longtext"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `json:"deletedAt" gorm:"index"`
}

func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

type UserRole struct {
	ID             uuid.UUID  `json:"id" gorm:"type:char(36);primaryKey"`
	UserID         uuid.UUID  `json:"userID" gorm:"type:char(36);not null;index"`
	RoleID         uuid.UUID  `json:"roleID" gorm:"type:char(36);not null;index"`
	OrganizationID *uuid.UUID `json:"organizationID" gorm:"type:char(36);index"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `json:"deletedAt" gorm:"index"`

	User         *User
	Role         *Role
	Organization *Organization
}

func (ur *UserRole) BeforeCreate(tx *gorm.DB) error {
	if ur.ID == uuid.Nil {
		ur.ID = uuid.New()
	}
	return nil
}
