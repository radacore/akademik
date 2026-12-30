package lessonimport

import (
	"fmt"
	"io"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const maxMDBytes = 5 << 20

type ImportPayload struct {
	File *web.Upload `json:"file"`
}

func Template(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}
	chapter, _ := model.Find[models.Chapter](r, lesson.ChapterID)
	curr, _ := model.Find[models.Curriculum](r, chapter.CurriculumID)
	existingQuizzes, _ := model.Query[models.QuizQuestion]().
		WhereEq("lesson_id", lesson.ID).
		Get(r)

	content := actions.BuildLessonTemplateMD(curr.Title, chapter.MeetingNumber, chapter.Title, lesson, len(existingQuizzes))
	filename := fmt.Sprintf("template_%s.md", lesson.Slug)
	return web.Attachment(filename, strings.NewReader(content)).
		WithHeader("Content-Type", "text/markdown; charset=utf-8")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	payload, err := r.Bind[ImportPayload]()
	if err != nil {
		return web.Fail(err)
	}
	if payload.File == nil {
		return web.Invalid("file", "Pilih file Markdown (.md) terlebih dahulu.")
	}
	if payload.File.Size <= 0 || payload.File.Size > maxMDBytes {
		return web.Invalid("file", "Ukuran file Markdown maksimal 5 MB dan tidak boleh kosong.")
	}

	rc, err := payload.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	raw, err := io.ReadAll(io.LimitReader(rc, maxMDBytes+1))
	_ = rc.Close()
	if err != nil {
		return web.Fail(err)
	}

	summary, err := actions.ImportLessonMarkdown(r, &lesson, string(raw))
	if err != nil {
		return web.Invalid("file", err.Error())
	}

	msg := fmt.Sprintf("Materi Markdown berhasil diimpor (%d karakter).", summary.ContentLength)
	if summary.QuizzesSynced > 0 {
		msg = fmt.Sprintf("Materi Markdown berhasil diimpor (%d karakter) beserta %d soal Mini Kuis.", summary.ContentLength, summary.QuizzesSynced)
	}
	inertia.Flash(r, "success", msg)
	return web.RedirectRoute("admin.lessons.edit", "lesson", lesson.ID)
}
