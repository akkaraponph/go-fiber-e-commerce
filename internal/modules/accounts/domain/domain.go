package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Account struct {
	ID               uuid.UUID  `json:"id"`
	FirstName        string     `json:"first_name"`
	LastName         string     `json:"last_name"`
	RoleID           string     `json:"role_id"`
	Address          string     `json:"address"`
	PhoneNumber      string     `json:"phone_number"`
	Email            string     `json:"email"`
	Username         string     `json:"username"`
	Status           string     `json:"status"`
	Password         string     `json:"-"`
	LastLogin        *time.Time `json:"last_login,omitempty"`
	EmailVerifiedAt  *time.Time `json:"email_verified_at,omitempty"`
	TwoFactorEnabled bool       `json:"two_factor_enabled"`
}

type Profile struct {
	ID               uuid.UUID       `json:"id"`
	UserID           uuid.UUID       `json:"user_id"`
	ProfilePicture   string          `json:"profile_picture"`
	Preferences      json.RawMessage `json:"preferences"`
	DateOfBirth      *string         `json:"date_of_birth"`
	SocialMediaLinks json.RawMessage `json:"social_media_links"`
}

type Role struct {
	ID          string   `json:"id"`
	RoleName    string   `json:"role_name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type Session struct {
	UserID          uuid.UUID
	Token           string
	AccessToken     string
	ExpiresAt       time.Time
	AccessExpiresAt time.Time
}

type Grant struct {
	AccessToken  string     `json:"access_token,omitempty"`
	RefreshToken string     `json:"refresh_token,omitempty"`
	ExpiresIn    int        `json:"expires_in,omitempty"`
	ChallengeID  *uuid.UUID `json:"challenge_id,omitempty"`
}

type Challenge struct {
	ID        uuid.UUID `json:"challenge_id"`
	UserID    uuid.UUID `json:"-"`
	Purpose   string    `json:"-"`
	Digest    string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Email struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	TemporalID     uuid.UUID  `json:"temporal_id"`
	RecipientEmail string     `json:"recipient_email"`
	Subject        string     `json:"subject"`
	Body           string     `json:"-"`
	Status         string     `json:"status"`
	SentAt         *time.Time `json:"sent_at,omitempty"`
}

type OAuthState struct {
	UserID    *uuid.UUID
	Verifier  string
	ExpiresAt time.Time
}
type OAuthTokens struct {
	Subject      string
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int
}
