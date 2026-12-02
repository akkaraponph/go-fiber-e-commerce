package domain

import (
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/domain"
)

type UserRole struct {
	domain.BaseModel
	RoleName    string `json:"role_name" gorm:"size:50;not null"` // Name of the role (e.g., 'ADMIN', 'SELLER', 'CUSTOMER')
	Description string `json:"description" gorm:"size:255"`       // Description of the role and its purpose within the system
}

var TNUserRole = "user_roles"

// TableName sets the insert table name for UserRole struct
func (UserRole) TableName() string {
	return TNUserRole
}
