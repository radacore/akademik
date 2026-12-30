package courses

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type CourseListRow struct {
	ID              int64   `json:"id"`
	Code            *string `json:"code"`
	Title           string  `json:"title"`
	ScheduleText    *string `json:"schedule_text"`
	CurriculumTrack string  `json:"curriculum_track"`
	IsPublished     bool    `json:"is_published"`
	ClassroomID     int64   `json:"classroom_id"`
	ClassroomCode   string  `json:"classroom_code"`
	StudyProgram    string  `json:"study_program"`
	CurriculumID    int64   `json:"curriculum_id"`
	CurriculumTitle string  `json:"curriculum_title"`
	StudentCount    int64   `json:"student_count"`
	ChapterCount    int64   `json:"chapter_count"`
}

type CourseForm struct {
	ClassroomID          int64  `json:"classroom_id"`
	CurriculumID         int64  `json:"curriculum_id"`
	CreateNewCurriculum  bool   `json:"create_new_curriculum"`
	NewCurriculumTitle   string `json:"new_curriculum_title"`
	NewCurriculumVersion string `json:"new_curriculum_version"`
	Code                 string `json:"code"`
	Title                string `json:"title"`
	ScheduleText         string `json:"schedule_text"`
	CurriculumTrack      string `json:"curriculum_track"`
	CommunityLink        string `json:"community_link"`
	ShowLeaderboard      bool   `json:"show_leaderboard"`
	IsPublished          bool   `json:"is_published"`
	RequireQuizToAdvance bool   `json:"require_quiz_to_advance"`
}

func (f *CourseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClassroomID, rule.Required, rule.Min(1)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.CurriculumTrack, rule.Required, rule.In(models.TrackCore, models.TrackFull)),
	)
}

var (
	nonSlugChars                 = regexp.MustCompile(`[^a-z0-9]+`)
	errDuplicateCourseCurriculum = errors.New("paket materi sudah ditautkan pada kelas tersebut")
)

func makeUniqueCurriculumSlug(ctx context.Context, title string) string {
	base := strings.Trim(nonSlugChars.ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), "-"), "-")
	if base == "" {
		base = "kurikulum"
	}
	candidate := base
	for i := 2; i < 100; i++ {
		exists, err := db.Table("curriculums").Where("slug", "=", candidate).Exists(ctx)
		if err != nil || !exists {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
	return fmt.Sprintf("%s-%d", base, time.Now().Unix())
}

type ChapterLessonBrief struct {
	ID               int64    `json:"id"`
	Slug             string   `json:"slug"`
	Title            string   `json:"title"`
	Track            string   `json:"track"`
	VerificationType string   `json:"verification_type"`
	CheckpointPrompt *string  `json:"checkpoint_prompt"`
	MinQuizScore     int16    `json:"min_quiz_score"`
	QuizCount        int64    `json:"quiz_count"`
	QuizQuestions    []string `json:"quiz_questions"`
	HasContent       bool     `json:"has_content"`
	EstimatedMinutes int16    `json:"estimated_minutes"`
}

type ChapterControlRow struct {
	ChapterID     int64                `json:"chapter_id"`
	MeetingNumber int16                `json:"meeting_number"`
	Title         string               `json:"title"`
	ChapterType   string               `json:"chapter_type"`
	AllowCodeCopy bool                 `json:"allow_code_copy"`
	LessonCount   int64                `json:"lesson_count"`
	IsUnlocked    bool                 `json:"is_unlocked"`
	Lessons       []ChapterLessonBrief `json:"lessons"`
}

type chapterControlQueryRow struct {
	ChapterID     int64  `json:"chapter_id"`
	MeetingNumber int16  `json:"meeting_number"`
	Title         string `json:"title"`
	ChapterType   string `json:"chapter_type"`
	AllowCodeCopy bool   `json:"allow_code_copy"`
	LessonCount   int64  `json:"lesson_count"`
	IsUnlocked    bool   `json:"is_unlocked"`
}

type StudentProgressRow struct {
	UserID            int64      `json:"user_id"`
	NIM               string     `json:"nim"`
	Name              string     `json:"name"`
	CompletedRequired int        `json:"completed_required"`
	TotalRequired     int        `json:"total_required"`
	BonusCompleted    int        `json:"bonus_completed"`
	Percent           int        `json:"percent"`
	TotalAttempts     int64      `json:"total_attempts"`
	HasShowcase       bool       `json:"has_showcase"`
	LastLoginAt       *time.Time `json:"last_login_at"`
}

type CreateQuery struct {
	ClassroomID int64 `query:"classroom_id"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[CourseListRow](r, `
		select co.id, co.code, co.title, co.schedule_text, co.curriculum_track, co.is_published,
		       cl.id as classroom_id, cl.code as classroom_code, cl.study_program,
		       cur.id as curriculum_id, cur.title as curriculum_title,
		       (select count(*) from users u where u.classroom_id = cl.id and u.role = 'student') as student_count,
		       (select count(*) from chapters ch where ch.curriculum_id = cur.id) as chapter_count
		from courses co
		join classrooms cl on cl.id = co.classroom_id
		join curriculums cur on cur.id = co.curriculum_id
		order by cl.cohort_year asc, cl.code asc, co.id asc
	`)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []CourseListRow{}
	}

	return inertia.Render("Admin/Courses/Index", inertia.Props{
		"courses": rows,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	q, _ := r.Query[CreateQuery]()
	classes, _ := model.Query[models.Classroom]().OrderBy("cohort_year").OrderBy("code").Get(r)
	curriculums, _ := model.Query[models.Curriculum]().OrderBy("id").Get(r)

	return inertia.Render("Admin/Courses/Form", inertia.Props{
		"course":              nil,
		"classes":             classes,
		"curriculums":         curriculums,
		"selectedClassroomID": q.ClassroomID,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CourseForm]()
	if err != nil {
		return web.Fail(err)
	}

	if !form.CreateNewCurriculum && form.CurriculumID <= 0 {
		return web.Invalid("curriculum_id", "Pilih paket materi yang ada atau pilih opsi buat paket materi baru.")
	}

	var course models.Course
	err = db.Transaction(r, func(tx context.Context) error {
		curriculumID := form.CurriculumID

		if form.CreateNewCurriculum {
			currTitle := strings.TrimSpace(form.NewCurriculumTitle)
			if currTitle == "" {
				currTitle = "Paket Materi " + strings.TrimSpace(form.Title)
			}
			version := strings.TrimSpace(form.NewCurriculumVersion)
			if version == "" {
				version = "2026.1"
			}
			desc := "Paket materi praktik per pertemuan untuk mata kuliah " + strings.TrimSpace(form.Title) + "."
			curr := models.Curriculum{
				Slug:        makeUniqueCurriculumSlug(tx, currTitle),
				Title:       currTitle,
				Description: &desc,
				Version:     version,
			}
			if err := model.Create(tx, &curr); err != nil {
				return err
			}
			curriculumID = curr.ID
		} else {
			exists, err := db.Table("courses").
				Where("classroom_id", "=", form.ClassroomID).
				Where("curriculum_id", "=", curriculumID).
				Exists(tx)
			if err != nil {
				return err
			}
			if exists {
				return errDuplicateCourseCurriculum
			}
		}

		var codePtr, schedPtr, commPtr *string
		if v := strings.TrimSpace(form.Code); v != "" {
			codePtr = &v
		}
		if v := strings.TrimSpace(form.ScheduleText); v != "" {
			schedPtr = &v
		}
		if v := strings.TrimSpace(form.CommunityLink); v != "" {
			commPtr = &v
		}

		course = models.Course{
			ClassroomID:          form.ClassroomID,
			CurriculumID:         curriculumID,
			LecturerID:           models.CurrentUser(r).ID,
			Code:                 codePtr,
			Title:                strings.TrimSpace(form.Title),
			ScheduleText:         schedPtr,
			CurriculumTrack:      form.CurriculumTrack,
			CommunityLink:        commPtr,
			ShowLeaderboard:      true,
			IsPublished:          true,
			RequireQuizToAdvance: form.RequireQuizToAdvance,
		}
		if err := model.Create(tx, &course); err != nil {
			return err
		}

		chapters, err := model.Query[models.Chapter]().WhereEq("curriculum_id", course.CurriculumID).Get(tx)
		if err != nil {
			return err
		}
		for _, ch := range chapters {
			st := models.CourseChapterState{
				CourseID:   course.ID,
				ChapterID:  ch.ID,
				IsUnlocked: true,
			}
			if err := model.Create(tx, &st); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errDuplicateCourseCurriculum) {
			return web.Invalid("curriculum_id", "Paket materi ini sudah ditautkan pada kelas tersebut.")
		}
		return web.Fail(err)
	}

	if form.CreateNewCurriculum {
		inertia.Flash(r, "success", "Mata kuliah "+course.Title+" berhasil dibuat. Tambahkan pertemuan praktik kapan saja saat dibutuhkan.")
	} else {
		inertia.Flash(r, "success", "Mata kuliah "+course.Title+" berhasil dibuat dan ditautkan ke paket materi.")
	}
	return web.RedirectRoute("admin.courses.show", "course", course.ID)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	classroom, _ := model.Find[models.Classroom](r, course.ClassroomID)
	curriculum, _ := model.Find[models.Curriculum](r, course.CurriculumID)

	rawChapters, err := db.Select[chapterControlQueryRow](r, `
		select ch.id as chapter_id, ch.meeting_number, ch.title, ch.chapter_type, ch.allow_code_copy,
		       (select count(*) from lessons l where l.chapter_id = ch.id) as lesson_count,
		       coalesce(ccs.is_unlocked, true) as is_unlocked
		from chapters ch
		left join course_chapter_states ccs on ccs.course_id = ? and ccs.chapter_id = ch.id
		where ch.curriculum_id = ?
		order by ch.meeting_number asc, ch.sort_order asc
	`, course.ID, course.CurriculumID)
	if err != nil {
		return web.Fail(err)
	}

	chapters := make([]ChapterControlRow, 0, len(rawChapters))
	for _, ch := range rawChapters {
		rawLessons, err := model.Query[models.Lesson]().
			WhereEq("chapter_id", ch.ChapterID).
			OrderBy("sort_order").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		lessons := make([]ChapterLessonBrief, 0, len(rawLessons))
		for _, l := range rawLessons {
			qs, _ := model.Query[models.QuizQuestion]().
				WhereEq("lesson_id", l.ID).
				OrderBy("sort_order").
				OrderBy("id").
				Get(r)
			qTexts := make([]string, 0, len(qs))
			for _, q := range qs {
				qTexts = append(qTexts, q.QuestionText)
			}
			lessons = append(lessons, ChapterLessonBrief{
				ID:               l.ID,
				Slug:             l.Slug,
				Title:            l.Title,
				Track:            l.Track,
				VerificationType: l.VerificationType,
				CheckpointPrompt: l.CheckpointPrompt,
				MinQuizScore:     l.MinQuizScore,
				QuizCount:        int64(len(qs)),
				QuizQuestions:    qTexts,
				HasContent:       actions.HasRealLessonContent(l.ContentMD),
				EstimatedMinutes: l.EstimatedMinutes,
			})
		}
		chapters = append(chapters, ChapterControlRow{
			ChapterID:     ch.ChapterID,
			MeetingNumber: ch.MeetingNumber,
			Title:         ch.Title,
			ChapterType:   ch.ChapterType,
			AllowCodeCopy: ch.AllowCodeCopy,
			LessonCount:   int64(len(lessons)),
			IsUnlocked:    ch.IsUnlocked,
			Lessons:       lessons,
		})
	}

	// Find sibling classes sharing the same curriculum
	type sharedClassRow struct {
		CourseID      int64  `json:"course_id"`
		CourseTitle   string `json:"course_title"`
		ClassroomCode string `json:"classroom_code"`
	}
	sharedClasses, _ := db.Select[sharedClassRow](r, `
		select co.id as course_id, co.title as course_title, cl.code as classroom_code
		from courses co
		join classrooms cl on cl.id = co.classroom_id
		where co.curriculum_id = ? and co.id != ?
		order by cl.code asc
	`, course.CurriculumID, course.ID)
	if sharedClasses == nil {
		sharedClasses = []sharedClassRow{}
	}

	students, err := model.Query[models.User]().
		WhereEq("classroom_id", course.ClassroomID).
		WhereEq("role", models.RoleStudent).
		OrderBy("nim").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	progressRows := make([]StudentProgressRow, 0, len(students))
	for _, st := range students {
		prog, err := actions.CalculateCourseProgress(r, st.ID, course)
		if err != nil {
			return web.Fail(err)
		}
		attempts, _ := db.Table("quiz_attempts").
			Where("user_id", "=", st.ID).
			Where("course_id", "=", course.ID).
			Count(r)
		nim := st.Username
		if st.NIM != nil {
			nim = *st.NIM
		}
		progressRows = append(progressRows, StudentProgressRow{
			UserID:            st.ID,
			NIM:               nim,
			Name:              st.Name,
			CompletedRequired: prog.CompletedRequired,
			TotalRequired:     prog.TotalRequired,
			BonusCompleted:    prog.BonusCompleted,
			Percent:           prog.Percent,
			TotalAttempts:     int64(attempts),
			HasShowcase:       prog.HasShowcase,
			LastLoginAt:       st.LastLoginAt,
		})
	}

	return inertia.Render("Admin/Courses/Show", inertia.Props{
		"course":          course,
		"classroom":       classroom,
		"curriculum":      curriculum,
		"chapters":        chapters,
		"sharedClasses":   sharedClasses,
		"studentProgress": progressRows,
	})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	classes, _ := model.Query[models.Classroom]().OrderBy("cohort_year").OrderBy("code").Get(r)
	curriculums, _ := model.Query[models.Curriculum]().OrderBy("id").Get(r)

	return inertia.Render("Admin/Courses/Form", inertia.Props{
		"course":              course,
		"classes":             classes,
		"curriculums":         curriculums,
		"selectedClassroomID": course.ClassroomID,
	})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CourseForm]()
	if err != nil {
		return web.Fail(err)
	}

	var codePtr, schedPtr, commPtr *string
	if v := strings.TrimSpace(form.Code); v != "" {
		codePtr = &v
	}
	if v := strings.TrimSpace(form.ScheduleText); v != "" {
		schedPtr = &v
	}
	if v := strings.TrimSpace(form.CommunityLink); v != "" {
		commPtr = &v
	}

	course.ClassroomID = form.ClassroomID
	course.CurriculumID = form.CurriculumID
	course.Code = codePtr
	course.Title = strings.TrimSpace(form.Title)
	course.ScheduleText = schedPtr
	course.CurriculumTrack = form.CurriculumTrack
	course.CommunityLink = commPtr
	course.ShowLeaderboard = form.ShowLeaderboard
	course.IsPublished = form.IsPublished
	course.RequireQuizToAdvance = form.RequireQuizToAdvance
	if err := model.Save(r, &course); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Pengaturan mata kuliah berhasil diperbarui.")
	return web.RedirectRoute("admin.courses.show", "course", course.ID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &course); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Mata kuliah berhasil dihapus.")
	return web.RedirectRoute("admin.courses.index")
}
