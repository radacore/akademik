package classrooms

import (
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ClassroomListRow struct {
	ID           int64  `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	StudyProgram string `json:"study_program"`
	CohortYear   int16  `json:"cohort_year"`
	AcademicTerm string `json:"academic_term"`
	IsActive     bool   `json:"is_active"`
	StudentCount int64  `json:"student_count"`
	CourseCount  int64  `json:"course_count"`
}

type ClassroomForm struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	StudyProgram string `json:"study_program"`
	CohortYear   int16  `json:"cohort_year"`
	AcademicTerm string `json:"academic_term"`
	IsActive     bool   `json:"is_active"`
}

func (f *ClassroomForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(30)),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.StudyProgram, rule.Required, rule.Max(120)),
		rule.Field(&f.CohortYear, rule.Required, rule.Min(2015), rule.Max(2040)),
		rule.Field(&f.AcademicTerm, rule.Required, rule.Max(60)),
	)
}

type StudentRow struct {
	ID                 int64      `json:"id"`
	NIM                *string    `json:"nim"`
	Username           string     `json:"username"`
	Name               string     `json:"name"`
	MustChangePassword bool       `json:"must_change_password"`
	IsActive           bool       `json:"is_active"`
	LastLoginAt        *time.Time `json:"last_login_at"`
}

type CourseRow struct {
	ID              int64   `json:"id"`
	Code            *string `json:"code"`
	Title           string  `json:"title"`
	ScheduleText    *string `json:"schedule_text"`
	CurriculumTrack string  `json:"curriculum_track"`
	CurriculumTitle string  `json:"curriculum_title"`
	IsPublished     bool    `json:"is_published"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}

	rows, err := db.Select[ClassroomListRow](r, `
		select c.id, c.code, c.name, c.study_program, c.cohort_year, c.academic_term, c.is_active,
		       (select count(*) from users u where u.classroom_id = c.id and u.role = 'student') as student_count,
		       (select count(*) from courses co where co.classroom_id = c.id) as course_count
		from classrooms c
		order by c.is_active desc, c.cohort_year asc, c.code asc
	`)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []ClassroomListRow{}
	}

	return inertia.Render("Admin/Classes/Index", inertia.Props{
		"classes": rows,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Classes/Form", inertia.Props{
		"classroom": nil,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ClassroomForm]()
	if err != nil {
		return web.Fail(err)
	}

	code := strings.ToUpper(strings.TrimSpace(form.Code))
	exists, err := db.Table("classrooms").Where("code", "=", code).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("code", "Kode kelas sudah terdaftar.")
	}

	cl := models.Classroom{
		Code:         code,
		Name:         strings.TrimSpace(form.Name),
		StudyProgram: strings.TrimSpace(form.StudyProgram),
		CohortYear:   form.CohortYear,
		AcademicTerm: strings.TrimSpace(form.AcademicTerm),
		IsActive:     true,
	}
	if err := model.Create(r, &cl); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Kelas "+cl.Code+" berhasil dibuat. Langkah selanjutnya: tambahkan Mata Kuliah atau Import Mahasiswa.")
	return web.RedirectRoute("admin.classes.show", "classroom", cl.ID)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	cl, err := model.FromRoute[models.Classroom](r, "classroom")
	if err != nil {
		return web.Fail(err)
	}

	courses, err := db.Select[CourseRow](r, `
		select co.id, co.code, co.title, co.schedule_text, co.curriculum_track,
		       cur.title as curriculum_title, co.is_published
		from courses co
		join curriculums cur on cur.id = co.curriculum_id
		where co.classroom_id = ?
		order by co.id asc
	`, cl.ID)
	if err != nil {
		return web.Fail(err)
	}
	if courses == nil {
		courses = []CourseRow{}
	}

	students, err := db.Select[StudentRow](r, `
		select id, nim, username, name, must_change_password, is_active, last_login_at
		from users
		where classroom_id = ? and role = 'student'
		order by nim asc, name asc
	`, cl.ID)
	if err != nil {
		return web.Fail(err)
	}
	if students == nil {
		students = []StudentRow{}
	}

	logs, _ := model.Query[models.ImportLog]().
		WhereEq("classroom_id", cl.ID).
		Latest("created_at").
		Limit(5).
		Get(r)
	if logs == nil {
		logs = []models.ImportLog{}
	}

	return inertia.Render("Admin/Classes/Show", inertia.Props{
		"classroom":  cl,
		"courses":    courses,
		"students":   students,
		"importLogs": logs,
	})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	cl, err := model.FromRoute[models.Classroom](r, "classroom")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Classes/Form", inertia.Props{
		"classroom": cl,
	})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	cl, err := model.FromRoute[models.Classroom](r, "classroom")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ClassroomForm]()
	if err != nil {
		return web.Fail(err)
	}

	code := strings.ToUpper(strings.TrimSpace(form.Code))
	exists, err := db.Table("classrooms").Where("code", "=", code).Where("id", "!=", cl.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("code", "Kode kelas sudah digunakan kelas lain.")
	}

	cl.Code = code
	cl.Name = strings.TrimSpace(form.Name)
	cl.StudyProgram = strings.TrimSpace(form.StudyProgram)
	cl.CohortYear = form.CohortYear
	cl.AcademicTerm = strings.TrimSpace(form.AcademicTerm)
	cl.IsActive = form.IsActive
	if err := model.Save(r, &cl); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Data kelas berhasil diperbarui.")
	return web.RedirectRoute("admin.classes.show", "classroom", cl.ID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	cl, err := model.FromRoute[models.Classroom](r, "classroom")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &cl); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Kelas berhasil dihapus.")
	return web.RedirectRoute("admin.classes.index")
}
