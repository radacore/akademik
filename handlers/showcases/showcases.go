package showcases

import (
	"encoding/json"
	"errors"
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

type ListFilters struct {
	ClassroomID   int64  `query:"classroom_id"`
	MeetingNumber int16  `query:"meeting_number"`
	Status        string `query:"status"`
	Q             string `query:"q"`
}

type ShowcaseRow struct {
	ID               int64     `json:"id"`
	UserID           int64     `json:"user_id"`
	StudentName      string    `json:"student_name"`
	StudentNIM       *string   `json:"student_nim"`
	ClassroomID      int64     `json:"classroom_id"`
	ClassroomCode    string    `json:"classroom_code"`
	CourseID         int64     `json:"course_id"`
	CourseTitle      string    `json:"course_title"`
	ChapterID        *int64    `json:"chapter_id"`
	MeetingNumber    *int16    `json:"meeting_number"`
	ChapterTitle     *string   `json:"chapter_title"`
	ProjectType      string    `json:"project_type"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	TeamMembers      *string   `json:"team_members"`
	DemoURL          string    `json:"demo_url"`
	RepoURL          string    `json:"repo_url"`
	ThumbnailPath    *string   `json:"thumbnail_path"`
	TechTags         string    `json:"tech_tags"`
	Status           string    `json:"status"`
	LecturerFeedback *string   `json:"lecturer_feedback"`
	CreatedAt        time.Time `json:"created_at"`
}

type ChapterOption struct {
	ID            int64  `json:"id"`
	CourseID      int64  `json:"course_id"`
	MeetingNumber int16  `json:"meeting_number"`
	Title         string `json:"title"`
}

type StoreShowcaseForm struct {
	CourseID    int64       `json:"course_id"`
	ChapterID   int64       `json:"chapter_id"`
	ProjectType string      `json:"project_type"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	TeamMembers string      `json:"team_members"`
	DemoURL     string      `json:"demo_url"`
	RepoURL     string      `json:"repo_url"`
	TechTags    string      `json:"tech_tags"`
	Thumbnail   *web.Upload `json:"thumbnail"`
}

func (f *StoreShowcaseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CourseID, rule.Required, rule.Min(1)),
		rule.Field(&f.ProjectType, rule.Required, rule.In(models.ShowcaseTypeUTS, models.ShowcaseTypeUAS, models.ShowcaseTypePractice)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Required, rule.Max(2000)),
		rule.Field(&f.DemoURL, rule.Max(500)),
		rule.Field(&f.RepoURL, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, _ := r.Query[ListFilters]()

	sql := `
		select s.id, s.user_id, u.name as student_name, u.nim as student_nim,
		       s.classroom_id, cl.code as classroom_code,
		       s.course_id, co.title as course_title,
		       s.chapter_id, ch.meeting_number, ch.title as chapter_title,
		       s.project_type, s.title, s.description, s.team_members,
		       s.demo_url, s.repo_url, s.thumbnail_path, s.tech_tags,
		       s.status, s.lecturer_feedback, s.created_at
		from showcases s
		join users u on u.id = s.user_id
		join classrooms cl on cl.id = s.classroom_id
		join courses co on co.id = s.course_id
		left join chapters ch on ch.id = s.chapter_id
		where 1=1
	`
	var args []any

	if user.IsStudent() {
		if user.ClassroomID != nil {
			sql += " and s.classroom_id = ?"
			args = append(args, *user.ClassroomID)
		} else {
			sql += " and 1=0"
		}
	} else if filters.ClassroomID > 0 {
		sql += " and s.classroom_id = ?"
		args = append(args, filters.ClassroomID)
	}

	if filters.MeetingNumber > 0 {
		sql += " and ch.meeting_number = ?"
		args = append(args, filters.MeetingNumber)
	}

	if st := strings.TrimSpace(filters.Status); st != "" {
		sql += " and s.status = ?"
		args = append(args, st)
	}
	if q := strings.TrimSpace(filters.Q); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		sql += " and (lower(s.title) like ? or lower(u.name) like ? or lower(coalesce(u.nim, '')) like ?)"
		args = append(args, like, like, like)
	}

	sql += " order by case when s.status = 'featured' then 0 else 1 end, s.created_at desc"

	rows, err := db.Select[ShowcaseRow](r, sql, args...)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []ShowcaseRow{}
	}

	classes := []models.Classroom{}
	if user.IsLecturer() {
		classes, _ = model.Query[models.Classroom]().OrderBy("cohort_year").OrderBy("code").Get(r)
	}

	type meetingOpt struct {
		MeetingNumber int16 `json:"meeting_number"`
	}
	var meetingRows []meetingOpt
	if user.IsStudent() && user.ClassroomID != nil {
		meetingRows, _ = db.Select[meetingOpt](r, `
			select distinct ch.meeting_number
			from chapters ch
			join courses co on co.curriculum_id = ch.curriculum_id
			where co.classroom_id = ?
			order by ch.meeting_number asc
		`, *user.ClassroomID)
	} else {
		meetingRows, _ = db.Select[meetingOpt](r, `
			select distinct ch.meeting_number
			from chapters ch
			order by ch.meeting_number asc
		`)
	}
	meetingNumbers := make([]int16, 0, len(meetingRows))
	for _, mr := range meetingRows {
		meetingNumbers = append(meetingNumbers, mr.MeetingNumber)
	}

	return inertia.Render("Showcases/Index", inertia.Props{
		"showcases":       rows,
		"classes":         classes,
		"meeting_numbers": meetingNumbers,
		"filters":         filters,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireStudent()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	courses := []models.Course{}
	chapters := []ChapterOption{}
	if user.ClassroomID != nil {
		courses, _ = model.Query[models.Course]().
			WhereEq("classroom_id", *user.ClassroomID).
			WhereEq("is_published", true).
			OrderBy("id").
			Get(r)
		for _, co := range courses {
			chs, _ := model.Query[models.Chapter]().
				WhereEq("curriculum_id", co.CurriculumID).
				OrderBy("meeting_number").
				OrderBy("sort_order").
				Get(r)
			for _, ch := range chs {
				chapters = append(chapters, ChapterOption{
					ID:            ch.ID,
					CourseID:      co.ID,
					MeetingNumber: ch.MeetingNumber,
					Title:         ch.Title,
				})
			}
		}
	}
	return inertia.Render("Showcases/Create", inertia.Props{
		"courses":  courses,
		"chapters": chapters,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireStudent()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreShowcaseForm]()
	if err != nil {
		return web.Fail(err)
	}

	course, err := model.Find[models.Course](r, form.CourseID)
	if err != nil {
		return web.Invalid("course_id", "Mata kuliah tidak ditemukan.")
	}
	if err := auth.Authorize(r, models.AccessCourse(&course)); err != nil {
		return web.Fail(err)
	}

	demoURL := strings.TrimSpace(form.DemoURL)
	repoURL := strings.TrimSpace(form.RepoURL)

	if demoURL != "" && !strings.HasPrefix(demoURL, "http://") && !strings.HasPrefix(demoURL, "https://") {
		return web.Invalid("demo_url", "URL Live Demo harus diawali http:// atau https://")
	}
	if repoURL != "" && !strings.HasPrefix(repoURL, "http://") && !strings.HasPrefix(repoURL, "https://") {
		return web.Invalid("repo_url", "URL Repository harus diawali http:// atau https://")
	}
	if form.Thumbnail == nil && demoURL == "" {
		return web.Invalid("thumbnail", "Unggah minimal 1 gambar / screenshot hasil karya Anda.")
	}

	var thumbPtr *string
	if form.Thumbnail != nil {
		stored, err := actions.StoreShowcaseThumbnail(r, form.Thumbnail)
		if err != nil {
			if errors.Is(err, actions.ErrImageInvalid) || errors.Is(err, actions.ErrImageTooLarge) {
				return web.Invalid("thumbnail", err.Error())
			}
			return web.Fail(err)
		}
		if stored != "" {
			thumbPtr = &stored
		}
	}

	tags := []string{}
	for _, part := range strings.Split(form.TechTags, ",") {
		if t := strings.TrimSpace(part); t != "" {
			tags = append(tags, t)
		}
	}
	tagsBytes, _ := json.Marshal(tags)

	var teamPtr *string
	if v := strings.TrimSpace(form.TeamMembers); v != "" {
		teamPtr = &v
	}

	var chapterPtr *int64
	if form.ChapterID > 0 {
		ch, chErr := model.Find[models.Chapter](r, form.ChapterID)
		if chErr != nil || ch.CurriculumID != course.CurriculumID {
			return web.Invalid("chapter_id", "Pertemuan tidak valid untuk mata kuliah ini.")
		}
		cid := ch.ID
		chapterPtr = &cid
	}

	user := models.CurrentUser(r)
	sc := models.Showcase{
		UserID:        user.ID,
		ClassroomID:   course.ClassroomID,
		CourseID:      course.ID,
		ChapterID:     chapterPtr,
		ProjectType:   form.ProjectType,
		Title:         strings.TrimSpace(form.Title),
		Description:   strings.TrimSpace(form.Description),
		TeamMembers:   teamPtr,
		DemoURL:       strings.TrimSpace(form.DemoURL),
		RepoURL:       strings.TrimSpace(form.RepoURL),
		ThumbnailPath: thumbPtr,
		TechTags:      string(tagsBytes),
		Status:        models.ShowcaseStatusSubmitted,
	}
	if err := model.Create(r, &sc); err != nil {
		actions.DeleteStoredFile(r, thumbPtr)
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Proyek berhasil dikirim ke Galeri Showcase kelas Anda.")
	return web.RedirectRoute("showcases.index")
}

func Destroy(r *web.Request) *web.Response {
	sc, err := model.FromRoute[models.Showcase](r, "showcase")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if !user.IsLecturer() && sc.UserID != user.ID {
		return web.Abort(403)
	}
	actions.DeleteStoredFile(r, sc.ThumbnailPath)
	if err := model.Delete(r, &sc); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Proyek dihapus dari Galeri Showcase.")
	return web.RedirectRoute("showcases.index")
}
