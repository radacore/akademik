package lessons

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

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

type LessonStoreForm struct {
	Title            string `json:"title"`
	Track            string `json:"track"`
	VerificationType string `json:"verification_type"`
	CheckpointPrompt string `json:"checkpoint_prompt"`
	MinQuizScore     int16  `json:"min_quiz_score"`
	EstimatedMinutes int16  `json:"estimated_minutes"`
	CourseID         int64  `json:"course_id"`
	OpenEditor       bool   `json:"open_editor"`
}

func (f *LessonStoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Track, rule.In("", models.LessonTrackCore, models.LessonTrackExtension)),
		rule.Field(&f.VerificationType, rule.In("", models.VerifyQuiz, models.VerifyCheckpoint, models.VerifyNone)),
	)
}

type LessonRedirectQuery struct {
	CourseID int64 `query:"course_id"`
}

var nonLessonSlugRx = regexp.MustCompile(`[^a-z0-9]+`)

func makeUniqueLessonSlug(r *web.Request, chapter models.Chapter, title string, excludeLessonID int64) string {
	base := strings.Trim(nonLessonSlugRx.ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), "-"), "-")
	if base == "" {
		base = "modul"
	}
	if len(base) > 80 {
		base = strings.Trim(base[:80], "-")
	}
	prefix := fmt.Sprintf("p%d-%s", chapter.MeetingNumber, base)
	candidate := prefix
	for i := 2; i < 100; i++ {
		q := db.Table("lessons").
			Where("chapter_id", "=", chapter.ID).
			Where("slug", "=", candidate)
		if excludeLessonID > 0 {
			q = q.Where("id", "!=", excludeLessonID)
		}
		exists, err := q.Exists(r)
		if err != nil || !exists {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", prefix, i)
	}
	return candidate
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[LessonStoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	track := strings.TrimSpace(form.Track)
	if track == "" {
		track = models.LessonTrackCore
	}
	verif := strings.TrimSpace(form.VerificationType)
	if verif == "" {
		verif = models.VerifyCheckpoint
	}
	var promptPtr *string
	if v := strings.TrimSpace(form.CheckpointPrompt); v != "" {
		promptPtr = &v
	}
	minScore := form.MinQuizScore
	if minScore <= 0 || minScore > 100 {
		minScore = 100
	}
	est := form.EstimatedMinutes
	if est <= 0 {
		est = 35
	}

	existingCount, _ := db.Table("lessons").Where("chapter_id", "=", chapter.ID).Count(r)
	title := strings.TrimSpace(form.Title)
	placeholder := fmt.Sprintf("## %s\n\nModul ini siap diisi melalui fitur **Import Markdown (.md)** atau tulis langsung di editor.", title)

	lesson := models.Lesson{
		ChapterID:        chapter.ID,
		Slug:             makeUniqueLessonSlug(r, chapter, title, 0),
		Title:            title,
		ContentMD:        placeholder,
		Track:            track,
		VerificationType: verif,
		CheckpointPrompt: promptPtr,
		MinQuizScore:     minScore,
		EstimatedMinutes: est,
		SortOrder:        int32(existingCount) + 1,
	}
	if err := model.Create(r, &lesson); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", fmt.Sprintf("Modul %s berhasil ditambahkan ke Pertemuan %d.", lesson.Title, chapter.MeetingNumber))
	if form.OpenEditor {
		return web.RedirectRoute("admin.lessons.edit", "lesson", lesson.ID)
	}
	if form.CourseID > 0 {
		return web.RedirectRoute("admin.courses.show", "course", form.CourseID)
	}
	return web.RedirectRoute("admin.curriculums.show", "curriculum", chapter.CurriculumID)
}

type LessonEditForm struct {
	Title            string `json:"title"`
	ContentMD        string `json:"content_md"`
	Track            string `json:"track"`
	VerificationType string `json:"verification_type"`
	CheckpointPrompt string `json:"checkpoint_prompt"`
	MinQuizScore     int16  `json:"min_quiz_score"`
	EstimatedMinutes int16  `json:"estimated_minutes"`
}

func (f *LessonEditForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.ContentMD, rule.Required),
		rule.Field(&f.Track, rule.Required, rule.In(models.LessonTrackCore, models.LessonTrackExtension)),
		rule.Field(&f.VerificationType, rule.Required, rule.In(models.VerifyQuiz, models.VerifyCheckpoint, models.VerifyNone)),
	)
}

type QuizQuestionView struct {
	ID           int64               `json:"id"`
	QuestionText string              `json:"question_text"`
	Options      []models.QuizOption `json:"options"`
	CorrectKey   string              `json:"correct_key"`
	Explanation  string              `json:"explanation"`
}

type SiblingLessonView struct {
	ID               int64  `json:"id"`
	Slug             string `json:"slug"`
	Title            string `json:"title"`
	Track            string `json:"track"`
	VerificationType string `json:"verification_type"`
	ContentSummary   string `json:"content_summary"`
}

type ChapterNeighborView struct {
	MeetingNumber int16  `json:"meeting_number"`
	Title         string `json:"title"`
}

type LinkedCoursePreview struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	ClassroomCode string `json:"classroom_code"`
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}
	chapter, _ := model.Find[models.Chapter](r, lesson.ChapterID)
	curr, _ := model.Find[models.Curriculum](r, chapter.CurriculumID)

	rawSiblings, _ := model.Query[models.Lesson]().
		WhereEq("chapter_id", lesson.ChapterID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	siblings := make([]SiblingLessonView, 0, len(rawSiblings))
	for _, s := range rawSiblings {
		siblings = append(siblings, SiblingLessonView{
			ID:               s.ID,
			Slug:             s.Slug,
			Title:            s.Title,
			Track:            s.Track,
			VerificationType: s.VerificationType,
			ContentSummary:   actions.BuildLessonContextSummary(s.ContentMD),
		})
	}

	allChapters, _ := model.Query[models.Chapter]().
		WhereEq("curriculum_id", chapter.CurriculumID).
		OrderBy("sort_order").
		OrderBy("meeting_number").
		Get(r)
	var prevChapter, nextChapter *ChapterNeighborView
	curChapterIdx := -1
	for idx, ch := range allChapters {
		if ch.ID == chapter.ID {
			curChapterIdx = idx
			break
		}
	}
	if curChapterIdx >= 0 {
		for idx := curChapterIdx - 1; idx >= 0; idx-- {
			p := allChapters[idx]
			if has, _ := model.Query[models.Lesson]().WhereEq("chapter_id", p.ID).Exists(r); has {
				prevChapter = &ChapterNeighborView{MeetingNumber: p.MeetingNumber, Title: p.Title}
				break
			}
		}
		for idx := curChapterIdx + 1; idx < len(allChapters); idx++ {
			n := allChapters[idx]
			if has, _ := model.Query[models.Lesson]().WhereEq("chapter_id", n.ID).Exists(r); has {
				nextChapter = &ChapterNeighborView{MeetingNumber: n.MeetingNumber, Title: n.Title}
				break
			}
		}
	}

	rawCourses, _ := model.Query[models.Course]().
		WhereEq("curriculum_id", chapter.CurriculumID).
		OrderBy("id").
		Get(r)
	linkedCourses := make([]LinkedCoursePreview, 0, len(rawCourses))
	for _, co := range rawCourses {
		clsCode := ""
		if cls, clsErr := model.Find[models.Classroom](r, co.ClassroomID); clsErr == nil {
			clsCode = cls.Code
		}
		linkedCourses = append(linkedCourses, LinkedCoursePreview{
			ID:            co.ID,
			Title:         co.Title,
			ClassroomCode: clsCode,
		})
	}

	rawQuestions, _ := model.Query[models.QuizQuestion]().
		WhereEq("lesson_id", lesson.ID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)

	questions := make([]QuizQuestionView, 0, len(rawQuestions))
	for _, q := range rawQuestions {
		var opts []models.QuizOption
		_ = json.Unmarshal([]byte(q.OptionsJSON), &opts)
		exp := ""
		if q.Explanation != nil {
			exp = *q.Explanation
		}
		questions = append(questions, QuizQuestionView{
			ID:           q.ID,
			QuestionText: q.QuestionText,
			Options:      opts,
			CorrectKey:   q.CorrectKey,
			Explanation:  exp,
		})
	}

	return inertia.Render("Admin/Curriculums/EditLesson", inertia.Props{
		"curriculum":      curr,
		"chapter":         chapter,
		"lesson":          lesson,
		"questions":       questions,
		"sibling_lessons": siblings,
		"linked_courses":  linkedCourses,
		"prev_chapter":    prevChapter,
		"next_chapter":    nextChapter,
	})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[LessonEditForm]()
	if err != nil {
		return web.Fail(err)
	}

	var promptPtr *string
	if v := strings.TrimSpace(form.CheckpointPrompt); v != "" {
		promptPtr = &v
	}
	minScore := form.MinQuizScore
	if minScore <= 0 || minScore > 100 {
		minScore = 100
	}
	est := form.EstimatedMinutes
	if est <= 0 {
		est = 20
	}

	chapter, _ := model.Find[models.Chapter](r, lesson.ChapterID)

	lesson.Title = strings.TrimSpace(form.Title)
	lesson.Slug = makeUniqueLessonSlug(r, chapter, lesson.Title, lesson.ID)
	lesson.ContentMD = form.ContentMD
	lesson.Track = form.Track
	lesson.VerificationType = form.VerificationType
	lesson.CheckpointPrompt = promptPtr
	lesson.MinQuizScore = minScore
	lesson.EstimatedMinutes = est

	if err := model.Save(r, &lesson); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Materi modul "+lesson.Title+" berhasil disimpan (URL: "+lesson.Slug+") dan langsung berlaku untuk semua kelas yang terhubung.")
	return web.RedirectRoute("admin.curriculums.show", "curriculum", chapter.CurriculumID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}
	courseID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("course_id")), 10, 64)
	chapter, _ := model.Find[models.Chapter](r, lesson.ChapterID)
	title := lesson.Title
	actions.DeleteStoredFile(r, lesson.AttachmentPath)
	if err := model.Delete(r, &lesson); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Modul "+title+" berhasil dihapus dari Pertemuan "+strings.TrimSpace(fmtInt(int64(chapter.MeetingNumber)))+".")
	if courseID > 0 {
		return web.RedirectRoute("admin.courses.show", "course", courseID)
	}
	return web.RedirectRoute("admin.curriculums.show", "curriculum", chapter.CurriculumID)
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
