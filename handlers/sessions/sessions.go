package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LoginForm struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required, rule.Max(150)),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	ident := strings.TrimSpace(form.Username)
	limit := rate.PerMinute(10)
	key := "login:" + strings.ToLower(ident) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("username", "Terlalu banyak percobaan login. Coba lagi dalam beberapa menit."))
		}
		return web.Fail(err)
	}

	if err := auth.Attempt(r, ident, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)
		upperIdent := strings.ToUpper(ident)
		if ident != upperIdent {
			if hasUpperStudent, _ := db.Table("users").Where("role", "=", models.RoleStudent).Where("username", "=", upperIdent).Exists(r); hasUpperStudent {
				return web.Invalid("username", "NIM mahasiswa wajib menggunakan HURUF BESAR (contoh: "+upperIdent+").")
			}
		}
		return web.Invalid("username", "NIM / username atau password tidak sesuai. Pastikan NIM menggunakan HURUF BESAR.")
	}

	_ = rate.Clear(r, key)
	if u := models.CurrentUser(r); u != nil {
		if !u.IsActive {
			_ = auth.Logout(r)
			return web.Invalid("username", "Akun Anda sedang dinonaktifkan oleh dosen.")
		}
		now := date.Now(r)
		u.LastLoginAt = &now
		_ = model.Save(r, u)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.RedirectRoute("login")
}
