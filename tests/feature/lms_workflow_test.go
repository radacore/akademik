package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestGuestRedirectAndNIMLoginFlow(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")

	// Mahasiswa login memakai NIM dengan password default = NIM
	client.Post("/login", url.Values{
		"username": {"24010001"},
		"password": {"salah"},
	}).AssertInvalid("username")

	client.Post("/login", url.Values{
		"username": {"24010001"},
		"password": {"24010001"},
	}).AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK().AssertInertia("StudentDashboard")
	client.Post("/logout", nil).AssertRedirect("/login")
}

func TestLecturerFlowCreateClassThenCourseThenImportStudents(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	lecturer, err := model.Query[models.User]().WhereEq("username", "admindani").First(ctx)
	if err != nil {
		t.Fatalf("find seeded lecturer: %v", err)
	}
	curriculum, err := model.Query[models.Curriculum]().WhereEq("slug", "pemrograman-web-16-pertemuan").First(ctx)
	if err != nil {
		t.Fatalf("find seeded curriculum: %v", err)
	}

	// 1. Buat Kelas Baru (terpisah)
	client.ActingAs(&lecturer).Post("/admin/classes", url.Values{
		"code":          {"TI 25"},
		"name":          {"Kelas TI 25"},
		"study_program": {"Teknik Informatika"},
		"cohort_year":   {"2025"},
		"academic_term": {"2026/2027 Ganjil"},
	}).AssertOK().AssertInertia("Admin/Classes/Show")

	createdClass, err := model.Query[models.Classroom]().WhereEq("code", "TI 25").First(ctx)
	if err != nil {
		t.Fatalf("expected created classroom TI 25: %v", err)
	}

	// 2. Buat Mata Kuliah di kelas TI 25 menautkan ke Paket Materi bersama
	client.ActingAs(&lecturer).Post("/admin/courses", url.Values{
		"classroom_id":     {fmt.Sprint(createdClass.ID)},
		"curriculum_id":    {fmt.Sprint(curriculum.ID)},
		"code":             {"TI-2101"},
		"title":            {"Pemrograman Web Dasar TI"},
		"schedule_text":    {"Kamis, 08:00 - 10:30 WITA"},
		"curriculum_track": {"core"},
	}).AssertOK().AssertInertia("Admin/Courses/Show")

	client.AssertDatabaseHas("courses", db.Values{
		"classroom_id":  createdClass.ID,
		"curriculum_id": curriculum.ID,
		"title":         "Pemrograman Web Dasar TI",
	})

	// 3. Import Akun Mahasiswa (Nama & NIM) ke Kelas TI 25
	csvData := "nim,nama\n25090001,Raka Pratama\n25090002,Salsa Bila\n"
	client.ActingAs(&lecturer).Post(fmt.Sprintf("/admin/classes/%d/import", createdClass.ID), url.Values{
		"csv_text": {csvData},
	}).AssertRedirect(fmt.Sprintf("/admin/classes/%d", createdClass.ID))

	client.AssertDatabaseHas("users", db.Values{
		"username":     "25090001",
		"name":         "Raka Pratama",
		"classroom_id": createdClass.ID,
	})
	client.AssertDatabaseHas("users", db.Values{
		"username":     "25090002",
		"name":         "Salsa Bila",
		"classroom_id": createdClass.ID,
	})

	// Upsert ulang tidak membuat akun ganda
	client.ActingAs(&lecturer).Post(fmt.Sprintf("/admin/classes/%d/import", createdClass.ID), url.Values{
		"csv_text": {"nim,nama\n25090001,Raka Pratama Putra\n"},
	}).AssertRedirect(fmt.Sprintf("/admin/classes/%d", createdClass.ID))

	client.AssertDatabaseHas("users", db.Values{
		"username": "25090001",
		"name":     "Raka Pratama Putra",
	})

	// Mahasiswa hasil import bisa login dengan NIM
	client.Post("/logout", nil)
	client.Post("/login", url.Values{
		"username": {"25090001"},
		"password": {"25090001"},
	}).AssertRedirect("/dashboard")
}

func TestClassIsolationAndMiniQuizVerificationGate(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	studentAS25, err := model.Query[models.User]().WhereEq("username", "25020001").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ak24Class, err := model.Query[models.Classroom]().WhereEq("code", "AK 24").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	as25Class, err := model.Query[models.Classroom]().WhereEq("code", "AS 25").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	courseAK24, err := model.Query[models.Course]().WhereEq("classroom_id", ak24Class.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	courseAS25, err := model.Query[models.Course]().WhereEq("classroom_id", as25Class.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Isolasi kelas: Mahasiswa AS 25 tidak bisa membuka mata kuliah AK 24
	client.ActingAs(&studentAS25).Get(fmt.Sprintf("/courses/%d/learn", courseAK24.ID)).AssertForbidden()

	// Mahasiswa AS 25 bisa membuka mata kuliah kelasnya sendiri
	client.ActingAs(&studentAS25).Get(fmt.Sprintf("/courses/%d/learn", courseAS25.ID)).
		AssertOK().
		AssertInertia("Reader/Show")

	lesson, err := model.Query[models.Lesson]().WhereEq("slug", "p1-arsitektur-web-http").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	questions, err := model.Query[models.QuizQuestion]().WhereEq("lesson_id", lesson.ID).OrderBy("sort_order").Get(ctx)
	if err != nil || len(questions) < 2 {
		t.Fatalf("expected seeded quiz questions, got %d (%v)", len(questions), err)
	}

	// Submit jawaban SALAH -> progress TIDAK boleh selesai
	wrongAnswers := map[string]string{}
	for _, q := range questions {
		wrongAnswers[fmt.Sprint(q.ID)] = "d"
	}
	client.ActingAs(&studentAS25).PostJSON(
		fmt.Sprintf("/courses/%d/lessons/%d/verify", courseAS25.ID, lesson.ID),
		map[string]any{"answers": wrongAnswers},
	).AssertRedirect(fmt.Sprintf("/courses/%d/learn/%s", courseAS25.ID, lesson.Slug))

	client.AssertDatabaseHas("lesson_progress", db.Values{
		"user_id":      studentAS25.ID,
		"course_id":    courseAS25.ID,
		"lesson_id":    lesson.ID,
		"is_completed": false,
	})

	// Submit jawaban BENAR -> progress otomatis selesai
	rightAnswers := map[string]string{}
	for _, q := range questions {
		rightAnswers[fmt.Sprint(q.ID)] = q.CorrectKey
	}
	client.ActingAs(&studentAS25).PostJSON(
		fmt.Sprintf("/courses/%d/lessons/%d/verify", courseAS25.ID, lesson.ID),
		map[string]any{"answers": rightAnswers},
	).AssertRedirect(fmt.Sprintf("/courses/%d/learn/%s", courseAS25.ID, lesson.Slug))

	client.AssertDatabaseHas("lesson_progress", db.Values{
		"user_id":      studentAS25.ID,
		"course_id":    courseAS25.ID,
		"lesson_id":    lesson.ID,
		"is_completed": true,
	})
}

func TestShowcaseSubmissionAndProgressExport(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	studentAK24, err := model.Query[models.User]().WhereEq("username", "24010001").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	lecturer, err := model.Query[models.User]().WhereEq("username", "admindani").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	courseAK24, err := model.Query[models.Course]().WhereEq("classroom_id", *studentAK24.ClassroomID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&studentAK24).Post("/showcases", url.Values{
		"course_id":    {fmt.Sprint(courseAK24.ID)},
		"project_type": {"uas"},
		"title":        {"Portal Katalog UMKM Makassar"},
		"description":  {"Aplikasi katalog responsif berbasis React dan REST API."},
		"demo_url":     {"https://umkm-makassar.vercel.app"},
		"repo_url":     {"https://github.com/fajar/umkm-makassar"},
		"tech_tags":    {"React, Tailwind CSS, REST API"},
	}).AssertRedirect("/showcases")

	client.AssertDatabaseHas("showcases", db.Values{
		"user_id": studentAK24.ID,
		"title":   "Portal Katalog UMKM Makassar",
		"status":  "submitted",
	})

	// Dosen export CSV progres mata kuliah AK 24
	resp := client.ActingAs(&lecturer).Get(fmt.Sprintf("/admin/courses/%d/export", courseAK24.ID))
	resp.AssertOK()
	if !strings.Contains(resp.Body, "24010001") {
		t.Fatalf("expected CSV export to include student NIM 24010001, got: %s", resp.Body)
	}
}

func TestLecturerCanToggleQuizRequirementPolicy(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	lecturer, err := model.Query[models.User]().WhereEq("username", "admindani").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	studentAS25, err := model.Query[models.User]().WhereEq("username", "25020002").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	courseAS25, err := model.Query[models.Course]().WhereEq("classroom_id", *studentAS25.ClassroomID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Default (Mode Fleksibel): mahasiswa bisa langsung lompat ke Pertemuan 2 tanpa isi kuis P1
	if courseAS25.RequireQuizToAdvance {
		t.Fatalf("expected default require_quiz_to_advance to be false")
	}
	client.ActingAs(&studentAS25).
		Get(fmt.Sprintf("/courses/%d/learn/p2-html5-semantik", courseAS25.ID)).
		AssertOK().
		AssertInertia("Reader/Show")

	// Dosen mengaktifkan Mode Ketat (wajib kuis untuk lanjut)
	client.ActingAs(&lecturer).
		PutJSON(fmt.Sprintf("/admin/courses/%d/quiz-policy", courseAS25.ID), map[string]any{
			"require_quiz_to_advance": true,
		}).
		AssertRedirect(fmt.Sprintf("/admin/courses/%d", courseAS25.ID))

	client.AssertDatabaseHas("courses", db.Values{
		"id":                      courseAS25.ID,
		"require_quiz_to_advance": true,
	})

	// Mahasiswa yang belum lulus kuis P1 diarahkan kembali ke modul P1 saat mencoba lompat ke P2
	client.ActingAs(&studentAS25).
		Get(fmt.Sprintf("/courses/%d/learn/p2-html5-semantik", courseAS25.ID)).
		AssertRedirect(fmt.Sprintf("/courses/%d/learn/p1-arsitektur-web-http", courseAS25.ID))

	// Dosen mengembalikan ke Mode Fleksibel -> mahasiswa bebas melewati lagi
	client.ActingAs(&lecturer).
		PutJSON(fmt.Sprintf("/admin/courses/%d/quiz-policy", courseAS25.ID), map[string]any{
			"require_quiz_to_advance": false,
		}).
		AssertRedirect(fmt.Sprintf("/admin/courses/%d", courseAS25.ID))

	client.ActingAs(&studentAS25).
		Get(fmt.Sprintf("/courses/%d/learn/p2-html5-semantik", courseAS25.ID)).
		AssertOK().
		AssertInertia("Reader/Show")
}

func TestLecturerCanCreateCourseWithInlineNewCurriculum(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	lecturer, err := model.Query[models.User]().WhereEq("username", "admindani").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	as25, err := model.Query[models.Classroom]().WhereEq("code", "AS 25").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&lecturer).Post("/admin/courses", url.Values{
		"classroom_id":           {fmt.Sprint(as25.ID)},
		"curriculum_id":          {"0"},
		"create_new_curriculum":  {"true"},
		"new_curriculum_title":   {"Kurikulum Sistem Informasi Geografis"},
		"new_curriculum_version": {"2026.1"},
		"code":                   {"SI-5301"},
		"title":                  {"Sistem Informasi Geografis"},
		"schedule_text":          {"Kamis, 10:30 - 13:00 WITA"},
		"curriculum_track":       {"core"},
	}).AssertOK().AssertInertia("Admin/Courses/Show")

	client.AssertDatabaseHas("curriculums", db.Values{
		"title": "Kurikulum Sistem Informasi Geografis",
	})
	client.AssertDatabaseHas("courses", db.Values{
		"classroom_id": as25.ID,
		"title":        "Sistem Informasi Geografis",
	})
}

func TestCurriculumXLSXTemplateDownloadAndImport(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	lecturer, err := model.Query[models.User]().WhereEq("username", "admindani").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Buat kurikulum baru lalu download template XLSX & import kembali
	client.ActingAs(&lecturer).Post("/admin/curriculums", url.Values{
		"title":   {"Kurikulum Uji XLSX"},
		"version": {"2026.1"},
	}).AssertOK().AssertInertia("Admin/Curriculums/Show")

	curr, err := model.Query[models.Curriculum]().WhereEq("title", "Kurikulum Uji XLSX").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	resp := client.ActingAs(&lecturer).Get(fmt.Sprintf("/admin/curriculums/%d/template", curr.ID))
	resp.AssertOK()

	rawXLSX := []byte(resp.Body)
	summary, err := actions.ImportCurriculumXLSX(ctx, curr, rawXLSX)
	if err != nil {
		t.Fatalf("import template xlsx failed: %v", err)
	}
	if summary.LessonsCreated < 16 {
		t.Fatalf("expected at least 16 lessons created from template, got %d", summary.LessonsCreated)
	}
	if summary.QuizzesSynced < 2 {
		t.Fatalf("expected sample quizzes synced from template, got %d", summary.QuizzesSynced)
	}

	client.AssertDatabaseHas("lessons", db.Values{
		"slug":  "p1-pengantar-konsep",
		"title": "Pengantar Konsep Dasar & Ruang Lingkup",
	})

	// Uji template .md pada modul yang SUDAH punya kuis dari XLSX -> tidak menyertakan LABWEB_QUIZ_JSON agar kuis tidak tertimpa
	lessonWithQuiz, err := model.Query[models.Lesson]().WhereEq("slug", "p1-pengantar-konsep").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mdExistingQuizResp := client.ActingAs(&lecturer).Get(fmt.Sprintf("/admin/lessons/%d/template", lessonWithQuiz.ID))
	mdExistingQuizResp.AssertOK()
	if strings.Contains(mdExistingQuizResp.Body, "<!-- LABWEB_QUIZ_JSON") {
		t.Fatalf("expected markdown template for lesson with existing quizzes to omit LABWEB_QUIZ_JSON block")
	}

	// Uji template .md & import Markdown beserta blok LABWEB_QUIZ_JSON pada modul yang BELUM punya kuis
	lessonNoQuiz, err := model.Query[models.Lesson]().WhereEq("slug", "p2-materi-inti").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mdTemplateResp := client.ActingAs(&lecturer).Get(fmt.Sprintf("/admin/lessons/%d/template", lessonNoQuiz.ID))
	mdTemplateResp.AssertOK()
	if !strings.Contains(mdTemplateResp.Body, "LABWEB_QUIZ_JSON") {
		t.Fatalf("expected markdown template for lesson without quizzes to contain LABWEB_QUIZ_JSON block")
	}
	if !strings.Contains(mdTemplateResp.Body, "```mermaid:") || !strings.Contains(mdTemplateResp.Body, "[!TUJUAN]") {
		t.Fatalf("expected markdown template to showcase Mermaid diagram and academic callout syntax")
	}

	mdSummary, err := actions.ImportLessonMarkdown(ctx, &lessonNoQuiz, mdTemplateResp.Body)
	if err != nil {
		t.Fatalf("import lesson markdown failed: %v", err)
	}
	if mdSummary.QuizzesSynced != 1 {
		t.Fatalf("expected 1 quiz question synced from markdown template, got %d", mdSummary.QuizzesSynced)
	}
	if strings.Contains(lessonNoQuiz.ContentMD, "LABWEB_QUIZ_JSON") {
		t.Fatalf("expected LABWEB_QUIZ_JSON block to be stripped from stored content_md")
	}

	// Fitur lampiran PDF sudah dihapus; pastikan endpoint tidak lagi aktif (404)
	client.ActingAs(&lecturer).
		Get(fmt.Sprintf("/lessons/%d/attachment", lessonNoQuiz.ID)).
		AssertStatus(404)
	client.ActingAs(&lecturer).
		Delete(fmt.Sprintf("/admin/lessons/%d/attachment", lessonNoQuiz.ID)).
		AssertStatus(404)

	// Uji update judul modul otomatis memperbarui slug URL
	client.ActingAs(&lecturer).
		PutJSON(fmt.Sprintf("/admin/lessons/%d", lessonNoQuiz.ID), map[string]any{
			"title":             "Dasar HTML & CSS Layout Baru",
			"content_md":        lessonNoQuiz.ContentMD,
			"track":             models.LessonTrackCore,
			"verification_type": models.VerifyQuiz,
			"min_quiz_score":    100,
			"estimated_minutes": 45,
		}).
		AssertRedirect(fmt.Sprintf("/admin/curriculums/%d", curr.ID))
	client.AssertDatabaseHas("lessons", db.Values{
		"id":   lessonNoQuiz.ID,
		"slug": "p2-dasar-html-css-layout-baru",
	})

	// Uji simpan Benang Merah Kurikulum (ai_context) & Import 1 Pertemuan (Chapter Bundle .md)
	client.ActingAs(&lecturer).
		PutJSON(fmt.Sprintf("/admin/curriculums/%d/context", curr.ID), map[string]any{
			"ai_context": "Gunakan studi kasus SIAKAD Kampus secara konsisten dari P1 sampai P16.",
		}).
		AssertRedirect(fmt.Sprintf("/admin/curriculums/%d", curr.ID))
	client.AssertDatabaseHas("curriculums", db.Values{
		"id":         curr.ID,
		"ai_context": "Gunakan studi kasus SIAKAD Kampus secara konsisten dari P1 sampai P16.",
	})

	chapter1, err := model.Query[models.Chapter]().
		WhereEq("curriculum_id", curr.ID).
		WhereEq("meeting_number", 1).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	bundleTemplateResp := client.ActingAs(&lecturer).Get(fmt.Sprintf("/admin/chapters/%d/template", chapter1.ID))
	bundleTemplateResp.AssertOK()
	if !strings.Contains(bundleTemplateResp.Body, "<!-- LABWEB_LESSON: p1-pengantar-konsep -->") {
		t.Fatalf("expected chapter bundle template to contain LABWEB_LESSON marker")
	}

	bundleSummary, err := actions.ImportChapterMarkdownBundle(ctx, chapter1, bundleTemplateResp.Body)
	if err != nil {
		t.Fatalf("import chapter markdown bundle failed: %v", err)
	}
	if bundleSummary.LessonsUpdated < 1 {
		t.Fatalf("expected at least 1 lesson updated from chapter bundle, got %d", bundleSummary.LessonsUpdated)
	}

	// Uji pengosongan pertemuan (menjadi Teori Kelas) & hapus modul satuan
	client.ActingAs(&lecturer).
		Delete(fmt.Sprintf("/admin/chapters/%d/lessons", chapter1.ID)).
		AssertOK().
		AssertInertia("Admin/Curriculums/Show")

	remainingP1, err := model.Query[models.Lesson]().WhereEq("chapter_id", chapter1.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(remainingP1) != 0 {
		t.Fatalf("expected chapter 1 to have 0 lessons after clearing, got %d", len(remainingP1))
	}

	client.ActingAs(&lecturer).
		Delete(fmt.Sprintf("/admin/lessons/%d", lessonNoQuiz.ID)).
		AssertOK().
		AssertInertia("Admin/Curriculums/Show")
	client.AssertDatabaseMissing("lessons", db.Values{"id": lessonNoQuiz.ID})
}

func TestOnDemandPerMeetingWorkflow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	lecturer, err := model.Query[models.User]().WhereEq("username", "admindani").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	as25Class, err := model.Query[models.Classroom]().WhereEq("code", "AS 25").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	studentAS25, err := model.Query[models.User]().WhereEq("username", "25020001").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Buat Mata Kuliah baru + Paket Materi baru -> harus dimulai KOSONG (0 pertemuan)
	client.ActingAs(&lecturer).Post("/admin/courses", url.Values{
		"classroom_id":          {fmt.Sprint(as25Class.ID)},
		"create_new_curriculum": {"true"},
		"new_curriculum_title":  {"Paket Praktik Basis Data"},
		"title":                 {"Basis Data Praktikum"},
		"code":                  {"SI-2401"},
		"curriculum_track":      {"core"},
	}).AssertOK().AssertInertia("Admin/Courses/Show")

	course, err := model.Query[models.Course]().WhereEq("title", "Basis Data Praktikum").First(ctx)
	if err != nil {
		t.Fatalf("find created course: %v", err)
	}
	initialChapters, err := model.Query[models.Chapter]().WhereEq("curriculum_id", course.CurriculumID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(initialChapters) != 0 {
		t.Fatalf("expected 0 initial chapters for on-demand curriculum, got %d", len(initialChapters))
	}

	// 2. Buat Pertemuan 3 (loncat langsung ke P3) beserta 1 modul awal dalam status Draft (Terkunci)
	client.ActingAs(&lecturer).PostJSON(fmt.Sprintf("/admin/courses/%d/chapters", course.ID), map[string]any{
		"meeting_number":               3,
		"title":                        "Praktik Normalisasi & ERD",
		"chapter_type":                 "regular",
		"is_unlocked":                  false,
		"initial_lesson_title":         "Latihan Membuat ERD Toko",
		"initial_lesson_track":         "core",
		"initial_lesson_verification":  "checkpoint",
		"initial_lesson_checkpoint_prompt": "Unggah tautan diagram ERD Anda.",
	}).AssertRedirect(fmt.Sprintf("/admin/courses/%d", course.ID))

	ch3, err := model.Query[models.Chapter]().
		WhereEq("curriculum_id", course.CurriculumID).
		WhereEq("meeting_number", 3).
		First(ctx)
	if err != nil {
		t.Fatalf("expected chapter 3 created: %v", err)
	}
	client.AssertDatabaseHas("course_chapter_states", db.Values{
		"course_id":   course.ID,
		"chapter_id":  ch3.ID,
		"is_unlocked": false,
	})

	// Duplikat nomor pertemuan 3 harus ditolak
	client.ActingAs(&lecturer).PostJSON(fmt.Sprintf("/admin/courses/%d/chapters", course.ID), map[string]any{
		"meeting_number": 3,
		"title":          "Duplikat P3",
		"chapter_type":   "regular",
	}).AssertInvalid("meeting_number")

	// Mahasiswa membuka Reader saat semua pertemuan masih Draft -> tetap OK dengan empty state terkunci
	client.ActingAs(&studentAS25).Get(fmt.Sprintf("/courses/%d/learn", course.ID)).
		AssertOK().
		AssertInertia("Reader/Show")

	// 3. Tambah modul kedua secara manual di Pertemuan 3
	client.ActingAs(&lecturer).PostJSON(fmt.Sprintf("/admin/chapters/%d/lessons", ch3.ID), map[string]any{
		"title":             "Uji Query Relasi SQL",
		"track":             "core",
		"verification_type": "quiz",
		"estimated_minutes": 40,
		"course_id":         course.ID,
	}).AssertRedirect(fmt.Sprintf("/admin/courses/%d", course.ID))

	lessonsP3, err := model.Query[models.Lesson]().WhereEq("chapter_id", ch3.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(lessonsP3) != 2 {
		t.Fatalf("expected 2 lessons in chapter 3, got %d", len(lessonsP3))
	}

	// 4. Edit judul & nomor pertemuan 3 -> 4, lalu buka pertemuan untuk mahasiswa
	client.ActingAs(&lecturer).PutJSON(fmt.Sprintf("/admin/chapters/%d", ch3.ID), map[string]any{
		"meeting_number": 4,
		"title":          "Praktik Normalisasi & Relasi SQL",
		"chapter_type":   "regular",
		"course_id":      course.ID,
	}).AssertRedirect(fmt.Sprintf("/admin/courses/%d", course.ID))

	client.AssertDatabaseHas("chapters", db.Values{
		"id":             ch3.ID,
		"meeting_number": 4,
		"title":          "Praktik Normalisasi & Relasi SQL",
	})

	client.ActingAs(&lecturer).PutJSON(fmt.Sprintf("/admin/courses/%d/chapters/%d", course.ID, ch3.ID), map[string]any{
		"is_unlocked": true,
	}).AssertRedirect(fmt.Sprintf("/admin/courses/%d", course.ID))

	// Mahasiswa kini bisa membuka modul di Pertemuan 4
	client.ActingAs(&studentAS25).Get(fmt.Sprintf("/courses/%d/learn", course.ID)).
		AssertOK().
		AssertInertia("Reader/Show")

	// 5. Hapus pertemuan
	client.ActingAs(&lecturer).Delete(fmt.Sprintf("/admin/chapters/%d?course_id=%d", ch3.ID, course.ID)).
		AssertOK().
		AssertInertia("Admin/Courses/Show")
	client.AssertDatabaseMissing("chapters", db.Values{"id": ch3.ID})

	// 6. Hapus Paket Materi: ditolak saat masih dipakai MK, berhasil setelah MK dihapus
	client.ActingAs(&lecturer).Delete(fmt.Sprintf("/admin/curriculums/%d", course.CurriculumID)).
		AssertOK().
		AssertInertia("Admin/Curriculums/Index")
	client.AssertDatabaseHas("curriculums", db.Values{"id": course.CurriculumID})

	client.ActingAs(&lecturer).Delete(fmt.Sprintf("/admin/courses/%d", course.ID)).
		AssertOK().
		AssertInertia("Admin/Courses/Index")
	client.ActingAs(&lecturer).Delete(fmt.Sprintf("/admin/curriculums/%d", course.CurriculumID)).
		AssertOK().
		AssertInertia("Admin/Curriculums/Index")
	client.AssertDatabaseMissing("curriculums", db.Values{"id": course.CurriculumID})
}

func TestAdminStudentsIndexFilterPaginationAndCRUD(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	lecturer, err := model.Query[models.User]().WhereEq("username", "admindani").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ak24, err := model.Query[models.Classroom]().WhereEq("code", "AK 24").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Halaman semua mahasiswa + pagination + filter per kelas
	client.ActingAs(&lecturer).Get("/admin/students?per_page=2&page=2").
		AssertOK().
		AssertInertia("Admin/Students/Index")
	client.ActingAs(&lecturer).Get(fmt.Sprintf("/admin/students?classroom_id=%d", ak24.ID)).
		AssertOK().
		AssertInertia("Admin/Students/Index")
	client.ActingAs(&lecturer).Get("/admin/students?classroom_id=unassigned").
		AssertOK().
		AssertInertia("Admin/Students/Index")

	// Tambah mahasiswa tanpa kelas, lalu pindahkan ke kelas AK 24, lalu hapus
	client.ActingAs(&lecturer).PostJSON("/admin/students", map[string]any{
		"nim":          "26099901",
		"name":         "Budi Santoso",
		"classroom_id": 0,
	}).AssertRedirect("/admin/students")

	st, err := model.Query[models.User]().WhereEq("username", "26099901").First(ctx)
	if err != nil {
		t.Fatalf("expected created student: %v", err)
	}
	if st.ClassroomID != nil {
		t.Fatalf("expected nil classroom_id for unassigned student")
	}

	client.ActingAs(&lecturer).PutJSON(fmt.Sprintf("/admin/students/%d", st.ID), map[string]any{
		"nim":          "26099901",
		"name":         "Budi Santoso Updated",
		"classroom_id": ak24.ID,
	}).AssertRedirect("/admin/students")
	client.AssertDatabaseHas("users", db.Values{
		"id":           st.ID,
		"name":         "Budi Santoso Updated",
		"classroom_id": ak24.ID,
	})

	// Pindahkan massal kembali ke Tanpa Kelas, lalu ke AK 24
	client.ActingAs(&lecturer).PostJSON("/admin/students/bulk-assign", map[string]any{
		"student_ids":  []int64{st.ID},
		"classroom_id": 0,
	}).AssertRedirect("/admin/students")
	movedBack, _ := model.Find[models.User](ctx, st.ID)
	if movedBack.ClassroomID != nil {
		t.Fatalf("expected nil classroom_id after bulk assign to 0")
	}

	client.ActingAs(&lecturer).PostJSON("/admin/students/bulk-assign", map[string]any{
		"student_ids":  []int64{st.ID},
		"classroom_id": ak24.ID,
	}).AssertRedirect("/admin/students")
	client.AssertDatabaseHas("users", db.Values{
		"id":           st.ID,
		"classroom_id": ak24.ID,
	})

	client.ActingAs(&lecturer).Delete(fmt.Sprintf("/admin/students/%d?from=students", st.ID)).
		AssertOK().
		AssertInertia("Admin/Students/Index")
	client.AssertDatabaseMissing("users", db.Values{"id": st.ID})
}
