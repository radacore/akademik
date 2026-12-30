package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrXLSXInvalid      = errors.New("file harus berformat Excel (.xlsx) yang valid")
	ErrXLSXEmpty        = errors.New("tidak ditemukan baris modul yang valid pada sheet 'Modul'")
	ErrXLSXMissingSheet = errors.New("sheet 'Modul' tidak ditemukan di dalam file Excel")
)

type CurriculumImportSummary struct {
	ChaptersUpdated int `json:"chapters_updated"`
	LessonsCreated  int `json:"lessons_created"`
	LessonsUpdated  int `json:"lessons_updated"`
	LessonsRemoved  int `json:"lessons_removed"`
	QuizzesSynced   int `json:"quizzes_synced"`
	SkippedRows     int `json:"skipped_rows"`
}

type ImportCurriculumOptions struct {
	ReplaceMissing bool
}

func BuildCurriculumTemplateXLSX(curriculumTitle string) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	// Sheet 1: Modul (Silabus & Struktur 16 Pertemuan — tanpa konten_markdown)
	f.SetSheetName("Sheet1", "Modul")
	modulHeaders := []string{
		"pertemuan",
		"judul_pertemuan",
		"slug_modul",
		"judul_modul",
		"jalur",
		"tipe_verifikasi",
		"estimasi_menit",
		"skor_min_kuis",
		"instruksi_checkpoint",
	}

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#0E4D45"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "left", WrapText: true},
	})
	bodyStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
	})

	for idx, h := range modulHeaders {
		cell, _ := excelize.CoordinatesToCellName(idx+1, 1)
		_ = f.SetCellValue("Modul", cell, h)
		_ = f.SetCellStyle("Modul", cell, cell, headerStyle)
	}
	_ = f.SetRowHeight("Modul", 1, 26)
	_ = f.SetPanes("Modul", &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})

	colWidths := map[string]float64{
		"A": 12, "B": 34, "C": 28, "D": 40, "E": 14,
		"F": 16, "G": 16, "H": 15, "I": 44,
	}
	for col, w := range colWidths {
		_ = f.SetColWidth("Modul", col, col, w)
	}

	sampleRows := [][]any{
		{
			1,
			"Pengantar " + curriculumTitle,
			"p1-pengantar-konsep",
			"Pengantar Konsep Dasar & Ruang Lingkup",
			"core",
			"quiz",
			35,
			67,
			"",
		},
		{
			2,
			"Materi Pertemuan 2",
			"p2-materi-inti",
			"Judul Modul Pertemuan 2 (Ganti Sesuai RPS)",
			"core",
			"quiz",
			35,
			67,
			"",
		},
	}
	for m := 3; m <= 16; m++ {
		if m == 8 {
			sampleRows = append(sampleRows, []any{
				8,
				"Ujian Tengah Semester (UTS)",
				"p8-panduan-uts",
				"Kisi-Kisi & Persiapan UTS",
				"core",
				"checkpoint",
				40,
				100,
				"Tuliskan ringkasan kesiapan UTS dan tautan dokumen/repositori latihan Pertemuan 1-7 Anda.",
			})
			continue
		}
		if m == 16 {
			sampleRows = append(sampleRows, []any{
				16,
				"Ujian Akhir Semester (UAS)",
				"p16-presentasi-uas",
				"Panduan Presentasi & Demo Akhir UAS",
				"core",
				"checkpoint",
				45,
				100,
				"Tuliskan judul proyek final, anggota tim, serta tautan hasil karya yang akan dipresentasikan saat UAS.",
			})
			continue
		}
		sampleRows = append(sampleRows, []any{
			m,
			fmt.Sprintf("Materi Pertemuan %d", m),
			fmt.Sprintf("p%d-materi-inti", m),
			fmt.Sprintf("Judul Modul Pertemuan %d (Ganti Sesuai RPS)", m),
			"core",
			"quiz",
			35,
			67,
			"",
		})
	}

	for rIdx, row := range sampleRows {
		rowNum := rIdx + 2
		for cIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, rowNum)
			_ = f.SetCellValue("Modul", cell, val)
			_ = f.SetCellStyle("Modul", cell, cell, bodyStyle)
		}
	}

	// Sheet 2: Kuis
	_, _ = f.NewSheet("Kuis")
	kuisHeaders := []string{
		"slug_modul",
		"pertanyaan",
		"opsi_a",
		"opsi_b",
		"opsi_c",
		"opsi_d",
		"kunci",
		"penjelasan",
	}
	for idx, h := range kuisHeaders {
		cell, _ := excelize.CoordinatesToCellName(idx+1, 1)
		_ = f.SetCellValue("Kuis", cell, h)
		_ = f.SetCellStyle("Kuis", cell, cell, headerStyle)
	}
	_ = f.SetRowHeight("Kuis", 1, 26)
	_ = f.SetPanes("Kuis", &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})

	kuisWidths := map[string]float64{
		"A": 28, "B": 46, "C": 28, "D": 28, "E": 28, "F": 28, "G": 10, "H": 44,
	}
	for col, w := range kuisWidths {
		_ = f.SetColWidth("Kuis", col, col, w)
	}

	sampleQuizzes := [][]any{
		{
			"p1-pengantar-konsep",
			"Contoh Soal 1: Apa tujuan utama mempelajari mata kuliah ini di pertemuan pertama?",
			"Memahami ruang lingkup, konsep dasar, dan alur praktik semester",
			"Langsung mengerjakan UAS tanpa latihan",
			"Menghafal definisi tanpa praktik",
			"Mengabaikan rancangan sistem",
			"a",
			"Pertemuan pertama membangun pondasi konsep dan arah praktik sepanjang 16 pertemuan.",
		},
		{
			"p1-pengantar-konsep",
			"Contoh Soal 2: Bagaimana cara terbaik menuntaskan modul praktik mandiri?",
			"Hanya membaca judul tanpa praktik",
			"Mempraktikkan langkah demi langkah lalu menjawab Mini Kuis verifikasi",
			"Menunggu minggu ke-16",
			"Menyalin hasil orang lain",
			"b",
			"Praktik bertahap dan verifikasi kuis memastikan pemahaman benar-benar terbentuk.",
		},
	}
	for rIdx, row := range sampleQuizzes {
		rowNum := rIdx + 2
		for cIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, rowNum)
			_ = f.SetCellValue("Kuis", cell, val)
			_ = f.SetCellStyle("Kuis", cell, cell, bodyStyle)
		}
	}

	// Sheet 3: Panduan
	_, _ = f.NewSheet("Panduan")
	_ = f.SetColWidth("Panduan", "A", "A", 28)
	_ = f.SetColWidth("Panduan", "B", "B", 82)
	guideRows := [][]any{
		{"Aturan Pengisian", "Penjelasan"},
		{"Sheet 'Modul'", "Berisi kerangka silabus & daftar modul praktik (tanpa isi Markdown panjang). Tidak wajib mengisi semua 16 pertemuan — cukup masukkan pertemuan yang memiliki praktik, studi kasus, tugas, UTS, atau UAS."},
		{"Kolom 'pertemuan'", "Angka 1 sampai 16 (boleh loncat, misal P2, P4, P5, P8, P10, P16). Pertemuan teori tatap muka tanpa praktik cukup dilewati dan akan otomatis disembunyikan dari mahasiswa."},
		{"Kolom 'slug_modul'", "Kode unik huruf kecil & tanda hubung (contoh: p1-pengantar-aps). Dipakai untuk menghubungkan soal pada sheet 'Kuis'."},
		{"Kolom 'jalur'", "Isi 'core' (Jalur Inti / wajib semua) atau 'extension' (Ekstensi / wajib untuk kelas target Lengkap)."},
		{"Kolom 'tipe_verifikasi'", "Isi 'quiz' (Mini Kuis di sheet Kuis), 'checkpoint' (input teks/tautan bukti praktik), atau 'none'."},
		{"Sheet 'Kuis' (Opsional)", "Tambahkan 2-3 baris soal per slug_modul. Kolom 'kunci' wajib diisi a, b, c, atau d. Soal kuis juga bisa diimpor bersama file .md di halaman Edit Modul."},
		{"Mode Upsert Aman", "Import ulang file Excel tidak menimpa isi Markdown modul yang sudah Anda tulis dan tidak menghapus progres mahasiswa."},
	}
	for rIdx, row := range guideRows {
		rowNum := rIdx + 1
		for cIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, rowNum)
			_ = f.SetCellValue("Panduan", cell, val)
			if rIdx == 0 {
				_ = f.SetCellStyle("Panduan", cell, cell, headerStyle)
			} else {
				_ = f.SetCellStyle("Panduan", cell, cell, bodyStyle)
			}
		}
	}

	f.SetActiveSheet(0)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("write xlsx template: %w", err)
	}
	return buf.Bytes(), nil
}

type parsedModulRow struct {
	MeetingNumber    int16
	ChapterTitle     string
	Slug             string
	Title            string
	Track            string
	VerificationType string
	EstimatedMinutes int16
	MinQuizScore     int16
	CheckpointPrompt string
	ContentMD        string
}

type ParsedQuizRow struct {
	Slug         string              `json:"slug,omitempty"`
	QuestionText string              `json:"question_text"`
	Options      []models.QuizOption `json:"options"`
	CorrectKey   string              `json:"correct_key"`
	Explanation  string              `json:"explanation"`
}

var nonSlugRx = regexp.MustCompile(`[^a-z0-9]+`)

func slugifyText(s string) string {
	out := nonSlugRx.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-")
	return strings.Trim(out, "-")
}

func ImportCurriculumXLSX(ctx context.Context, curriculum models.Curriculum, raw []byte) (CurriculumImportSummary, error) {
	return ImportCurriculumXLSXWithOptions(ctx, curriculum, raw, ImportCurriculumOptions{})
}

func ImportCurriculumXLSXWithOptions(ctx context.Context, curriculum models.Curriculum, raw []byte, opts ImportCurriculumOptions) (CurriculumImportSummary, error) {
	f, err := excelize.OpenReader(bytes.NewReader(raw))
	if err != nil {
		return CurriculumImportSummary{}, ErrXLSXInvalid
	}
	defer func() { _ = f.Close() }()

	sheetName := findSheetIgnoreCase(f.GetSheetList(), "Modul")
	if sheetName == "" {
		return CurriculumImportSummary{}, ErrXLSXMissingSheet
	}

	rawModulRows, err := f.GetRows(sheetName)
	if err != nil {
		return CurriculumImportSummary{}, fmt.Errorf("read Modul sheet: %w", err)
	}
	if len(rawModulRows) < 2 {
		return CurriculumImportSummary{}, ErrXLSXEmpty
	}

	colIdx := mapHeaders(rawModulRows[0])
	_, hasContentCol := colIdx["konten_markdown"]
	var moduls []parsedModulRow
	skipped := 0

	for i := 1; i < len(rawModulRows); i++ {
		r := rawModulRows[i]
		meetingStr := cellVal(r, colIdx, "pertemuan", 0)
		title := cellVal(r, colIdx, "judul_modul", 3)

		if meetingStr == "" && title == "" {
			continue
		}

		meetingInt, err := strconv.Atoi(meetingStr)
		if err != nil || meetingInt < 1 || meetingInt > 16 || title == "" {
			skipped++
			continue
		}

		chTitle := cellVal(r, colIdx, "judul_pertemuan", 1)
		slug := slugifyText(cellVal(r, colIdx, "slug_modul", 2))
		if slug == "" {
			slug = fmt.Sprintf("p%d-%s", meetingInt, slugifyText(title))
		}
		if len(slug) > 140 {
			slug = slug[:140]
		}

		track := strings.ToLower(cellVal(r, colIdx, "jalur", 4))
		if track != models.LessonTrackExtension {
			track = models.LessonTrackCore
		}

		verifyType := strings.ToLower(cellVal(r, colIdx, "tipe_verifikasi", 5))
		switch verifyType {
		case models.VerifyCheckpoint, models.VerifyNone, models.VerifyQuiz:
		default:
			verifyType = models.VerifyQuiz
		}

		estMinutes := int16(30)
		if v, err := strconv.Atoi(cellVal(r, colIdx, "estimasi_menit", 6)); err == nil && v > 0 && v <= 300 {
			estMinutes = int16(v)
		}

		minScore := int16(67)
		if v, err := strconv.Atoi(cellVal(r, colIdx, "skor_min_kuis", 7)); err == nil && v >= 50 && v <= 100 {
			minScore = int16(v)
		}

		checkpointPrompt := cellVal(r, colIdx, "instruksi_checkpoint", 8)
		content := ""
		if hasContentCol {
			content = cellVal(r, colIdx, "konten_markdown", -1)
		}

		moduls = append(moduls, parsedModulRow{
			MeetingNumber:    int16(meetingInt),
			ChapterTitle:     chTitle,
			Slug:             slug,
			Title:            title,
			Track:            track,
			VerificationType: verifyType,
			EstimatedMinutes: estMinutes,
			MinQuizScore:     minScore,
			CheckpointPrompt: checkpointPrompt,
			ContentMD:        content,
		})
	}

	if len(moduls) == 0 {
		return CurriculumImportSummary{}, ErrXLSXEmpty
	}

	// Parse optional sheet 'Kuis'
	quizzesBySlug := make(map[string][]ParsedQuizRow)
	if kuisSheet := findSheetIgnoreCase(f.GetSheetList(), "Kuis"); kuisSheet != "" {
		rawKuisRows, err := f.GetRows(kuisSheet)
		if err == nil && len(rawKuisRows) >= 2 {
			kCol := mapHeaders(rawKuisRows[0])
			for i := 1; i < len(rawKuisRows); i++ {
				r := rawKuisRows[i]
				slug := slugifyText(cellVal(r, kCol, "slug_modul", 0))
				qText := cellVal(r, kCol, "pertanyaan", 1)
				if slug == "" || qText == "" {
					continue
				}
				opts := make([]models.QuizOption, 0, 4)
				for _, pair := range []struct {
					key  string
					name string
					pos  int
				}{
					{"a", "opsi_a", 2},
					{"b", "opsi_b", 3},
					{"c", "opsi_c", 4},
					{"d", "opsi_d", 5},
				} {
					if txt := cellVal(r, kCol, pair.name, pair.pos); txt != "" {
						opts = append(opts, models.QuizOption{Key: pair.key, Text: txt})
					}
				}
				if len(opts) < 2 {
					continue
				}
				correct := strings.ToLower(cellVal(r, kCol, "kunci", 6))
				if correct != "a" && correct != "b" && correct != "c" && correct != "d" {
					correct = opts[0].Key
				}
				exp := cellVal(r, kCol, "penjelasan", 7)
				quizzesBySlug[slug] = append(quizzesBySlug[slug], ParsedQuizRow{
					Slug:         slug,
					QuestionText: qText,
					Options:      opts,
					CorrectKey:   correct,
					Explanation:  exp,
				})
			}
		}
	}

	summary := CurriculumImportSummary{SkippedRows: skipped}

	err = db.Transaction(ctx, func(tx context.Context) error {
		chapterByMeeting := make(map[int16]models.Chapter)
		updatedMeetings := make(map[int16]bool)
		sortCounter := make(map[int16]int32)
		importedLessonIDs := make(map[int64]bool)
		hasPlaceholderInFile := false
		for _, m := range moduls {
			if m.Slug == "p1-pengantar-mata-kuliah" {
				hasPlaceholderInFile = true
				break
			}
		}

		linkedCourses, _ := model.Query[models.Course]().WhereEq("curriculum_id", curriculum.ID).Get(tx)

		// Hapus placeholder bawaan Pertemuan 1 meski Excel praktik baru mulai di pertemuan > 1
		if !hasPlaceholderInFile {
			if ch1, ch1Err := model.Query[models.Chapter]().
				WhereEq("curriculum_id", curriculum.ID).
				WhereEq("meeting_number", int16(1)).
				First(tx); ch1Err == nil {
				if ph, phErr := model.Query[models.Lesson]().
					WhereEq("chapter_id", ch1.ID).
					WhereEq("slug", "p1-pengantar-mata-kuliah").
					First(tx); phErr == nil {
					_ = model.Delete(tx, &ph)
				}
			}
		}

		for _, m := range moduls {
			ch, ok := chapterByMeeting[m.MeetingNumber]
			if !ok {
				existingCh, findErr := model.Query[models.Chapter]().
					WhereEq("curriculum_id", curriculum.ID).
					WhereEq("meeting_number", m.MeetingNumber).
					First(tx)
				if findErr != nil {
					chType := models.ChapterRegular
					if m.MeetingNumber == 8 {
						chType = models.ChapterUTS
					} else if m.MeetingNumber == 16 {
						chType = models.ChapterUAS
					}
					chTitle := m.ChapterTitle
					if chTitle == "" {
						chTitle = fmt.Sprintf("Materi Pertemuan %d", m.MeetingNumber)
					}
					existingCh = models.Chapter{
						CurriculumID:  curriculum.ID,
						MeetingNumber: m.MeetingNumber,
						Title:         chTitle,
						ChapterType:   chType,
						SortOrder:     int32(m.MeetingNumber),
					}
					if err := model.Create(tx, &existingCh); err != nil {
						return err
					}
					for _, co := range linkedCourses {
						st := models.CourseChapterState{
							CourseID:   co.ID,
							ChapterID:  existingCh.ID,
							IsUnlocked: true,
						}
						_ = model.Create(tx, &st)
					}
					updatedMeetings[m.MeetingNumber] = true
				} else if m.ChapterTitle != "" && !updatedMeetings[m.MeetingNumber] {
					existingCh.Title = m.ChapterTitle
					if err := model.Save(tx, &existingCh); err != nil {
						return err
					}
					updatedMeetings[m.MeetingNumber] = true
				}
				ch = existingCh
				chapterByMeeting[m.MeetingNumber] = ch
			}

			sortCounter[m.MeetingNumber]++
			var promptPtr *string
			if m.CheckpointPrompt != "" {
				p := m.CheckpointPrompt
				promptPtr = &p
			}

			lesson, lErr := model.Query[models.Lesson]().
				WhereEq("chapter_id", ch.ID).
				WhereEq("slug", m.Slug).
				First(tx)
			if lErr != nil {
				initialMD := m.ContentMD
				if initialMD == "" {
					initialMD = fmt.Sprintf("## %s\n\nMateri pertemuan %d siap diisi melalui fitur **Import Markdown (.md)** pada halaman **Edit Materi**.", m.Title, m.MeetingNumber)
				}
				lesson = models.Lesson{
					ChapterID:        ch.ID,
					Slug:             m.Slug,
					Title:            m.Title,
					ContentMD:        initialMD,
					Track:            m.Track,
					VerificationType: m.VerificationType,
					CheckpointPrompt: promptPtr,
					MinQuizScore:     m.MinQuizScore,
					EstimatedMinutes: m.EstimatedMinutes,
					SortOrder:        sortCounter[m.MeetingNumber],
				}
				if err := model.Create(tx, &lesson); err != nil {
					return err
				}
				summary.LessonsCreated++
			} else {
				lesson.Title = m.Title
				if m.ContentMD != "" {
					lesson.ContentMD = m.ContentMD
				}
				lesson.Track = m.Track
				lesson.VerificationType = m.VerificationType
				lesson.CheckpointPrompt = promptPtr
				lesson.MinQuizScore = m.MinQuizScore
				lesson.EstimatedMinutes = m.EstimatedMinutes
				lesson.SortOrder = sortCounter[m.MeetingNumber]
				if err := model.Save(tx, &lesson); err != nil {
					return err
				}
				summary.LessonsUpdated++
			}
			importedLessonIDs[lesson.ID] = true

			if qs, hasQuiz := quizzesBySlug[m.Slug]; hasQuiz && len(qs) > 0 {
				if err := SyncLessonQuizzes(tx, lesson.ID, qs); err != nil {
					return err
				}
				summary.QuizzesSynced += len(qs)
			}
		}

		if opts.ReplaceMissing {
			allChapters, chErr := model.Query[models.Chapter]().
				WhereEq("curriculum_id", curriculum.ID).
				Get(tx)
			if chErr != nil {
				return chErr
			}
			for _, ch := range allChapters {
				existingLessons, lErr := model.Query[models.Lesson]().
					WhereEq("chapter_id", ch.ID).
					Get(tx)
				if lErr != nil {
					return lErr
				}
				for _, oldL := range existingLessons {
					if !importedLessonIDs[oldL.ID] {
						DeleteStoredFile(ctx, oldL.AttachmentPath)
						if err := model.Delete(tx, &oldL); err != nil {
							return err
						}
						summary.LessonsRemoved++
					}
				}
			}
		}

		summary.ChaptersUpdated = len(updatedMeetings)
		return nil
	})
	if err != nil {
		return summary, fmt.Errorf("import curriculum xlsx: %w", err)
	}

	return summary, nil
}

func SyncLessonQuizzes(ctx context.Context, lessonID int64, qs []ParsedQuizRow) error {
	existing, err := model.Query[models.QuizQuestion]().
		WhereEq("lesson_id", lessonID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	for idx, qRow := range qs {
		optsBytes, err := json.Marshal(qRow.Options)
		if err != nil {
			return err
		}
		var expPtr *string
		if qRow.Explanation != "" {
			e := qRow.Explanation
			expPtr = &e
		}
		if idx < len(existing) {
			q := existing[idx]
			q.QuestionText = qRow.QuestionText
			q.OptionsJSON = string(optsBytes)
			q.CorrectKey = qRow.CorrectKey
			q.Explanation = expPtr
			q.SortOrder = int16(idx + 1)
			if err := model.Save(ctx, &q); err != nil {
				return err
			}
			continue
		}
		q := models.QuizQuestion{
			LessonID:     lessonID,
			QuestionText: qRow.QuestionText,
			OptionsJSON:  string(optsBytes),
			CorrectKey:   qRow.CorrectKey,
			Explanation:  expPtr,
			SortOrder:    int16(idx + 1),
		}
		if err := model.Create(ctx, &q); err != nil {
			return err
		}
	}

	for i := len(qs); i < len(existing); i++ {
		if err := model.Delete(ctx, &existing[i]); err != nil {
			return err
		}
	}
	return nil
}

var quizBlockRx = regexp.MustCompile(`(?s)<!--\s*LABWEB_QUIZ_JSON\s*(.*?)\s*-->`)

type LessonMDImportSummary struct {
	ContentLength int
	QuizzesSynced int
}

func BuildLessonTemplateMD(curriculumTitle string, meetingNum int16, chapterTitle string, lesson models.Lesson, existingQuizCount int) string {
	var footer string
	switch lesson.VerificationType {
	case models.VerifyQuiz:
		if existingQuizCount > 0 {
			footer = fmt.Sprintf(`<!-- Catatan: Modul ini sudah memiliki %d soal Mini Kuis aktif di database (dari import Paket Materi / sebelumnya).
Biarkan tanpa blok LABWEB_QUIZ_JSON agar soal kuis yang sudah ada tidak tertimpa. -->
`, existingQuizCount)
		} else {
			footer = `<!-- LABWEB_QUIZ_JSON
[
  {
    "question_text": "Contoh Pertanyaan 1 sesuai materi modul ini?",
    "options": [
      { "key": "a", "text": "Pilihan jawaban A" },
      { "key": "b", "text": "Pilihan jawaban B" },
      { "key": "c", "text": "Pilihan jawaban C" },
      { "key": "d", "text": "Pilihan jawaban D" }
    ],
    "correct_key": "a",
    "explanation": "Penjelasan singkat mengapa pilihan A benar."
  }
]
-->
`
		}
	case models.VerifyCheckpoint:
		prompt := "Tuliskan instruksi hasil praktik / deliverable yang wajib dikumpulkan mahasiswa."
		if lesson.CheckpointPrompt != nil && strings.TrimSpace(*lesson.CheckpointPrompt) != "" {
			prompt = strings.TrimSpace(*lesson.CheckpointPrompt)
		}
		footer = fmt.Sprintf(`## Checklist Checkpoint Praktik

- Target verifikasi: %s
`, prompt)
	default:
		footer = ""
	}

	return fmt.Sprintf(`> [!TUJUAN] Tujuan Belajar
> Setelah menuntaskan modul ini, mahasiswa mampu memahami konsep inti **%s** dan menerapkannya pada studi kasus nyata.

## Langkah 1 - Konsep Inti & Perbandingan

Tuliskan penjelasan konsep secara detail, terstruktur, dan ramah mahasiswa untuk **%s — Pertemuan %d (%s)**.

| Aspek | Konsep A | Konsep B |
| :--- | :--- | :--- |
| Pengertian | Penjelasan singkat konsep A | Penjelasan singkat konsep B |
| Contoh Nyata | Contoh penerapan A di lapangan | Contoh penerapan B di lapangan |

## Langkah 2 - Visualisasi Alur & Studi Kasus

Gunakan blok diagram `+"```mermaid:judul-diagram```"+` agar LabWeb merender diagram vektor SVG asli yang rapi dan dapat diperbesar:

`+"```mermaid:alur-konsep-utama"+`
flowchart LR
    A["Input (Data)"] --> B["Proses (Pengolahan)"]
    B --> C["Penyimpanan (Basis Data)"]
    B --> D["Output (Informasi)"]
    D --> E["Pengambilan Keputusan"]
`+"```"+`

> [!STUDI-KASUS] Contoh Penerapan di Lapangan
> Ceritakan skenario nyata di industri atau lingkungan kampus agar mahasiswa melihat relevansi langsung dari konsep yang dipelajari.

> [!PERHATIAN] Kesalahan Umum Mahasiswa
> Jelaskan miskonsepsi yang sering terjadi dan cara menghindarinya.

## Langkah 3 - Latihan & Checklist Mandiri

1. Jelaskan langkah uji coba atau analisis yang harus dilakukan mahasiswa secara mandiri.
2. Berikan kriteria hasil kerja yang baik sebagai bahan evaluasi diri.

- [ ] Memahami perbedaan konsep utama pada tabel perbandingan.
- [ ] Mampu menjelaskan alur pada diagram visual dengan bahasa sendiri.
- [ ] Menyelesaikan latihan mandiri sebelum masuk ke verifikasi modul.

%s`, lesson.Title, curriculumTitle, meetingNum, chapterTitle, footer)
}

func ImportLessonMarkdown(ctx context.Context, lesson *models.Lesson, rawMD string) (LessonMDImportSummary, error) {
	cleaned := strings.TrimSpace(strings.TrimPrefix(rawMD, "\uFEFF"))
	if cleaned == "" {
		return LessonMDImportSummary{}, errors.New("konten Markdown tidak boleh kosong")
	}

	var parsedQuizzes []ParsedQuizRow
	if match := quizBlockRx.FindStringSubmatch(cleaned); len(match) == 2 {
		jsonPayload := strings.TrimSpace(match[1])
		var decoded []ParsedQuizRow
		if err := json.Unmarshal([]byte(jsonPayload), &decoded); err != nil {
			return LessonMDImportSummary{}, fmt.Errorf("format blok LABWEB_QUIZ_JSON tidak valid: %w", err)
		}
		for _, q := range decoded {
			if strings.TrimSpace(q.QuestionText) == "" || len(q.Options) < 2 {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(q.CorrectKey))
			if key == "" {
				key = q.Options[0].Key
			}
			parsedQuizzes = append(parsedQuizzes, ParsedQuizRow{
				QuestionText: strings.TrimSpace(q.QuestionText),
				Options:      q.Options,
				CorrectKey:   key,
				Explanation:  strings.TrimSpace(q.Explanation),
			})
		}
		cleaned = strings.TrimSpace(quizBlockRx.ReplaceAllString(cleaned, ""))
	}

	if cleaned == "" {
		return LessonMDImportSummary{}, errors.New("konten materi Markdown di luar blok kuis tidak boleh kosong")
	}

	err := db.Transaction(ctx, func(tx context.Context) error {
		lesson.ContentMD = cleaned
		if err := model.Save(tx, lesson); err != nil {
			return err
		}
		if len(parsedQuizzes) > 0 {
			if err := SyncLessonQuizzes(tx, lesson.ID, parsedQuizzes); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return LessonMDImportSummary{}, fmt.Errorf("import lesson markdown: %w", err)
	}

	return LessonMDImportSummary{
		ContentLength: len(cleaned),
		QuizzesSynced: len(parsedQuizzes),
	}, nil
}

func HasRealLessonContent(contentMD string) bool {
	trimmed := strings.TrimSpace(contentMD)
	if len(trimmed) < 160 {
		return false
	}
	if strings.Contains(trimmed, "siap diisi melalui fitur **Import Markdown") {
		return false
	}
	return true
}

func BuildLessonContextSummary(contentMD string) string {
	if !HasRealLessonContent(contentMD) {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(contentMD, "\r\n", "\n"), "\n")
	var headings []string
	var highlights []string
	inCode := false
	for _, raw := range lines {
		t := strings.TrimSpace(raw)
		if strings.HasPrefix(t, "```") {
			inCode = !inCode
			continue
		}
		if inCode || t == "" || strings.HasPrefix(t, "|") || strings.HasPrefix(t, "<!--") {
			continue
		}
		if strings.HasPrefix(t, "## ") || strings.HasPrefix(t, "### ") {
			h := strings.TrimSpace(strings.TrimLeft(t, "#"))
			if h != "" && len(headings) < 8 {
				headings = append(headings, h)
			}
			continue
		}
		if len(highlights) < 3 && len(t) >= 35 {
			cleanLine := strings.TrimSpace(strings.TrimPrefix(t, ">"))
			if strings.HasPrefix(cleanLine, "[!") {
				continue
			}
			if len(cleanLine) > 160 {
				cleanLine = cleanLine[:157] + "..."
			}
			if cleanLine != "" {
				highlights = append(highlights, cleanLine)
			}
		}
	}

	var parts []string
	if len(headings) > 0 {
		parts = append(parts, "Topik/Heading: "+strings.Join(headings, " | "))
	}
	if len(highlights) > 0 {
		parts = append(parts, "Ringkasan awal: "+strings.Join(highlights, " "))
	}
	summary := strings.Join(parts, "\n")
	if len(summary) > 650 {
		summary = summary[:647] + "..."
	}
	return summary
}

var lessonBundleMarkerRx = regexp.MustCompile(`(?im)^\s*<!--\s*LABWEB_LESSON\s*:\s*([a-zA-Z0-9_-]+)\s*-->\s*$`)

type ChapterBundleImportSummary struct {
	LessonsUpdated int
	QuizzesSynced  int
	UpdatedSlugs   []string
	IgnoredSlugs   []string
}

func BuildChapterTemplateMD(curriculumTitle string, chapter models.Chapter, lessons []models.Lesson, quizCounts map[int64]int) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("<!-- TEMPLATE 1 PERTEMUAN LABWEB: %s — Pertemuan %d (%s) -->\n", curriculumTitle, chapter.MeetingNumber, chapter.Title))
	b.WriteString("<!-- JANGAN UBAH BARIS PENANDA <!-- LABWEB_LESSON: slug --> DI BAWAH INI -->\n\n")

	for idx, l := range lessons {
		if idx > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(fmt.Sprintf("<!-- LABWEB_LESSON: %s -->\n\n", l.Slug))
		b.WriteString(BuildLessonTemplateMD(curriculumTitle, chapter.MeetingNumber, chapter.Title, l, quizCounts[l.ID]))
	}
	return b.String()
}

func ImportChapterMarkdownBundle(ctx context.Context, chapter models.Chapter, rawMD string) (ChapterBundleImportSummary, error) {
	cleaned := strings.TrimSpace(strings.TrimPrefix(rawMD, "\uFEFF"))
	cleaned = strings.ReplaceAll(cleaned, "\r\n", "\n")
	if cleaned == "" {
		return ChapterBundleImportSummary{}, errors.New("file Markdown pertemuan tidak boleh kosong")
	}

	matches := lessonBundleMarkerRx.FindAllStringSubmatchIndex(cleaned, -1)
	if len(matches) == 0 {
		return ChapterBundleImportSummary{}, errors.New("penanda <!-- LABWEB_LESSON: slug_modul --> tidak ditemukan. Gunakan format template 1 pertemuan atau salin prompt AI 1 Pertemuan.")
	}

	lessons, err := model.Query[models.Lesson]().
		WhereEq("chapter_id", chapter.ID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return ChapterBundleImportSummary{}, err
	}
	bySlug := make(map[string]models.Lesson, len(lessons))
	for _, l := range lessons {
		bySlug[strings.ToLower(strings.TrimSpace(l.Slug))] = l
	}

	type parsedSection struct {
		lesson  models.Lesson
		content string
		quizzes []ParsedQuizRow
	}
	sections := make([]parsedSection, 0, len(matches))
	var ignored []string

	for i, m := range matches {
		slug := strings.ToLower(strings.TrimSpace(cleaned[m[2]:m[3]]))
		bodyStart := m[1]
		bodyEnd := len(cleaned)
		if i+1 < len(matches) {
			bodyEnd = matches[i+1][0]
		}
		body := strings.TrimSpace(cleaned[bodyStart:bodyEnd])

		lesson, ok := bySlug[slug]
		if !ok {
			ignored = append(ignored, slug)
			continue
		}

		var parsedQuizzes []ParsedQuizRow
		if qMatch := quizBlockRx.FindStringSubmatch(body); len(qMatch) == 2 {
			jsonPayload := strings.TrimSpace(qMatch[1])
			var decoded []ParsedQuizRow
			if err := json.Unmarshal([]byte(jsonPayload), &decoded); err != nil {
				return ChapterBundleImportSummary{}, fmt.Errorf("blok LABWEB_QUIZ_JSON pada modul %s tidak valid: %w", slug, err)
			}
			for _, q := range decoded {
				if strings.TrimSpace(q.QuestionText) == "" || len(q.Options) < 2 {
					continue
				}
				key := strings.ToLower(strings.TrimSpace(q.CorrectKey))
				if key == "" {
					key = q.Options[0].Key
				}
				parsedQuizzes = append(parsedQuizzes, ParsedQuizRow{
					QuestionText: strings.TrimSpace(q.QuestionText),
					Options:      q.Options,
					CorrectKey:   key,
					Explanation:  strings.TrimSpace(q.Explanation),
				})
			}
			body = strings.TrimSpace(quizBlockRx.ReplaceAllString(body, ""))
		}

		if body == "" {
			return ChapterBundleImportSummary{}, fmt.Errorf("isi materi untuk modul %s tidak boleh kosong", slug)
		}

		sections = append(sections, parsedSection{
			lesson:  lesson,
			content: body,
			quizzes: parsedQuizzes,
		})
	}

	if len(sections) == 0 {
		return ChapterBundleImportSummary{}, errors.New("tidak ada slug modul pada file yang cocok dengan modul di pertemuan ini")
	}

	summary := ChapterBundleImportSummary{
		IgnoredSlugs: ignored,
	}
	err = db.Transaction(ctx, func(tx context.Context) error {
		for _, sec := range sections {
			l := sec.lesson
			l.ContentMD = sec.content
			if err := model.Save(tx, &l); err != nil {
				return err
			}
			summary.LessonsUpdated++
			summary.UpdatedSlugs = append(summary.UpdatedSlugs, l.Slug)
			if len(sec.quizzes) > 0 {
				if err := SyncLessonQuizzes(tx, l.ID, sec.quizzes); err != nil {
					return err
				}
				summary.QuizzesSynced += len(sec.quizzes)
			}
		}
		return nil
	})
	if err != nil {
		return ChapterBundleImportSummary{}, fmt.Errorf("import chapter markdown bundle: %w", err)
	}

	return summary, nil
}

func findSheetIgnoreCase(sheets []string, target string) string {
	for _, s := range sheets {
		if strings.EqualFold(strings.TrimSpace(s), target) {
			return s
		}
	}
	return ""
}

func mapHeaders(row []string) map[string]int {
	m := make(map[string]int, len(row))
	for i, cell := range row {
		key := strings.ToLower(strings.TrimSpace(cell))
		if key != "" {
			m[key] = i
		}
	}
	return m
}

func cellVal(row []string, headers map[string]int, name string, fallbackIdx int) string {
	idx := fallbackIdx
	if found, ok := headers[name]; ok {
		idx = found
	}
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}
