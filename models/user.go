package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

const (
	RoleStudent  = "student"
	RoleLecturer = "lecturer"
)

type User struct {
	ID                 int64      `json:"id"`
	ClassroomID        *int64     `json:"classroom_id"`
	Username           string     `json:"username"`
	NIM                *string    `json:"nim"`
	Email              *string    `json:"email"`
	Name               string     `json:"name"`
	Password           string     `json:"-"`
	Role               string     `json:"role"`
	MustChangePassword bool       `json:"must_change_password"`
	IsActive           bool       `json:"is_active"`
	LastLoginAt        *time.Time `json:"last_login_at"`
	RememberToken      *string    `json:"-"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func (u *User) IsLecturer() bool {
	return u != nil && u.Role == RoleLecturer
}

func (u *User) IsStudent() bool {
	return u != nil && u.Role == RoleStudent
}

func RoleLabel(role string) string {
	switch role {
	case RoleLecturer:
		return "Dosen Pengampu"
	case RoleStudent:
		return "Mahasiswa"
	default:
		return role
	}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func RequireLecturer() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user != nil && user.IsLecturer())
	}
}

func RequireStudent() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user != nil && user.IsStudent())
	}
}
