package students

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreStudentForm struct {
	NIM         string `json:"nim"`
	Name        string `json:"name"`
	ClassroomID int64  `json:"classroom_id"`
}

func (f *StoreStudentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NIM, rule.Required, rule.Max(30)),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
	)
}

type UpdateStudentForm struct {
	NIM         string `json:"nim"`
	Name        string `json:"name"`
	ClassroomID int64  `json:"classroom_id"`
}

func (f *UpdateStudentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NIM, rule.Required, rule.Max(30)),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
	)
}

type BulkAssignForm struct {
	StudentIDs  []int64 `json:"student_ids"`
	ClassroomID int64   `json:"classroom_id"`
}

type StudentListRow struct {
	ID                 int64      `json:"id"`
	NIM                *string    `json:"nim"`
	Username           string     `json:"username"`
	Name               string     `json:"name"`
	ClassroomID        *int64     `json:"classroom_id"`
	ClassroomCode      *string    `json:"classroom_code"`
	StudyProgram       *string    `json:"study_program"`
	MustChangePassword bool       `json:"must_change_password"`
	IsActive           bool       `json:"is_active"`
	LastLoginAt        *time.Time `json:"last_login_at"`
}

type countRow struct {
	Total int64 `json:"total"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	classroomFilter := strings.TrimSpace(r.URL.Query().Get("classroom_id"))
	page, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("page")))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("per_page")))
	if perPage < 5 || perPage > 100 {
		perPage = 15
	}

	whereParts := []string{"u.role = 'student'"}
	args := []any{}

	if classroomFilter == "unassigned" {
		whereParts = append(whereParts, "u.classroom_id is null")
	} else if classroomFilter != "" {
		if cid, err := strconv.ParseInt(classroomFilter, 10, 64); err == nil && cid > 0 {
			whereParts = append(whereParts, "u.classroom_id = ?")
			args = append(args, cid)
		} else {
			classroomFilter = ""
		}
	}

	if q != "" {
		pattern := "%" + strings.ToLower(q) + "%"
		whereParts = append(whereParts, "(lower(u.name) like ? or lower(coalesce(u.nim, u.username)) like ?)")
		args = append(args, pattern, pattern)
	}

	whereSQL := strings.Join(whereParts, " and ")

	countRes, err := db.Select[countRow](r, "select count(*) as total from users u where "+whereSQL, args...)
	if err != nil {
		return web.Fail(err)
	}
	var total int64
	if len(countRes) > 0 {
		total = countRes[0].Total
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	if lastPage < 1 {
		lastPage = 1
	}
	if page > lastPage {
		page = lastPage
	}
	offset := (page - 1) * perPage

	listArgs := append([]any{}, args...)
	listArgs = append(listArgs, perPage, offset)

	rows, err := db.Select[StudentListRow](r, `
		select u.id, u.nim, u.username, u.name,
		       u.classroom_id,
		       cl.code as classroom_code,
		       cl.study_program,
		       u.must_change_password,
		       u.is_active,
		       u.last_login_at
		from users u
		left join classrooms cl on cl.id = u.classroom_id
		where `+whereSQL+`
		order by case when u.classroom_id is null then 1 else 0 end asc,
		         cl.code asc,
		         coalesce(u.nim, u.username) asc,
		         u.name asc
		limit ? offset ?
	`, listArgs...)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []StudentListRow{}
	}

	classes, _ := model.Query[models.Classroom]().
		OrderBy("cohort_year").
		OrderBy("code").
		Get(r)
	if classes == nil {
		classes = []models.Classroom{}
	}

	unassignedRes, _ := db.Select[countRow](r, `
		select count(*) as total from users where role = 'student' and classroom_id is null
	`)
	var unassignedCount int64
	if len(unassignedRes) > 0 {
		unassignedCount = unassignedRes[0].Total
	}

	from := 0
	to := 0
	if total > 0 {
		from = offset + 1
		to = offset + len(rows)
	}

	return inertia.Render("Admin/Students/Index", inertia.Props{
		"students": rows,
		"classes":  classes,
		"filters": map[string]any{
			"q":            q,
			"classroom_id": classroomFilter,
			"per_page":     perPage,
		},
		"pagination": map[string]any{
			"current_page": page,
			"last_page":    lastPage,
			"per_page":     perPage,
			"total":        total,
			"from":         from,
			"to":           to,
		},
		"unassignedCount": unassignedCount,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	cl, err := model.FromRoute[models.Classroom](r, "classroom")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreStudentForm]()
	if err != nil {
		return web.Fail(err)
	}

	nim := actions.NormalizeNIM(form.NIM)
	if !actions.IsValidNIM(nim) {
		return web.Invalid("nim", "NIM hanya boleh berisi huruf dan angka tanpa spasi.")
	}
	username := nim
	exists, err := db.Table("users").WhereRaw("lower(username) = ?", strings.ToLower(nim)).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("nim", "NIM sudah terdaftar di sistem.")
	}

	hashed, err := hash.Make(r, nim)
	if err != nil {
		return web.Fail(err)
	}
	cid := cl.ID
	u := models.User{
		ClassroomID:        &cid,
		Username:           username,
		NIM:                &nim,
		Name:               strings.TrimSpace(form.Name),
		Password:           hashed,
		Role:               models.RoleStudent,
		MustChangePassword: true,
		IsActive:           true,
	}
	if err := model.Create(r, &u); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Mahasiswa "+u.Name+" ("+nim+") ditambahkan ke kelas "+cl.Code+".")
	return web.RedirectRoute("admin.classes.show", "classroom", cl.ID)
}

func StoreDirect(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreStudentForm]()
	if err != nil {
		return web.Fail(err)
	}

	nim := actions.NormalizeNIM(form.NIM)
	if !actions.IsValidNIM(nim) {
		return web.Invalid("nim", "NIM hanya boleh berisi huruf dan angka tanpa spasi.")
	}
	username := nim
	exists, err := db.Table("users").WhereRaw("lower(username) = ?", strings.ToLower(nim)).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("nim", "NIM sudah terdaftar di sistem.")
	}

	var cid *int64
	classLabel := "Tanpa Kelas"
	if form.ClassroomID > 0 {
		cl, err := model.Find[models.Classroom](r, form.ClassroomID)
		if err != nil {
			return web.Invalid("classroom_id", "Kelas tujuan tidak ditemukan.")
		}
		id := cl.ID
		cid = &id
		classLabel = "kelas " + cl.Code
	}

	hashed, err := hash.Make(r, nim)
	if err != nil {
		return web.Fail(err)
	}
	u := models.User{
		ClassroomID:        cid,
		Username:           username,
		NIM:                &nim,
		Name:               strings.TrimSpace(form.Name),
		Password:           hashed,
		Role:               models.RoleStudent,
		MustChangePassword: true,
		IsActive:           true,
	}
	if err := model.Create(r, &u); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", fmt.Sprintf("Mahasiswa %s (%s) berhasil ditambahkan (%s).", u.Name, nim, classLabel))
	return web.RedirectRoute("admin.students.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	student, err := model.FromRoute[models.User](r, "student")
	if err != nil {
		return web.Fail(err)
	}
	if !student.IsStudent() {
		return web.Abort(403)
	}
	form, err := r.Validate[UpdateStudentForm]()
	if err != nil {
		return web.Fail(err)
	}

	nim := actions.NormalizeNIM(form.NIM)
	if !actions.IsValidNIM(nim) {
		return web.Invalid("nim", "NIM hanya boleh berisi huruf dan angka tanpa spasi.")
	}
	username := nim
	dup, err := db.Table("users").
		WhereRaw("lower(username) = ?", strings.ToLower(nim)).
		Where("id", "!=", student.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if dup {
		return web.Invalid("nim", "NIM sudah digunakan mahasiswa lain.")
	}

	var cid *int64
	if form.ClassroomID > 0 {
		cl, err := model.Find[models.Classroom](r, form.ClassroomID)
		if err != nil {
			return web.Invalid("classroom_id", "Kelas tujuan tidak ditemukan.")
		}
		id := cl.ID
		cid = &id
	}

	student.NIM = &nim
	student.Username = username
	student.Name = strings.TrimSpace(form.Name)
	student.ClassroomID = cid
	if err := model.Save(r, &student); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Data mahasiswa "+student.Name+" berhasil diperbarui.")
	return web.RedirectRoute("admin.students.index")
}

func BulkAssign(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[BulkAssignForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.StudentIDs) == 0 {
		return web.Invalid("student_ids", "Pilih minimal satu mahasiswa untuk dipindahkan.")
	}

	var cid *int64
	classLabel := "Tanpa Kelas"
	if form.ClassroomID > 0 {
		cl, err := model.Find[models.Classroom](r, form.ClassroomID)
		if err != nil {
			return web.Invalid("classroom_id", "Kelas tujuan tidak ditemukan.")
		}
		id := cl.ID
		cid = &id
		classLabel = "kelas " + cl.Code
	}

	seen := make(map[int64]bool, len(form.StudentIDs))
	updated := 0
	err = db.Transaction(r, func(tx context.Context) error {
		for _, sid := range form.StudentIDs {
			if sid <= 0 || seen[sid] {
				continue
			}
			seen[sid] = true
			st, findErr := model.Find[models.User](tx, sid)
			if findErr != nil || !st.IsStudent() {
				continue
			}
			st.ClassroomID = cid
			if err := model.Save(tx, &st); err != nil {
				return err
			}
			updated++
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	if updated == 0 {
		inertia.Flash(r, "error", "Tidak ada data mahasiswa valid yang dipindahkan.")
		return web.RedirectRoute("admin.students.index")
	}

	inertia.Flash(r, "success", fmt.Sprintf("%d mahasiswa berhasil dipindahkan ke %s.", updated, classLabel))
	return web.RedirectRoute("admin.students.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	student, err := model.FromRoute[models.User](r, "student")
	if err != nil {
		return web.Fail(err)
	}
	if !student.IsStudent() {
		return web.Abort(403)
	}
	from := strings.TrimSpace(r.URL.Query().Get("from"))
	classroomID := student.ClassroomID
	name := student.Name
	if err := model.Delete(r, &student); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Akun mahasiswa "+name+" berhasil dihapus.")
	if from == "students" || classroomID == nil {
		return web.RedirectRoute("admin.students.index")
	}
	return web.RedirectRoute("admin.classes.show", "classroom", *classroomID)
}
