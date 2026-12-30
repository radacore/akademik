package chapterimport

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

const maxBundleMDBytes = 10 << 20

type BundlePayload struct {
	File     *web.Upload `json:"file"`
	CourseID int64       `json:"course_id"`
}

func Template(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	curr, _ := model.Find[models.Curriculum](r, chapter.CurriculumID)
	lessons, err := model.Query[models.Lesson]().
		WhereEq("chapter_id", chapter.ID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	quizCounts := make(map[int64]int, len(lessons))
	for _, l := range lessons {
		qs, _ := model.Query[models.QuizQuestion]().WhereEq("lesson_id", l.ID).Get(r)
		quizCounts[l.ID] = len(qs)
	}

	content := actions.BuildChapterTemplateMD(curr.Title, chapter, lessons, quizCounts)
	filename := fmt.Sprintf("template_pertemuan_%d.md", chapter.MeetingNumber)
	return web.Attachment(filename, strings.NewReader(content)).
		WithHeader("Content-Type", "text/markdown; charset=utf-8")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}

	payload, err := r.Bind[BundlePayload]()
	if err != nil {
		return web.Fail(err)
	}
	if payload.File == nil {
		return web.Invalid("chapter_file", "Pilih file Markdown (.md) paket pertemuan terlebih dahulu.")
	}
	if payload.File.Size <= 0 || payload.File.Size > maxBundleMDBytes {
		return web.Invalid("chapter_file", "Ukuran file Markdown maksimal 10 MB dan tidak boleh kosong.")
	}

	rc, err := payload.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	raw, err := io.ReadAll(io.LimitReader(rc, maxBundleMDBytes+1))
	_ = rc.Close()
	if err != nil {
		return web.Fail(err)
	}

	summary, err := actions.ImportChapterMarkdownBundle(r, chapter, string(raw))
	if err != nil {
		return web.Invalid("chapter_file", err.Error())
	}

	msg := fmt.Sprintf("Pertemuan %d berhasil diperbarui: %d modul diisi sekaligus.", chapter.MeetingNumber, summary.LessonsUpdated)
	if summary.QuizzesSynced > 0 {
		msg = fmt.Sprintf("Pertemuan %d berhasil diperbarui: %d modul diisi & %d soal Mini Kuis disinkronkan.", chapter.MeetingNumber, summary.LessonsUpdated, summary.QuizzesSynced)
	}
	if len(summary.IgnoredSlugs) > 0 {
		msg += fmt.Sprintf(" (Slug tidak dikenal dilewati: %s)", strings.Join(summary.IgnoredSlugs, ", "))
	}
	inertia.Flash(r, "success", msg)
	if payload.CourseID > 0 {
		return web.RedirectRoute("admin.courses.show", "course", payload.CourseID)
	}
	return web.RedirectRoute("admin.curriculums.show", "curriculum", chapter.CurriculumID)
}

func ClearLessons(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	lessons, err := model.Query[models.Lesson]().WhereEq("chapter_id", chapter.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, l := range lessons {
		actions.DeleteStoredFile(r, l.AttachmentPath)
		if err := model.Delete(r, &l); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "success", fmt.Sprintf("Pertemuan %d dikosongkan (%d modul dihapus) — kini berstatus Teori Kelas dan otomatis disembunyikan dari Reader mahasiswa.", chapter.MeetingNumber, len(lessons)))
	return web.RedirectRoute("admin.curriculums.show", "curriculum", chapter.CurriculumID)
}
