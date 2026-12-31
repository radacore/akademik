package lessonverify

import (
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type VerifyPayload struct {
	Answers            map[string]string `json:"answers"`
	CheckpointResponse string            `json:"checkpoint_response"`
	Confirmed          bool              `json:"confirmed"`
}

func Store(r *web.Request) *web.Response {
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.AccessCourse(&course)); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	chapter, err := model.Find[models.Chapter](r, lesson.ChapterID)
	if err != nil || chapter.CurriculumID != course.CurriculumID {
		return web.Abort(404)
	}

	user := models.CurrentUser(r)
	if !user.IsLecturer() {
		if st, err := model.Query[models.CourseChapterState]().
			WhereEq("course_id", course.ID).
			WhereEq("chapter_id", chapter.ID).
			First(r); err == nil && !st.IsUnlocked {
			return web.Abort(403)
		}
	}

	payload, err := r.Bind[VerifyPayload]()
	if err != nil {
		return web.Fail(err)
	}

	var result actions.VerificationResult
	switch lesson.VerificationType {
	case models.VerifyNone:
		result, err = actions.VerifyLessonNone(r, user.ID, course, lesson)
	case models.VerifyCheckpoint:
		result, err = actions.VerifyLessonCheckpoint(r, user.ID, course, lesson, payload.CheckpointResponse, payload.Confirmed)
		if errors.Is(err, actions.ErrVerificationInput) {
			return web.Invalid("checkpoint_response", "Isi ringkasan/tautan bukti praktik minimal 8 karakter dan centang konfirmasi pengerjaan mandiri.")
		}
	default:
		result, err = actions.VerifyLessonQuiz(r, user.ID, course, lesson, payload.Answers)
		if errors.Is(err, actions.ErrVerificationInput) {
			return web.Invalid("answers", "Jawab seluruh pertanyaan Mini Kuis terlebih dahulu sebelum memeriksa.")
		}
	}
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Put("verification_result", result)
	if lesson.VerificationType == models.VerifyNone {
		inertia.Flash(r, "success", "Modul ini berhasil ditandai selesai.")
	} else if result.Passed {
		inertia.Flash(r, "success", fmt.Sprintf("Verifikasi lulus (skor %d%%)! Modul ini otomatis ditandai selesai.", result.ScorePercent))
	} else {
		inertia.Flash(r, "error", fmt.Sprintf("Skor Anda %d%% (%d/%d benar). Baca petunjuk di bawah dan coba lagi untuk membuka status selesai.", result.ScorePercent, result.CorrectCount, result.TotalCount))
	}

	return web.Redirect(fmt.Sprintf("/courses/%d/learn/%s", course.ID, lesson.Slug))
}
