package curriculums

import (
	"fmt"
	"regexp"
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

type CurriculumRow struct {
	ID           int64   `json:"id"`
	Slug         string  `json:"slug"`
	Title        string  `json:"title"`
	Description  *string `json:"description"`
	Version      string  `json:"version"`
	ChapterCount int64   `json:"chapter_count"`
	LessonCount  int64   `json:"lesson_count"`
	CourseCount  int64   `json:"course_count"`
}

type CurriculumForm struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Version     string `json:"version"`
}

func (f *CurriculumForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Version, rule.Required, rule.Max(20)),
	)
}

type ChapterDetail struct {
	ID            int64         `json:"id"`
	MeetingNumber int16         `json:"meeting_number"`
	Title         string        `json:"title"`
	ChapterType   string        `json:"chapter_type"`
	AllowCodeCopy bool          `json:"allow_code_copy"`
	Lessons       []LessonBrief `json:"lessons"`
}

type LessonBrief struct {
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

type AIContextForm struct {
	AIContext string `json:"ai_context"`
}

func (f *AIContextForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AIContext, rule.Max(4000)),
	)
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	out := nonSlug.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-")
	return strings.Trim(out, "-")
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[CurriculumRow](r, `
		select cur.id, cur.slug, cur.title, cur.description, cur.version,
		       (select count(*) from chapters ch where ch.curriculum_id = cur.id) as chapter_count,
		       (select count(*) from lessons l join chapters ch on ch.id = l.chapter_id where ch.curriculum_id = cur.id) as lesson_count,
		       (select count(*) from courses co where co.curriculum_id = cur.id) as course_count
		from curriculums cur
		order by cur.id asc
	`)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []CurriculumRow{}
	}
	return inertia.Render("Admin/Curriculums/Index", inertia.Props{
		"curriculums": rows,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CurriculumForm]()
	if err != nil {
		return web.Fail(err)
	}

	slug := slugify(form.Title)
	if slug == "" {
		slug = "paket-materi"
	}
	exists, _ := db.Table("curriculums").Where("slug", "=", slug).Exists(r)
	if exists {
		return web.Invalid("title", "Paket materi dengan nama serupa sudah ada.")
	}

	var desc *string
	if v := strings.TrimSpace(form.Description); v != "" {
		desc = &v
	}
	curr := models.Curriculum{
		Slug:        slug,
		Title:       strings.TrimSpace(form.Title),
		Description: desc,
		Version:     strings.TrimSpace(form.Version),
	}
	if err := model.Create(r, &curr); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Paket materi "+curr.Title+" berhasil dibuat. Tambahkan pertemuan praktik kapan saja sesuai kebutuhan.")
	return web.RedirectRoute("admin.curriculums.show", "curriculum", curr.ID)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	curr, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}

	chapters, err := model.Query[models.Chapter]().
		WhereEq("curriculum_id", curr.ID).
		OrderBy("meeting_number").
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	details := make([]ChapterDetail, 0, len(chapters))
	for _, ch := range chapters {
		rawLessons, err := model.Query[models.Lesson]().
			WhereEq("chapter_id", ch.ID).
			OrderBy("sort_order").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		lessons := make([]LessonBrief, 0, len(rawLessons))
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
			lessons = append(lessons, LessonBrief{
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

		details = append(details, ChapterDetail{
			ID:            ch.ID,
			MeetingNumber: ch.MeetingNumber,
			Title:         ch.Title,
			ChapterType:   ch.ChapterType,
			AllowCodeCopy: ch.AllowCodeCopy,
			Lessons:       lessons,
		})
	}

	return inertia.Render("Admin/Curriculums/Show", inertia.Props{
		"curriculum": curr,
		"chapters":   details,
	})
}

func UpdateContext(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	curr, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AIContextForm]()
	if err != nil {
		return web.Fail(err)
	}

	var ctxPtr *string
	if v := strings.TrimSpace(form.AIContext); v != "" {
		ctxPtr = &v
	}
	curr.AIContext = ctxPtr
	if err := model.Save(r, &curr); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Benang Merah Kurikulum disimpan dan otomatis masuk ke seluruh Prompt AI.")
	return web.RedirectRoute("admin.curriculums.show", "curriculum", curr.ID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	curr, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}

	courseCount, err := db.Table("courses").Where("curriculum_id", "=", curr.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if courseCount > 0 {
		inertia.Flash(r, "error", fmt.Sprintf("Paket materi %s tidak dapat dihapus karena masih dipakai oleh %d mata kuliah. Hapus atau pindahkan mata kuliah tertaut terlebih dahulu.", curr.Title, courseCount))
		return web.RedirectRoute("admin.curriculums.index")
	}

	chapters, _ := model.Query[models.Chapter]().WhereEq("curriculum_id", curr.ID).Get(r)
	for _, ch := range chapters {
		lessons, _ := model.Query[models.Lesson]().WhereEq("chapter_id", ch.ID).Get(r)
		for _, l := range lessons {
			actions.DeleteStoredFile(r, l.AttachmentPath)
		}
	}

	title := curr.Title
	if err := model.Delete(r, &curr); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Paket materi "+title+" beserta seluruh pertemuan dan modulnya berhasil dihapus.")
	return web.RedirectRoute("admin.curriculums.index")
}
