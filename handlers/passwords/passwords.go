package passwords

import (
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdatePasswordForm struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

func (f *UpdatePasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required),
		rule.Field(&f.NewPassword, rule.Required, rule.Min(6), rule.Max(100)),
		rule.Field(&f.ConfirmPassword, rule.Required),
	)
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Auth/ChangePassword")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePasswordForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.NewPassword != form.ConfirmPassword {
		return web.Invalid("confirm_password", "Konfirmasi password baru tidak cocok.")
	}

	user := models.CurrentUser(r)
	if !hash.Check(form.CurrentPassword, user.Password) {
		return web.Invalid("current_password", "Password saat ini tidak sesuai.")
	}

	hashed, err := hash.Make(r, form.NewPassword)
	if err != nil {
		return web.Fail(err)
	}
	user.Password = hashed
	user.MustChangePassword = false
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Password akun berhasil diperbarui.")
	return web.RedirectRoute("dashboard")
}
