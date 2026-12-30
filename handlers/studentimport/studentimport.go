package studentimport

import (
	"fmt"
	"io"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ImportPayload struct {
	File    *web.Upload `json:"file"`
	CSVText string      `json:"csv_text"`
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	cl, err := model.FromRoute[models.Classroom](r, "classroom")
	if err != nil {
		return web.Fail(err)
	}
	logs, _ := model.Query[models.ImportLog]().
		WhereEq("classroom_id", cl.ID).
		Latest("created_at").
		Limit(10).
		Get(r)
	if logs == nil {
		logs = []models.ImportLog{}
	}

	return inertia.Render("Admin/Classes/Import", inertia.Props{
		"classroom":  cl,
		"importLogs": logs,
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

	payload, err := r.Bind[ImportPayload]()
	if err != nil {
		return web.Fail(err)
	}

	var raw []byte
	filename := "paste-csv.csv"

	if payload.File != nil {
		if payload.File.Size <= 0 || payload.File.Size > 5<<20 {
			return web.Invalid("file", "Ukuran file CSV maksimal 5 MB dan tidak boleh kosong.")
		}
		rc, err := payload.File.Open()
		if err != nil {
			return web.Fail(err)
		}
		raw, err = io.ReadAll(io.LimitReader(rc, 5<<20))
		_ = rc.Close()
		if err != nil {
			return web.Fail(err)
		}
		if payload.File.Name != "" {
			filename = payload.File.Name
		}
	} else if strings.TrimSpace(payload.CSVText) != "" {
		raw = []byte(payload.CSVText)
	} else {
		return web.Invalid("file", "Unggah file CSV atau tempelkan data NIM dan Nama terlebih dahulu.")
	}

	rows, err := actions.ParseStudentCSV(raw)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	if len(rows) == 0 {
		return web.Invalid("file", "Tidak ada baris data mahasiswa yang ditemukan.")
	}

	summary, err := actions.ImportStudentsToClassroom(r, cl.ID, models.CurrentUser(r).ID, filename, rows)
	if err != nil {
		return web.Fail(err)
	}

	msg := fmt.Sprintf(
		"Import ke kelas %s selesai: %d akun baru dibuat, %d diperbarui, %d gagal.",
		cl.Code, summary.CreatedCount, summary.UpdatedCount, summary.FailedCount,
	)
	inertia.Flash(r, "success", msg)
	return web.RedirectRoute("admin.classes.show", "classroom", cl.ID)
}

func Template(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	csvBody := "nim,nama\nAK240010,Budi Santoso\nAK240011,Citra Lestari\n"
	return web.Attachment("template_import_mahasiswa.csv", strings.NewReader(csvBody))
}
