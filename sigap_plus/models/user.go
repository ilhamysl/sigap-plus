package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleOperator   = "operator"
)

type User struct {
	model.Model

	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Role            string     `json:"role" db:",default"`
	IsActive        bool       `json:"is_active"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (User) TableName() string {
	return "sigap_users"
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

func (u User) IsSuperAdmin() bool {
	return u.Role == RoleSuperAdmin
}

func (u User) IsAdminOrAbove() bool {
	return u.Role == RoleSuperAdmin || u.Role == RoleAdmin
}

func (u User) HasRole(roles ...string) bool {
	for _, r := range roles {
		if u.Role == r {
			return true
		}
	}
	return false
}

// Users customizes Laravel Go's user provider so inactive users cannot log in or stay authenticated.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).Find(ctx, id)
	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).WhereEq("email", email).First(ctx)
	return auth.Found(&user, err)
}

func (u Users) FindByEmail(ctx context.Context, email string) (*User, error) {
	return u.FindForLogin(ctx, email)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// AuditLog mencatat jejak aksi penting pengguna di portal induk SIGAP+.
type AuditLog struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id"`
	UserName  string    `json:"user_name"`
	Module    string    `json:"module"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	IPAddress string    `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}

func (AuditLog) TableName() string {
	return "sigap_audit_logs"
}
