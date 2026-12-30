package coursequizpolicy

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type PolicyPayload struct {
	RequireQuizToAdvance bool `json:"require_quiz_to_advance"`
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	payload, err := r.Bind[PolicyPayload]()
	if err != nil {
		return web.Fail(err)
	}

	course.RequireQuizToAdvance = payload.RequireQuizToAdvance
	if err := model.Save(r, &course); err != nil {
		return web.Fail(err)
	}

	if course.RequireQuizToAdvance {
		inertia.Flash(r, "success", "Mode Ketat aktif: Mahasiswa wajib menyelesaikan Mini Kuis / Checkpoint sebelum lanjut ke modul berikutnya.")
	} else {
		inertia.Flash(r, "success", "Mode Fleksibel aktif: Mahasiswa dapat melewati modul terlebih dahulu dan mengerjakan Mini Kuis secara menyusul.")
	}
	return web.RedirectRoute("admin.courses.show", "course", course.ID)
}
