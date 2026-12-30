package lessonmedia

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type AttachmentPayload struct {
	File *web.Upload `json:"file"`
}

type ImagePayload struct {
	Image *web.Upload `json:"image"`
}

func StoreAttachment(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	payload, err := r.Bind[AttachmentPayload]()
	if err != nil {
		return web.Fail(err)
	}
	if payload.File == nil {
		return web.Invalid("attachment", "Pilih file PDF (.pdf) terlebih dahulu.")
	}

	stored, err := actions.StoreLessonPDF(r, payload.File)
	if err != nil {
		if errors.Is(err, actions.ErrLessonPDFInvalid) || errors.Is(err, actions.ErrLessonPDFTooLarge) {
			return web.Invalid("attachment", err.Error())
		}
		return web.Fail(err)
	}

	oldPath := lesson.AttachmentPath
	origName := strings.TrimSpace(filepath.Base(payload.File.Name))
	if origName == "" || origName == "." || origName == "/" {
		origName = lesson.Slug + ".pdf"
	}
	lesson.AttachmentPath = &stored
	lesson.AttachmentName = &origName

	if err := model.Save(r, &lesson); err != nil {
		actions.DeleteStoredFile(r, &stored)
		return web.Fail(err)
	}
	actions.DeleteStoredFile(r, oldPath)

	inertia.Flash(r, "success", fmt.Sprintf("Lampiran PDF (%s) berhasil diunggah dan langsung tampil di halaman mahasiswa.", origName))
	return web.RedirectRoute("admin.lessons.edit", "lesson", lesson.ID)
}

func DestroyAttachment(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	oldPath := lesson.AttachmentPath
	lesson.AttachmentPath = nil
	lesson.AttachmentName = nil
	if err := model.Save(r, &lesson); err != nil {
		return web.Fail(err)
	}
	actions.DeleteStoredFile(r, oldPath)

	inertia.Flash(r, "success", "Lampiran PDF/Slide berhasil dihapus dari modul.")
	return web.RedirectRoute("admin.lessons.edit", "lesson", lesson.ID)
}

func ShowAttachment(r *web.Request) *web.Response {
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}
	if lesson.AttachmentPath == nil || strings.TrimSpace(*lesson.AttachmentPath) == "" {
		return web.Abort(http.StatusNotFound)
	}

	name := lesson.Slug + ".pdf"
	if lesson.AttachmentName != nil && strings.TrimSpace(*lesson.AttachmentName) != "" {
		name = strings.ReplaceAll(strings.TrimSpace(*lesson.AttachmentName), `"`, "")
	}
	disp := fmt.Sprintf(`inline; filename="%s"`, name)
	if r.URL.Query().Get("download") == "1" {
		disp = fmt.Sprintf(`attachment; filename="%s"`, name)
	}

	return web.DiskFile(storage.From(r), *lesson.AttachmentPath).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", disp)
}

func StoreImage(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	if _, err := model.FromRoute[models.Lesson](r, "lesson"); err != nil {
		return web.Fail(err)
	}

	payload, err := r.Bind[ImagePayload]()
	if err != nil {
		return web.Fail(err)
	}
	if payload.Image == nil {
		return web.JSON(map[string]any{"error": "Pilih file gambar terlebih dahulu."}).WithStatus(http.StatusUnprocessableEntity)
	}

	stored, err := actions.StoreLessonImage(r, payload.Image)
	if err != nil {
		if errors.Is(err, actions.ErrLessonImageInvalid) || errors.Is(err, actions.ErrLessonImageTooLarge) {
			return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		}
		return web.Fail(err)
	}

	base := filepath.Base(stored)
	alt := strings.TrimSuffix(filepath.Base(payload.Image.Name), filepath.Ext(payload.Image.Name))
	alt = strings.TrimSpace(strings.NewReplacer("[", "", "]", "", "_", " ", "-", " ").Replace(alt))
	if alt == "" {
		alt = "Ilustrasi Materi"
	}

	url := "/lesson-media/" + base
	return web.JSON(map[string]any{
		"url":      url,
		"alt":      alt,
		"markdown": fmt.Sprintf("![%s](%s)", alt, url),
	})
}

func ShowImage(r *web.Request) *web.Response {
	file := strings.TrimSpace(r.PathValue("file"))
	if file == "" || strings.Contains(file, "/") || strings.Contains(file, `\`) || strings.Contains(file, "..") {
		return web.Abort(http.StatusNotFound)
	}
	return web.DiskFile(storage.From(r), "lesson-images/"+file)
}
