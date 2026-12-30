package studentresets

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	student, err := model.FromRoute[models.User](r, "student")
	if err != nil {
		return web.Fail(err)
	}
	if !student.IsStudent() || student.NIM == nil {
		return web.Abort(403)
	}

	nim := actions.NormalizeNIM(*student.NIM)
	student.NIM = &nim
	hashed, err := hash.Make(r, nim)
	if err != nil {
		return web.Fail(err)
	}
	student.Password = hashed
	student.MustChangePassword = true
	if err := model.Save(r, &student); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Password "+student.Name+" berhasil direset kembali ke NIM ("+nim+").")
	if strings.TrimSpace(r.URL.Query().Get("from")) == "students" || student.ClassroomID == nil {
		return web.RedirectRoute("admin.students.index")
	}
	return web.RedirectRoute("admin.classes.show", "classroom", *student.ClassroomID)
}
