package curriculumimport

import (
	"bytes"
	"errors"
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

const maxXLSXBytes = 10 << 20

type ImportPayload struct {
	File           *web.Upload `json:"file"`
	ReplaceMissing string      `json:"replace_missing"`
}

func Template(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	curr, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}

	data, err := actions.BuildCurriculumTemplateXLSX(curr.Title)
	if err != nil {
		return web.Fail(err)
	}

	filename := fmt.Sprintf("template_%s.xlsx", curr.Slug)
	return web.Attachment(filename, bytes.NewReader(data)).
		WithHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	curr, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}

	payload, err := r.Bind[ImportPayload]()
	if err != nil {
		return web.Fail(err)
	}
	if payload.File == nil {
		return web.Invalid("file", "Pilih file Excel (.xlsx) terlebih dahulu sebelum mengimpor.")
	}
	if payload.File.Size <= 0 || payload.File.Size > maxXLSXBytes {
		return web.Invalid("file", "Ukuran file Excel maksimal 10 MB dan tidak boleh kosong.")
	}

	rc, err := payload.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	raw, err := io.ReadAll(io.LimitReader(rc, maxXLSXBytes+1))
	_ = rc.Close()
	if err != nil {
		return web.Fail(err)
	}

	rm := strings.ToLower(strings.TrimSpace(payload.ReplaceMissing))
	replaceMissing := rm == "true" || rm == "1" || rm == "on"

	summary, err := actions.ImportCurriculumXLSXWithOptions(r, curr, raw, actions.ImportCurriculumOptions{
		ReplaceMissing: replaceMissing,
	})
	if err != nil {
		if errors.Is(err, actions.ErrXLSXInvalid) ||
			errors.Is(err, actions.ErrXLSXEmpty) ||
			errors.Is(err, actions.ErrXLSXMissingSheet) {
			return web.Invalid("file", err.Error())
		}
		return web.Fail(err)
	}

	msg := fmt.Sprintf(
		"Import Excel selesai: %d pertemuan diperbarui, %d modul baru, %d modul diperbarui, %d soal kuis tersinkron.",
		summary.ChaptersUpdated,
		summary.LessonsCreated,
		summary.LessonsUpdated,
		summary.QuizzesSynced,
	)
	if summary.LessonsRemoved > 0 {
		msg = fmt.Sprintf(
			"Sinkronisasi penuh selesai: %d pertemuan diperbarui, %d modul baru, %d diperbarui, %d modul lama dihapus, %d soal kuis tersinkron.",
			summary.ChaptersUpdated,
			summary.LessonsCreated,
			summary.LessonsUpdated,
			summary.LessonsRemoved,
			summary.QuizzesSynced,
		)
	}
	inertia.Flash(r, "success", msg)
	return web.RedirectRoute("admin.curriculums.show", "curriculum", curr.ID)
}
