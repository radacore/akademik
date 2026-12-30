package progressexport

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	classroom, _ := model.Find[models.Classroom](r, course.ClassroomID)

	students, err := model.Query[models.User]().
		WhereEq("classroom_id", course.ClassroomID).
		WhereEq("role", models.RoleStudent).
		OrderBy("nim").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{
		"NIM", "Nama Mahasiswa", "Kelas", "Program Studi", "Mata Kuliah",
		"Modul Selesai", "Total Wajib", "Progres (%)", "Modul Bonus",
		"Total Percobaan Kuis", "Status Showcase",
	})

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
		scStatus := "Belum"
		if prog.HasShowcase {
			scStatus = "Sudah Kirim"
		}
		_ = w.Write([]string{
			nim,
			st.Name,
			classroom.Code,
			classroom.StudyProgram,
			course.Title,
			fmt.Sprint(prog.CompletedRequired),
			fmt.Sprint(prog.TotalRequired),
			fmt.Sprint(prog.Percent),
			fmt.Sprint(prog.BonusCompleted),
			fmt.Sprint(attempts),
			scStatus,
		})
	}
	w.Flush()

	safeCode := strings.ReplaceAll(strings.ToLower(classroom.Code), " ", "_")
	filename := fmt.Sprintf("rekap_progres_%s_mk%d.csv", safeCode, course.ID)
	return web.Attachment(filename, bytes.NewReader(buf.Bytes()))
}
