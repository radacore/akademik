package coursechapters

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type TogglePayload struct {
	IsUnlocked bool `json:"is_unlocked"`
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	if chapter.CurriculumID != course.CurriculumID {
		return web.Abort(404)
	}

	payload, err := r.Bind[TogglePayload]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	existing, err := model.Query[models.CourseChapterState]().
		WhereEq("course_id", course.ID).
		WhereEq("chapter_id", chapter.ID).
		First(r)
	if err == nil {
		existing.IsUnlocked = payload.IsUnlocked
		if payload.IsUnlocked {
			existing.UnlockedAt = &now
		}
		if err := model.Save(r, &existing); err != nil {
			return web.Fail(err)
		}
	} else {
		st := models.CourseChapterState{
			CourseID:   course.ID,
			ChapterID:  chapter.ID,
			IsUnlocked: payload.IsUnlocked,
		}
		if payload.IsUnlocked {
			st.UnlockedAt = &now
		}
		if err := model.Create(r, &st); err != nil {
			return web.Fail(err)
		}
	}

	statusLabel := "dikunci"
	if payload.IsUnlocked {
		statusLabel = "dibuka"
	}
	inertia.Flash(r, "success", "Pertemuan "+chapter.Title+" berhasil "+statusLabel+" untuk mata kuliah ini.")
	return web.RedirectRoute("admin.courses.show", "course", course.ID)
}
