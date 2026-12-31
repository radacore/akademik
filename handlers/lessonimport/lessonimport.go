package lessonimport

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const maxMDBytes = 5 << 20

type ImportPayload struct {
	File *web.Upload `json:"file"`
}

func Template(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}
	chapter, _ := model.Find[models.Chapter](r, lesson.ChapterID)
	curr, _ := model.Find[models.Curriculum](r, chapter.CurriculumID)
	existingQuizzes, _ := model.Query[models.QuizQuestion]().
		WhereEq("lesson_id", lesson.ID).
		Get(r)

	content := actions.BuildLessonTemplateMD(curr.Title, chapter.MeetingNumber, chapter.Title, lesson, len(existingQuizzes))
	filename := fmt.Sprintf("template_%s.md", lesson.Slug)
	return web.Attachment(filename, strings.NewReader(content)).
		WithHeader("Content-Type", "text/markdown; charset=utf-8")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	payload, err := r.Bind[ImportPayload]()
	if err != nil {
		return web.Fail(err)
	}
	if payload.File == nil {
		return web.Invalid("file", "Pilih file Markdown (.md) terlebih dahulu.")
	}
	if payload.File.Size <= 0 || payload.File.Size > maxMDBytes {
		return web.Invalid("file", "Ukuran file Markdown maksimal 5 MB dan tidak boleh kosong.")
	}

	rc, err := payload.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	raw, err := io.ReadAll(io.LimitReader(rc, maxMDBytes+1))
	_ = rc.Close()
	if err != nil {
		return web.Fail(err)
	}

	summary, err := actions.ImportLessonMarkdown(r, &lesson, string(raw))
	if err != nil {
		return web.Invalid("file", err.Error())
	}

	msg := fmt.Sprintf("Materi Markdown berhasil diimpor (%d karakter).", summary.ContentLength)
	if summary.QuizzesSynced > 0 {
		msg = fmt.Sprintf("Materi Markdown berhasil diimpor (%d karakter) beserta %d soal Mini Kuis.", summary.ContentLength, summary.QuizzesSynced)
	}
	inertia.Flash(r, "success", msg)
	return web.RedirectRoute("admin.lessons.edit", "lesson", lesson.ID)
}

type quizExchangeItem struct {
	QuestionText string              `json:"question_text"`
	Options      []models.QuizOption `json:"options"`
	CorrectKey   string              `json:"correct_key"`
	Explanation  string              `json:"explanation"`
}

type QuizImportPayload struct {
	File     *web.Upload `json:"file"`
	JSONText string      `json:"json_text"`
	Mode     string      `json:"mode"`
}

func ExportQuizzes(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	rawQuestions, err := model.Query[models.QuizQuestion]().
		WhereEq("lesson_id", lesson.ID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]quizExchangeItem, 0, len(rawQuestions))
	for _, q := range rawQuestions {
		var opts []models.QuizOption
		_ = json.Unmarshal([]byte(q.OptionsJSON), &opts)
		exp := ""
		if q.Explanation != nil {
			exp = *q.Explanation
		}
		items = append(items, quizExchangeItem{
			QuestionText: q.QuestionText,
			Options:      opts,
			CorrectKey:   q.CorrectKey,
			Explanation:  exp,
		})
	}

	// Jika belum ada soal, sediakan 1 contoh siap edit agar bisa dipakai sebagai template
	if len(items) == 0 {
		items = []quizExchangeItem{
			{
				QuestionText: "Contoh pertanyaan sesuai materi " + lesson.Title + "?",
				Options: []models.QuizOption{
					{Key: "a", Text: "Pilihan A (jawaban benar)"},
					{Key: "b", Text: "Pilihan B"},
					{Key: "c", Text: "Pilihan C"},
					{Key: "d", Text: "Pilihan D"},
				},
				CorrectKey:  "a",
				Explanation: "Penjelasan singkat mengapa pilihan A benar.",
			},
		}
	}

	encoded, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	encoded = append(encoded, '\n')

	filename := fmt.Sprintf("kuis_%s.json", lesson.Slug)
	return web.Attachment(filename, strings.NewReader(string(encoded))).
		WithHeader("Content-Type", "application/json; charset=utf-8")
}

func ImportQuizzes(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RequireLecturer()); err != nil {
		return web.Fail(err)
	}
	lesson, err := model.FromRoute[models.Lesson](r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	payload, err := r.Bind[QuizImportPayload]()
	if err != nil {
		return web.Fail(err)
	}

	var raw []byte
	if payload.File != nil {
		if payload.File.Size <= 0 || payload.File.Size > 2<<20 {
			return web.Invalid("quiz_file", "Ukuran file JSON maksimal 2 MB dan tidak boleh kosong.")
		}
		rc, err := payload.File.Open()
		if err != nil {
			return web.Fail(err)
		}
		raw, err = io.ReadAll(io.LimitReader(rc, (2<<20)+1))
		_ = rc.Close()
		if err != nil {
			return web.Fail(err)
		}
	} else if strings.TrimSpace(payload.JSONText) != "" {
		raw = []byte(payload.JSONText)
	} else {
		return web.Invalid("quiz_file", "Pilih file .json atau tempelkan JSON soal kuis terlebih dahulu.")
	}

	var items []quizExchangeItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return web.Invalid("quiz_file", "Format JSON tidak valid: "+err.Error())
	}
	if len(items) == 0 {
		return web.Invalid("quiz_file", "Daftar soal kuis tidak boleh kosong.")
	}

	validated := make([]quizExchangeItem, 0, len(items))
	for idx, it := range items {
		qText := strings.TrimSpace(it.QuestionText)
		if qText == "" {
			return web.Invalid("quiz_file", fmt.Sprintf("Soal #%d memiliki question_text kosong.", idx+1))
		}
		cleanOpts := make([]models.QuizOption, 0, len(it.Options))
		keySet := make(map[string]bool, len(it.Options))
		for _, opt := range it.Options {
			k := strings.ToLower(strings.TrimSpace(opt.Key))
			t := strings.TrimSpace(opt.Text)
			if k == "" || t == "" {
				continue
			}
			if keySet[k] {
				continue
			}
			keySet[k] = true
			cleanOpts = append(cleanOpts, models.QuizOption{Key: k, Text: t})
		}
		if len(cleanOpts) < 2 {
			return web.Invalid("quiz_file", fmt.Sprintf("Soal #%d harus memiliki minimal 2 pilihan jawaban.", idx+1))
		}
		correctKey := strings.ToLower(strings.TrimSpace(it.CorrectKey))
		if !keySet[correctKey] {
			return web.Invalid("quiz_file", fmt.Sprintf("Soal #%d memiliki correct_key %q yang tidak cocok dengan opsi mana pun.", idx+1, it.CorrectKey))
		}
		validated = append(validated, quizExchangeItem{
			QuestionText: qText,
			Options:      cleanOpts,
			CorrectKey:   correctKey,
			Explanation:  strings.TrimSpace(it.Explanation),
		})
	}

	mode := strings.ToLower(strings.TrimSpace(payload.Mode))
	if mode != "append" {
		mode = "replace"
	}

	err = db.Transaction(r, func(tx context.Context) error {
		startOrder := int16(1)
		if mode == "replace" {
			if _, err := db.Table("quiz_questions").Where("lesson_id", "=", lesson.ID).Delete(tx); err != nil {
				return err
			}
		} else {
			existingCount, err := db.Table("quiz_questions").Where("lesson_id", "=", lesson.ID).Count(tx)
			if err != nil {
				return err
			}
			startOrder = int16(existingCount) + 1
		}

		for i, it := range validated {
			optBytes, err := json.Marshal(it.Options)
			if err != nil {
				return err
			}
			var expPtr *string
			if it.Explanation != "" {
				exp := it.Explanation
				expPtr = &exp
			}
			q := models.QuizQuestion{
				LessonID:     lesson.ID,
				QuestionText: it.QuestionText,
				OptionsJSON:  string(optBytes),
				CorrectKey:   it.CorrectKey,
				Explanation:  expPtr,
				SortOrder:    startOrder + int16(i),
			}
			if err := model.Create(tx, &q); err != nil {
				return err
			}
		}

		if lesson.VerificationType != models.VerifyQuiz {
			lesson.VerificationType = models.VerifyQuiz
			if err := model.Save(tx, &lesson); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	actionLabel := "diganti dengan"
	if mode == "append" {
		actionLabel = "ditambahkan"
	}
	inertia.Flash(r, "success", fmt.Sprintf("Soal Mini Kuis berhasil %s %d soal dari JSON.", actionLabel, len(validated)))
	return web.RedirectRoute("admin.lessons.edit", "lesson", lesson.ID)
}
