package showcasereviews

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ReviewForm struct {
	Status           string `json:"status"`
	LecturerFeedback string `json:"lecturer_feedback"`
}

func (f *ReviewForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(
			models.ShowcaseStatusSubmitted,
			models.ShowcaseStatusApproved,
			models.ShowcaseStatusRevision,
			models.ShowcaseStatusFeatured,
		)),
		rule.Field(&f.LecturerFeedback, rule.Max(1500)),
	)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	sc, err := model.FromRoute[models.Showcase](r, "showcase")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ReviewForm]()
	if err != nil {
		return web.Fail(err)
	}

	sc.Status = form.Status
	if fb := strings.TrimSpace(form.LecturerFeedback); fb != "" {
		sc.LecturerFeedback = &fb
	} else {
		sc.LecturerFeedback = nil
	}
	if err := model.Save(r, &sc); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Review untuk proyek \""+sc.Title+"\" berhasil disimpan.")
	return web.RedirectRoute("showcases.index")
}
