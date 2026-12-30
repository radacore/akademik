package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StudentCourseCard struct {
	ID              int64                         `json:"id"`
	Code            *string                       `json:"code"`
	Title           string                        `json:"title"`
	ScheduleText    *string                       `json:"schedule_text"`
	CurriculumTrack string                        `json:"curriculum_track"`
	CommunityLink   *string                       `json:"community_link"`
	LecturerName    string                        `json:"lecturer_name"`
	CurriculumTitle string                        `json:"curriculum_title"`
	Progress        actions.CourseProgressSummary `json:"progress"`
}

type LecturerClassCard struct {
	ID           int64  `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	StudyProgram string `json:"study_program"`
	CohortYear   int16  `json:"cohort_year"`
	AcademicTerm string `json:"academic_term"`
	StudentCount int64  `json:"student_count"`
	CourseCount  int64  `json:"course_count"`
}

type LecturerCourseRow struct {
	ID              int64   `json:"id"`
	Title           string  `json:"title"`
	Code            *string `json:"code"`
	ScheduleText    *string `json:"schedule_text"`
	CurriculumTrack string  `json:"curriculum_track"`
	ClassroomID     int64   `json:"classroom_id"`
	ClassroomCode   string  `json:"classroom_code"`
	StudyProgram    string  `json:"study_program"`
	CurriculumID    int64   `json:"curriculum_id"`
	CurriculumTitle string  `json:"curriculum_title"`
	ChapterCount    int64   `json:"chapter_count"`
	StudentCount    int64   `json:"student_count"`
	ShowcaseCount   int64   `json:"showcase_count"`
	AvgPercent      int     `json:"avg_percent"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.IsLecturer() {
		return showLecturer(r)
	}
	return showStudent(r, user)
}

func showStudent(r *web.Request, user *models.User) *web.Response {
	var classroom *models.Classroom
	courses := []StudentCourseCard{}

	if user.ClassroomID != nil {
		if cl, err := model.Find[models.Classroom](r, *user.ClassroomID); err == nil {
			classroom = &cl
			rawCourses, err := model.Query[models.Course]().
				WhereEq("classroom_id", cl.ID).
				WhereEq("is_published", true).
				OrderBy("id").
				Get(r)
			if err != nil {
				return web.Fail(err)
			}

			for _, c := range rawCourses {
				lecturer, _ := model.Find[models.User](r, c.LecturerID)
				curr, _ := model.Find[models.Curriculum](r, c.CurriculumID)
				prog, err := actions.CalculateCourseProgress(r, user.ID, c)
				if err != nil {
					return web.Fail(err)
				}
				courses = append(courses, StudentCourseCard{
					ID:              c.ID,
					Code:            c.Code,
					Title:           c.Title,
					ScheduleText:    c.ScheduleText,
					CurriculumTrack: c.CurriculumTrack,
					CommunityLink:   c.CommunityLink,
					LecturerName:    lecturer.Name,
					CurriculumTitle: curr.Title,
					Progress:        prog,
				})
			}
		}
	}

	return inertia.Render("StudentDashboard", inertia.Props{
		"classroom": classroom,
		"courses":   courses,
	})
}

func showLecturer(r *web.Request) *web.Response {
	classes, err := db.Select[LecturerClassCard](r, `
		select c.id, c.code, c.name, c.study_program, c.cohort_year, c.academic_term,
		       (select count(*) from users u where u.classroom_id = c.id and u.role = 'student') as student_count,
		       (select count(*) from courses co where co.classroom_id = c.id) as course_count
		from classrooms c
		where c.is_active = true
		order by c.cohort_year asc, c.code asc
	`)
	if err != nil {
		return web.Fail(err)
	}
	if classes == nil {
		classes = []LecturerClassCard{}
	}

	courseRows, err := db.Select[LecturerCourseRow](r, `
		select co.id, co.title, co.code, co.schedule_text, co.curriculum_track,
		       cl.id as classroom_id, cl.code as classroom_code, cl.study_program,
		       cur.id as curriculum_id, cur.title as curriculum_title,
		       (select count(*) from chapters ch where ch.curriculum_id = cur.id) as chapter_count,
		       (select count(*) from users u where u.classroom_id = cl.id and u.role = 'student') as student_count,
		       (select count(*) from showcases s where s.course_id = co.id) as showcase_count,
		       0 as avg_percent
		from courses co
		join classrooms cl on cl.id = co.classroom_id
		join curriculums cur on cur.id = co.curriculum_id
		order by cl.cohort_year asc, co.id asc
	`)
	if err != nil {
		return web.Fail(err)
	}
	if courseRows == nil {
		courseRows = []LecturerCourseRow{}
	}

	for i := range courseRows {
		courseModel, err := model.Find[models.Course](r, courseRows[i].ID)
		if err != nil {
			continue
		}
		students, _ := model.Query[models.User]().
			WhereEq("classroom_id", courseModel.ClassroomID).
			WhereEq("role", models.RoleStudent).
			Get(r)
		if len(students) > 0 {
			totalPct := 0
			for _, st := range students {
				prog, err := actions.CalculateCourseProgress(r, st.ID, courseModel)
				if err == nil {
					totalPct += prog.Percent
				}
			}
			courseRows[i].AvgPercent = totalPct / len(students)
		}
	}

	totalStudents, _ := db.Table("users").Where("role", "=", models.RoleStudent).Count(r)
	pendingShowcases, _ := db.Table("showcases").Where("status", "=", models.ShowcaseStatusSubmitted).Count(r)
	totalCurriculums, _ := db.Table("curriculums").Count(r)

	return inertia.Render("Dashboard", inertia.Props{
		"stats": map[string]any{
			"total_classes":     len(classes),
			"total_courses":     len(courseRows),
			"total_students":    totalStudents,
			"pending_showcases": pendingShowcases,
			"total_curriculums": totalCurriculums,
		},
		"classes": classes,
		"courses": courseRows,
	})
}
