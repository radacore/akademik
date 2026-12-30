package chapters

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ChapterStoreForm struct {
	MeetingNumber               int16  `json:"meeting_number"`
	Title                       string `json:"title"`
	ChapterType                 string `json:"chapter_type"`
	IsUnlocked                  bool   `json:"is_unlocked"`
	AllowCodeCopy               bool   `json:"allow_code_copy"`
	InitialLessonTitle          string `json:"initial_lesson_title"`
	InitialLessonTrack          string `json:"initial_lesson_track"`
	InitialLessonVerification   string `json:"initial_lesson_verification"`
	InitialLessonCheckpoint     string `json:"initial_lesson_checkpoint_prompt"`
	InitialLessonEstimatedMins  int16  `json:"initial_lesson_estimated_minutes"`
	CourseID                    int64  `json:"course_id"`
}

func (f *ChapterStoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MeetingNumber, rule.Required, rule.Min(1), rule.Max(32)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.ChapterType, rule.In("", models.ChapterRegular, models.ChapterUTS, models.ChapterUAS)),
	)
}

type ChapterUpdateForm struct {
	MeetingNumber int16  `json:"meeting_number"`
	Title         string `json:"title"`
	ChapterType   string `json:"chapter_type"`
	AllowCodeCopy bool   `json:"allow_code_copy"`
	CourseID      int64  `json:"course_id"`
}

type ChapterCodeCopyForm struct {
	AllowCodeCopy bool  `json:"allow_code_copy"`
	CourseID      int64 `json:"course_id"`
}

func (f *ChapterUpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MeetingNumber, rule.Required, rule.Min(1), rule.Max(32)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.ChapterType, rule.Required, rule.In(models.ChapterRegular, models.ChapterUTS, models.ChapterUAS)),
	)
}

type CourseRefQuery struct {
	CourseID int64 `query:"course_id"`
}

var nonSlugRx = regexp.MustCompile(`[^a-z0-9]+`)

func makeLessonSlug(meetingNum int16, title string) string {
	base := strings.Trim(nonSlugRx.ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), "-"), "-")
	if base == "" {
		base = "modul-praktik"
	}
	if len(base) > 80 {
		base = strings.Trim(base[:80], "-")
	}
	return fmt.Sprintf("p%d-%s", meetingNum, base)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	curr, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}
	return storeForCurriculum(r, curr, 0)
}

func StoreForCourse(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	curr, err := model.Find[models.Curriculum](r, course.CurriculumID)
	if err != nil {
		return web.Fail(err)
	}
	return storeForCurriculum(r, curr, course.ID)
}

func storeForCurriculum(r *web.Request, curr models.Curriculum, routeCourseID int64) *web.Response {
	form, err := r.Validate[ChapterStoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	exists, err := db.Table("chapters").
		Where("curriculum_id", "=", curr.ID).
		Where("meeting_number", "=", form.MeetingNumber).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("meeting_number", fmt.Sprintf("Pertemuan %d sudah ada. Pilih nomor pertemuan lain atau edit pertemuan yang sudah ada.", form.MeetingNumber))
	}

	chType := strings.TrimSpace(form.ChapterType)
	if chType == "" {
		chType = models.ChapterRegular
	}

	now := date.Now(r)
	var createdChapter models.Chapter
	createdLessonCount := 0

	err = db.Transaction(r, func(tx context.Context) error {
		createdChapter = models.Chapter{
			CurriculumID:  curr.ID,
			MeetingNumber: form.MeetingNumber,
			Title:         strings.TrimSpace(form.Title),
			ChapterType:   chType,
			AllowCodeCopy: form.AllowCodeCopy,
			SortOrder:     int32(form.MeetingNumber),
		}
		if err := model.Create(tx, &createdChapter); err != nil {
			return err
		}

		// Sync course_chapter_states for every course linked to this curriculum
		linkedCourses, err := model.Query[models.Course]().
			WhereEq("curriculum_id", curr.ID).
			Get(tx)
		if err != nil {
			return err
		}
		for _, co := range linkedCourses {
			st := models.CourseChapterState{
				CourseID:   co.ID,
				ChapterID:  createdChapter.ID,
				IsUnlocked: form.IsUnlocked,
			}
			if form.IsUnlocked {
				st.UnlockedAt = &now
			}
			if err := model.Create(tx, &st); err != nil {
				return err
			}
		}

		// Optional initial lesson right away
		if lessonTitle := strings.TrimSpace(form.InitialLessonTitle); lessonTitle != "" {
			track := strings.TrimSpace(form.InitialLessonTrack)
			if track != models.LessonTrackExtension {
				track = models.LessonTrackCore
			}
			verif := strings.TrimSpace(form.InitialLessonVerification)
			if verif != models.VerifyQuiz && verif != models.VerifyCheckpoint && verif != models.VerifyNone {
				verif = models.VerifyCheckpoint
			}
			var cpPtr *string
			if v := strings.TrimSpace(form.InitialLessonCheckpoint); v != "" {
				cpPtr = &v
			}
			est := form.InitialLessonEstimatedMins
			if est <= 0 {
				est = 35
			}
			placeholder := fmt.Sprintf("## %s\n\nModul ini siap diisi melalui fitur **Import Markdown (.md)** atau tulis langsung di editor.", lessonTitle)
			lesson := models.Lesson{
				ChapterID:        createdChapter.ID,
				Slug:             makeLessonSlug(createdChapter.MeetingNumber, lessonTitle),
				Title:            lessonTitle,
				ContentMD:        placeholder,
				Track:            track,
				VerificationType: verif,
				CheckpointPrompt: cpPtr,
				MinQuizScore:     100,
				EstimatedMinutes: est,
				SortOrder:        1,
			}
			if err := model.Create(tx, &lesson); err != nil {
				return err
			}
			createdLessonCount = 1
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	statusNote := "status Draft (Terkunci) — klik Buka saat siap diakses mahasiswa"
	if form.IsUnlocked {
		statusNote = "langsung Terbuka untuk mahasiswa"
	}
	msg := fmt.Sprintf("Pertemuan %d (%s) berhasil dibuat dengan %s.", createdChapter.MeetingNumber, createdChapter.Title, statusNote)
	if createdLessonCount > 0 {
		msg = fmt.Sprintf("Pertemuan %d (%s) beserta 1 modul awal berhasil dibuat (%s).", createdChapter.MeetingNumber, createdChapter.Title, statusNote)
	}
	inertia.Flash(r, "success", msg)

	redirectCourseID := routeCourseID
	if redirectCourseID <= 0 {
		redirectCourseID = form.CourseID
	}
	if redirectCourseID > 0 {
		return web.RedirectRoute("admin.courses.show", "course", redirectCourseID)
	}
	return web.RedirectRoute("admin.curriculums.show", "curriculum", curr.ID)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ChapterUpdateForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.MeetingNumber != chapter.MeetingNumber {
		dup, err := db.Table("chapters").
			Where("curriculum_id", "=", chapter.CurriculumID).
			Where("meeting_number", "=", form.MeetingNumber).
			Where("id", "!=", chapter.ID).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if dup {
			return web.Invalid("meeting_number", fmt.Sprintf("Pertemuan %d sudah digunakan di paket materi ini.", form.MeetingNumber))
		}
	}

	chapter.MeetingNumber = form.MeetingNumber
	chapter.Title = strings.TrimSpace(form.Title)
	chapter.ChapterType = form.ChapterType
	chapter.AllowCodeCopy = form.AllowCodeCopy
	chapter.SortOrder = int32(form.MeetingNumber)
	if err := model.Save(r, &chapter); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", fmt.Sprintf("Pertemuan %d (%s) berhasil diperbarui.", chapter.MeetingNumber, chapter.Title))
	if form.CourseID > 0 {
		return web.RedirectRoute("admin.courses.show", "course", form.CourseID)
	}
	return web.RedirectRoute("admin.curriculums.show", "curriculum", chapter.CurriculumID)
}

func ToggleCodeCopy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ChapterCodeCopyForm]()
	if err != nil {
		return web.Fail(err)
	}

	chapter.AllowCodeCopy = form.AllowCodeCopy
	if err := model.Save(r, &chapter); err != nil {
		return web.Fail(err)
	}

	if chapter.AllowCodeCopy {
		inertia.Flash(r, "success", fmt.Sprintf("Salin kode diizinkan untuk Pertemuan %d (%s).", chapter.MeetingNumber, chapter.Title))
	} else {
		inertia.Flash(r, "success", fmt.Sprintf("Salin kode dinonaktifkan untuk Pertemuan %d (%s) — mahasiswa wajib mengetik mandiri.", chapter.MeetingNumber, chapter.Title))
	}
	if form.CourseID > 0 {
		return web.RedirectRoute("admin.courses.show", "course", form.CourseID)
	}
	return web.RedirectRoute("admin.curriculums.show", "curriculum", chapter.CurriculumID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	courseID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("course_id")), 10, 64)

	lessons, err := model.Query[models.Lesson]().WhereEq("chapter_id", chapter.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, l := range lessons {
		actions.DeleteStoredFile(r, l.AttachmentPath)
	}

	meetingNum := chapter.MeetingNumber
	title := chapter.Title
	currID := chapter.CurriculumID
	if err := model.Delete(r, &chapter); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", fmt.Sprintf("Pertemuan %d (%s) beserta seluruh modulnya berhasil dihapus.", meetingNum, title))
	if courseID > 0 {
		return web.RedirectRoute("admin.courses.show", "course", courseID)
	}
	return web.RedirectRoute("admin.curriculums.show", "curriculum", currID)
}
