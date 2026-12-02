package domain

import (
	"time"

	"github.com/google/uuid"
)

// Cart represents a user's shopping cart. It carries no persistence concerns.
type Cart struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Status    string     `json:"status"` // 'active', 'abandoned', 'completed'
	Items     []CartItem `json:"items"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
