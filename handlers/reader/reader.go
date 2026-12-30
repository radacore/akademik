package reader

import (
	"encoding/json"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SidebarLesson struct {
	ID               int64  `json:"id"`
	Slug             string `json:"slug"`
	Title            string `json:"title"`
	Track            string `json:"track"`
	VerificationType string `json:"verification_type"`
	IsCompleted      bool   `json:"is_completed"`
	IsRequired       bool   `json:"is_required"`
	IsLockedByQuiz   bool   `json:"is_locked_by_quiz"`
}

type SidebarChapter struct {
	ID             int64           `json:"id"`
	MeetingNumber  int16           `json:"meeting_number"`
	Title          string          `json:"title"`
	ChapterType    string          `json:"chapter_type"`
	IsUnlocked     bool            `json:"is_unlocked"`
	CompletedCount int             `json:"completed_count"`
	TotalCount     int             `json:"total_count"`
	Lessons        []SidebarLesson `json:"lessons"`
}

type PublicQuizQuestion struct {
	ID           int64               `json:"id"`
	QuestionText string              `json:"question_text"`
	Options      []models.QuizOption `json:"options"`
}

type flatLessonRow struct {
	ChapterID        int64   `json:"chapter_id"`
	MeetingNumber    int16   `json:"meeting_number"`
	ChapterTitle     string  `json:"chapter_title"`
	ChapterType      string  `json:"chapter_type"`
	AllowCodeCopy    bool    `json:"allow_code_copy"`
	IsUnlocked       bool    `json:"is_unlocked"`
	LessonID         int64   `json:"lesson_id"`
	Slug             string  `json:"slug"`
	Title            string  `json:"title"`
	ContentMD        string  `json:"content_md"`
	AttachmentPath   *string `json:"attachment_path"`
	AttachmentName   *string `json:"attachment_name"`
	Track            string  `json:"track"`
	VerificationType string  `json:"verification_type"`
	CheckpointPrompt *string `json:"checkpoint_prompt"`
	MinQuizScore     int16   `json:"min_quiz_score"`
	EstimatedMinutes int16   `json:"estimated_minutes"`
	IsCompleted      bool    `json:"is_completed"`
	AttemptsCount    int32   `json:"attempts_count"`
}

func Show(r *web.Request) *web.Response {
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.AccessCourse(&course)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	classroom, _ := model.Find[models.Classroom](r, course.ClassroomID)

	rows, err := db.Select[flatLessonRow](r, `
		select ch.id as chapter_id,
		       ch.meeting_number,
		       ch.title as chapter_title,
		       ch.chapter_type,
		       ch.allow_code_copy,
		       coalesce(ccs.is_unlocked, true) as is_unlocked,
		       l.id as lesson_id,
		       l.slug,
		       l.title,
		       l.content_md,
		       l.attachment_path,
		       l.attachment_name,
		       l.track,
		       l.verification_type,
		       l.checkpoint_prompt,
		       l.min_quiz_score,
		       l.estimated_minutes,
		       coalesce(lp.is_completed, false) as is_completed,
		       coalesce(lp.attempts_count, 0) as attempts_count
		from chapters ch
		join lessons l on l.chapter_id = ch.id
		left join course_chapter_states ccs on ccs.course_id = ? and ccs.chapter_id = ch.id
		left join lesson_progress lp on lp.course_id = ? and lp.user_id = ? and lp.lesson_id = l.id
		where ch.curriculum_id = ?
		order by ch.sort_order asc, ch.meeting_number asc, l.sort_order asc, l.id asc
	`, course.ID, course.ID, user.ID, course.CurriculumID)
	if err != nil {
		return web.Fail(err)
	}

	if len(rows) == 0 {
		return inertia.Render("Reader/Show", inertia.Props{
			"course":    course,
			"classroom": classroom,
			"chapters":  []SidebarChapter{},
			"lesson":    nil,
			"questions": []PublicQuizQuestion{},
			"progress":  actions.CourseProgressSummary{},
			"allLocked": false,
		})
	}

	requestedLessonParam := r.PathValue("lesson")
	activeIdx := -1
	if requestedLessonParam != "" {
		for i, row := range rows {
			if row.Slug == requestedLessonParam || fmtInt(row.LessonID) == requestedLessonParam {
				activeIdx = i
				break
			}
		}
	}
	if activeIdx < 0 {
		for i, row := range rows {
			isReq := course.CurriculumTrack == models.TrackFull || row.Track == models.LessonTrackCore
			if isReq && !row.IsCompleted && (row.IsUnlocked || user.IsLecturer()) {
				activeIdx = i
				break
			}
		}
	}
	if activeIdx < 0 {
		// Fall back to the first unlocked lesson for students if all required ones are done
		for i, row := range rows {
			if row.IsUnlocked || user.IsLecturer() {
				activeIdx = i
				break
			}
		}
	}
	if activeIdx < 0 {
		if !user.IsLecturer() {
			prog, _ := actions.CalculateCourseProgress(r, user.ID, course)
			return inertia.Render("Reader/Show", inertia.Props{
				"course":    course,
				"classroom": classroom,
				"chapters":  []SidebarChapter{},
				"lesson":    nil,
				"questions": []PublicQuizQuestion{},
				"progress":  prog,
				"allLocked": true,
			})
		}
		activeIdx = 0
	}

	// Compute per-lesson sequential quiz lock (only active for students when course.RequireQuizToAdvance is true)
	lockedByQuiz := make([]bool, len(rows))
	if course.RequireQuizToAdvance && !user.IsLecturer() {
		blocked := false
		for i, row := range rows {
			lockedByQuiz[i] = blocked
			isReq := course.CurriculumTrack == models.TrackFull || row.Track == models.LessonTrackCore
			if isReq && !row.IsCompleted {
				blocked = true
			}
		}
	}

	active := rows[activeIdx]
	if !active.IsUnlocked && !user.IsLecturer() {
		inertia.Flash(r, "error", "Pertemuan ini belum dibuka oleh dosen pengampu.")
		return web.RedirectRoute("dashboard")
	}
	if lockedByQuiz[activeIdx] {
		inertia.Flash(r, "error", "Selesaikan Mini Kuis / Checkpoint pada modul sebelumnya terlebih dahulu untuk membuka modul ini.")
		for i, row := range rows {
			if !lockedByQuiz[i] && !row.IsCompleted && row.IsUnlocked {
				return web.Redirect("/courses/" + fmtInt(course.ID) + "/learn/" + row.Slug)
			}
		}
		return web.Redirect("/courses/" + fmtInt(course.ID) + "/learn/" + rows[0].Slug)
	}

	if user.IsStudent() {
		_ = actions.TouchLessonOpened(r, user.ID, course.ID, active.LessonID)
	}

	chaptersMap := make(map[int64]int)
	sidebarChapters := make([]SidebarChapter, 0)
	for i, row := range rows {
		idx, exists := chaptersMap[row.ChapterID]
		if !exists {
			idx = len(sidebarChapters)
			chaptersMap[row.ChapterID] = idx
			sidebarChapters = append(sidebarChapters, SidebarChapter{
				ID:            row.ChapterID,
				MeetingNumber: row.MeetingNumber,
				Title:         row.ChapterTitle,
				ChapterType:   row.ChapterType,
				IsUnlocked:    row.IsUnlocked,
				Lessons:       []SidebarLesson{},
			})
		}
		isReq := course.CurriculumTrack == models.TrackFull || row.Track == models.LessonTrackCore
		sidebarChapters[idx].Lessons = append(sidebarChapters[idx].Lessons, SidebarLesson{
			ID:               row.LessonID,
			Slug:             row.Slug,
			Title:            row.Title,
			Track:            row.Track,
			VerificationType: row.VerificationType,
			IsCompleted:      row.IsCompleted,
			IsRequired:       isReq,
			IsLockedByQuiz:   lockedByQuiz[i],
		})
		if isReq {
			sidebarChapters[idx].TotalCount++
			if row.IsCompleted {
				sidebarChapters[idx].CompletedCount++
			}
		}
	}

	rawQuestions, err := model.Query[models.QuizQuestion]().
		WhereEq("lesson_id", active.LessonID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	publicQuestions := make([]PublicQuizQuestion, 0, len(rawQuestions))
	for _, q := range rawQuestions {
		var opts []models.QuizOption
		_ = json.Unmarshal([]byte(q.OptionsJSON), &opts)
		publicQuestions = append(publicQuestions, PublicQuizQuestion{
			ID:           q.ID,
			QuestionText: q.QuestionText,
			Options:      opts,
		})
	}

	var prevLesson, nextLesson map[string]any
	if activeIdx > 0 {
		p := rows[activeIdx-1]
		if p.IsUnlocked || user.IsLecturer() {
			prevLesson = map[string]any{"id": p.LessonID, "slug": p.Slug, "title": p.Title}
		}
	}
	if activeIdx+1 < len(rows) {
		n := rows[activeIdx+1]
		if n.IsUnlocked || user.IsLecturer() {
			nextLesson = map[string]any{"id": n.LessonID, "slug": n.Slug, "title": n.Title}
		}
	}

	prog, err := actions.CalculateCourseProgress(r, user.ID, course)
	if err != nil {
		return web.Fail(err)
	}

	var lastVerification any
	if v := r.Session().Get("verification_result"); v != nil {
		lastVerification = v
		r.Session().Forget("verification_result")
	}

	return inertia.Render("Reader/Show", inertia.Props{
		"course":    course,
		"classroom": classroom,
		"chapters":  sidebarChapters,
		"lesson": map[string]any{
			"id":                active.LessonID,
			"chapter_id":        active.ChapterID,
			"meeting_number":    active.MeetingNumber,
			"chapter_title":     active.ChapterTitle,
			"allow_code_copy":   active.AllowCodeCopy,
			"slug":              active.Slug,
			"title":             active.Title,
			"content_md":        active.ContentMD,
			"attachment_path":   active.AttachmentPath,
			"attachment_name":   active.AttachmentName,
			"track":             active.Track,
			"verification_type": active.VerificationType,
			"checkpoint_prompt": active.CheckpointPrompt,
			"min_quiz_score":    active.MinQuizScore,
			"estimated_minutes": active.EstimatedMinutes,
			"is_completed":      active.IsCompleted,
			"attempts_count":    active.AttemptsCount,
		},
		"questions":        publicQuestions,
		"progress":         prog,
		"prevLesson":       prevLesson,
		"nextLesson":       nextLesson,
		"lastVerification": lastVerification,
	})
}

func Playground(r *web.Request) *web.Response {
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
	classroom, _ := model.Find[models.Classroom](r, course.ClassroomID)

	return inertia.Render("Reader/Playground", inertia.Props{
		"course": map[string]any{
			"id":    course.ID,
			"title": course.Title,
		},
		"classroom": classroom,
		"lesson": map[string]any{
			"id":             lesson.ID,
			"slug":           lesson.Slug,
			"title":          lesson.Title,
			"meeting_number": chapter.MeetingNumber,
			"chapter_title":  chapter.Title,
			"content_md":     lesson.ContentMD,
		},
	})
}

func fmtInt(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
