package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LoginForm struct {
	Username string `json:"username" transform:"lowercase"`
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

	ident := strings.ToLower(strings.TrimSpace(form.Username))
	limit := rate.PerMinute(10)
	key := "login:" + ident + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("username", "Terlalu banyak percobaan login. Coba lagi dalam beberapa menit."))
		}
		return web.Fail(err)
	}

	if err := auth.Attempt(r, ident, form.Password, form.Remember); err != nil {
		// Jika mahasiswa mengetik password awal berupa NIM dengan huruf kecil, cocokkan otomatis ke NIM huruf besar
		if strings.EqualFold(strings.TrimSpace(form.Password), ident) {
			err = auth.Attempt(r, ident, strings.ToUpper(strings.TrimSpace(form.Password)), form.Remember)
		}
		if err != nil {
			_ = rate.Hit(r, key, limit)
			return web.Invalid("username", "NIM / username atau password tidak sesuai.")
		}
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
