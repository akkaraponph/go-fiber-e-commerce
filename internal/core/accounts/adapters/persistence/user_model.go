package persistence

import (
	"time"

	"github.com/google/uuid"
)

// UserModel retains the original users table and its column names for upgrades.
type UserModel struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	FirstName        string    `gorm:"size:255"`
	LastName         string
	RoleID           string
	Address          string `gorm:"size:255"`
	PhoneNumber      string `gorm:"size:50"`
	Email            string `gorm:"size:254"`
	Username         string `gorm:"size:255"`
	Password         string
	Status           string `gorm:"size:50"`
	LastLogin        *time.Time
	TwoFactorEnabled bool
	TwoFactorSecret  string
	CreatedByID      string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        *time.Time
}

func (UserModel) TableName() string { return "users" }
