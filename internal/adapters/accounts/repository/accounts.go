package repository

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	accountsdomain "github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	accountsports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
)

type AccountRepository struct{ postgres.Store }

func (r AccountRepository) Insert(ctx context.Context, a accountsdomain.Account) (accountsdomain.Account, error) {
	return postgres.One[accountsdomain.Account](r.Store, ctx, `INSERT INTO users
		(first_name,last_name,role_id,address,phone_number,email,username,password,status,two_factor_enabled,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,false,now(),now()) RETURNING *`,
		a.FirstName, a.LastName, a.RoleID, a.Address, a.PhoneNumber, a.Email, a.Username, a.Password, a.Status)
}
func (r AccountRepository) FindEmail(ctx context.Context, email string) (accountsdomain.Account, error) {
	return postgres.One[accountsdomain.Account](r.Store, ctx, `SELECT * FROM users WHERE lower(email)=? AND deleted_at IS NULL`, email)
}
func (r AccountRepository) Find(ctx context.Context, id uuid.UUID) (accountsdomain.Account, error) {
	return postgres.One[accountsdomain.Account](r.Store, ctx, `SELECT * FROM users WHERE id=? AND deleted_at IS NULL`, id)
}
func (r AccountRepository) SetLastLogin(ctx context.Context, id uuid.UUID) error {
	return r.Change(ctx, `UPDATE users SET last_login=now(),updated_at=now() WHERE id=? AND status='active' AND deleted_at IS NULL`, id)
}
func (r AccountRepository) Actor(ctx context.Context, id uuid.UUID) (commerce.Actor, error) {
	type row struct{ Permission string }
	rows, err := postgres.Many[row](r.Store, ctx, `SELECT COALESCE(p.permission,'') AS permission
		FROM users u LEFT JOIN user_roles r ON u.role_id=r.id AND r.deleted_at IS NULL
		LEFT JOIN user_permissions p ON r.id=p.role_id AND p.deleted_at IS NULL
		  AND p.permission_type='allow' AND p.effective_date<=now()
		WHERE u.id=? AND u.status='active' AND u.deleted_at IS NULL`, id)
	if err != nil {
		return commerce.Actor{}, err
	}
	if len(rows) == 0 {
		return commerce.Actor{}, commerce.ErrMissing
	}
	a := commerce.Actor{ID: id, Permissions: map[string]bool{}}
	for _, r := range rows {
		if r.Permission != "" {
			a.Permissions[r.Permission] = true
		}
	}
	return a, nil
}

type profileRow struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	ProfilePicture   string
	Preferences      string
	DateOfBirth      *string
	SocialMediaLinks string
}

func (r profileRow) toDomain() accountsdomain.Profile {
	return accountsdomain.Profile{ID: r.ID, UserID: r.UserID, ProfilePicture: r.ProfilePicture,
		Preferences: json.RawMessage(r.Preferences), DateOfBirth: r.DateOfBirth, SocialMediaLinks: json.RawMessage(r.SocialMediaLinks)}
}

const profileFields = `id,user_id,profile_picture,preferences::text AS preferences,
	to_char(date_of_birth,'YYYY-MM-DD') AS date_of_birth,social_media_links::text AS social_media_links`

func (r AccountRepository) Profile(ctx context.Context, id uuid.UUID) (accountsdomain.Profile, error) {
	p, err := postgres.One[profileRow](r.Store, ctx, `SELECT `+profileFields+` FROM user_profiles WHERE user_id=? AND deleted_at IS NULL`, id)
	if err == commerce.ErrMissing {
		return accountsdomain.Profile{UserID: id, Preferences: json.RawMessage("{}"), SocialMediaLinks: json.RawMessage("{}")}, nil
	}
	return p.toDomain(), err
}
func (r AccountRepository) SaveProfile(ctx context.Context, p accountsdomain.Profile) (accountsdomain.Profile, error) {
	row, err := postgres.One[profileRow](r.Store, ctx, `INSERT INTO user_profiles
		(user_id,profile_picture,preferences,date_of_birth,social_media_links) VALUES (?,?,CAST(? AS jsonb),CAST(? AS date),CAST(? AS jsonb))
		ON CONFLICT(user_id) DO UPDATE SET profile_picture=excluded.profile_picture,preferences=excluded.preferences,
		date_of_birth=excluded.date_of_birth,social_media_links=excluded.social_media_links,updated_at=now(),deleted_at=NULL
		RETURNING `+profileFields, p.UserID, p.ProfilePicture, string(p.Preferences), p.DateOfBirth, string(p.SocialMediaLinks))
	return row.toDomain(), err
}
func (r AccountRepository) Roles(ctx context.Context) ([]accountsdomain.Role, error) {
	type roleRow struct{ ID, RoleName, Description, Permissions string }
	rows, err := postgres.Many[roleRow](r.Store, ctx, `SELECT r.id,r.role_name,r.description,
		COALESCE(json_agg(p.permission ORDER BY p.permission) FILTER (WHERE p.permission IS NOT NULL),'[]')::text AS permissions
		FROM user_roles r LEFT JOIN user_permissions p ON r.id=p.role_id AND p.deleted_at IS NULL
			AND p.permission_type='allow' AND p.effective_date<=now()
		WHERE r.deleted_at IS NULL GROUP BY r.id ORDER BY r.id`)
	if err != nil {
		return nil, err
	}
	out := make([]accountsdomain.Role, 0, len(rows))
	for _, row := range rows {
		role := accountsdomain.Role{ID: row.ID, RoleName: row.RoleName, Description: row.Description}
		if err := json.Unmarshal([]byte(row.Permissions), &role.Permissions); err != nil {
			return nil, err
		}
		out = append(out, role)
	}
	return out, nil
}

func (r AccountRepository) AssignRole(ctx context.Context, id uuid.UUID, role string) error {
	return r.Change(ctx, `UPDATE users SET role_id=?,updated_at=now() WHERE id=? AND deleted_at IS NULL`, role, id)
}
func (r AccountRepository) SaveSession(ctx context.Context, s accountsdomain.Session) error {
	return r.Exec(ctx, `INSERT INTO refresh_tokens(user_id,token,access_token,expires_at,access_expires_at) VALUES (?,?,?,?,?)`,
		s.UserID, s.Token, s.AccessToken, s.ExpiresAt, s.AccessExpiresAt)
}
func (r AccountRepository) AccessOwner(ctx context.Context, digest string) (uuid.UUID, error) {
	type row struct{ UserID uuid.UUID }
	out, err := postgres.One[row](r.Store, ctx, `SELECT user_id FROM refresh_tokens
		WHERE access_token=? AND NOT used AND access_expires_at>now() AND deleted_at IS NULL`, digest)
	return out.UserID, err
}
func (r AccountRepository) UseRefresh(ctx context.Context, digest string) (uuid.UUID, error) {
	type row struct{ UserID uuid.UUID }
	out, err := postgres.One[row](r.Store, ctx, `UPDATE refresh_tokens t SET used=true,updated_at=now()
		FROM users u WHERE t.token=? AND NOT t.used AND t.expires_at>now() AND t.deleted_at IS NULL
		AND u.id=t.user_id AND u.status='active' AND u.deleted_at IS NULL RETURNING t.user_id`, digest)
	return out.UserID, err
}
func (r AccountRepository) Revoke(ctx context.Context, id uuid.UUID, digest string) error {
	return r.Exec(ctx, `UPDATE refresh_tokens SET used=true,updated_at=now() WHERE user_id=? AND token=? AND NOT used`, id, digest)
}

var _ accountsports.Repository = AccountRepository{}
