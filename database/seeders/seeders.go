package seeders

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "default", Run: seedDefault},
	{Name: "lecturer", Run: seedLecturerOnly},
}

func seedLecturerOnly(ctx context.Context) error {
	_, err := ensureLecturer(ctx)
	return err
}

type quizSeed struct {
	QuestionText string
	Options      []models.QuizOption
	CorrectKey   string
	Explanation  string
}

type lessonSeed struct {
	Slug             string
	Title            string
	ContentMD        string
	Track            string
	VerificationType string
	CheckpointPrompt string
	MinQuizScore     int16
	EstimatedMinutes int16
	Questions        []quizSeed
}

type chapterSeed struct {
	MeetingNumber int16
	Title         string
	ChapterType   string
	Lessons       []lessonSeed
}

func pemrogramanWebChapters() []chapterSeed {
	all := make([]chapterSeed, 0, 16)
	all = append(all, chaptersP1ToP4()...)
	all = append(all, chaptersP5ToP8()...)
	all = append(all, chaptersP9ToP12()...)
	all = append(all, chaptersP13ToP16()...)
	return all
}

func seedDefault(ctx context.Context) error {
	lecturer, err := ensureLecturer(ctx)
	if err != nil {
		return err
	}

	ak24, err := ensureClassroom(ctx, "AK 24", "Kelas AK 24", "Ilmu Komputer", 2024, "2026/2027 Ganjil")
	if err != nil {
		return err
	}
	as25, err := ensureClassroom(ctx, "AS 25", "Kelas AS 25", "Sistem Informasi", 2025, "2026/2027 Ganjil")
	if err != nil {
		return err
	}

	curriculum, chapters, err := ensurePemrogramanWebCurriculum(ctx)
	if err != nil {
		return err
	}

	courseAK24, err := ensureCourse(ctx, ak24.ID, curriculum.ID, lecturer.ID, "IK-4301", "Pemrograman Web Front End", "Rabu, 08:00 – 10:30 WITA", models.TrackFull, "https://t.me/pemweb_ak24")
	if err != nil {
		return err
	}
	courseAS25, err := ensureCourse(ctx, as25.ID, curriculum.ID, lecturer.ID, "SI-2304", "Pemrograman Web", "Rabu, 15:30 – 18:00 WITA", models.TrackCore, "https://t.me/pemweb_as25")
	if err != nil {
		return err
	}

	for _, ch := range chapters {
		if err := ensureChapterState(ctx, courseAK24.ID, ch.ID, true); err != nil {
			return err
		}
		if err := ensureChapterState(ctx, courseAS25.ID, ch.ID, true); err != nil {
			return err
		}
	}

	sampleStudents := []struct {
		ClassroomID int64
		NIM         string
		Name        string
	}{
		{ak24.ID, "24010001", "Ahmad Fajar Pratama"},
		{ak24.ID, "24010002", "Siti Nurhaliza Putri"},
		{ak24.ID, "24010003", "Muhammad Rifqi Hidayat"},
		{as25.ID, "25020001", "Aulia Rahmawati"},
		{as25.ID, "25020002", "Dimas Agung Saputra"},
		{as25.ID, "25020003", "Nabila Azzahra"},
		// Mahasiswa Angkatan 2025 (NIM E1B125xxx — HURUF BESAR)
		{as25.ID, "E1B125001", "ENGKI KENDEK SAKA'"},
		{as25.ID, "E1B125002", "RAMADIKA ALIM"},
		{as25.ID, "E1B125003", "SAFWAN"},
		{as25.ID, "E1B125004", "NADIA RACHEL IMAWAN"},
		{as25.ID, "E1B125005", "REWARDS MALINO"},
		{as25.ID, "E1B125006", "INTAN HUMAYROH"},
		{as25.ID, "E1B125007", "JELITA WATI RUMAKAT"},
		{as25.ID, "E1B125008", "BLISE GALLILEO PASCAL KAMATI"},
		{as25.ID, "E1B125009", "LENA RESKI JAYANTI"},
		{as25.ID, "E1B125010", "SYARIFAH ASYURAH AKBAR"},
		{as25.ID, "E1B125011", "RANI ARIYANTI HORU"},
		{as25.ID, "E1B125012", "MUHAMMAD PRIMA FADHILLAH"},
		{as25.ID, "E1B125013", "PUTRI"},
		{as25.ID, "E1B125014", "ZIN NUR AIN"},
		{as25.ID, "E1B125015", "RINALDI HAMID"},
		{as25.ID, "E1B125016", "AHMAD FAISAL SAH"},
	}

	for _, s := range sampleStudents {
		upperNIM := strings.ToUpper(strings.TrimSpace(s.NIM))
		existing, findErr := model.Query[models.User]().
			WhereRaw("lower(username) = ?", strings.ToLower(upperNIM)).
			First(ctx)
		if findErr == nil {
			// Pastikan username & NIM mahasiswa selalu HURUF BESAR
			if existing.Role == models.RoleStudent && (existing.Username != upperNIM || existing.NIM == nil || *existing.NIM != upperNIM) {
				nim := upperNIM
				existing.Username = upperNIM
				existing.NIM = &nim
				_ = model.Save(ctx, &existing)
			}
			continue
		}
		hashed, err := hash.Make(ctx, upperNIM)
		if err != nil {
			return err
		}
		cid := s.ClassroomID
		nim := upperNIM
		u := models.User{
			ClassroomID:        &cid,
			Username:           upperNIM,
			NIM:                &nim,
			Name:               s.Name,
			Password:           hashed,
			Role:               models.RoleStudent,
			MustChangePassword: true,
			IsActive:           true,
		}
		if err := model.Create(ctx, &u); err != nil {
			return err
		}
	}

	// Pastikan seluruh akun mahasiswa yang sudah ada di DB memiliki username & NIM HURUF BESAR
	_, _ = db.Exec(ctx, `UPDATE users SET nim = UPPER(TRIM(nim)), username = UPPER(TRIM(nim)) WHERE role = 'student' AND nim IS NOT NULL AND (nim != UPPER(TRIM(nim)) OR username != UPPER(TRIM(nim)))`)

	return nil
}

func ensureLecturer(ctx context.Context) (models.User, error) {
	existing, err := model.Query[models.User]().WhereEq("username", "admindani").First(ctx)
	if err == nil {
		return existing, nil
	}

	hashed, err := hash.Make(ctx, "admindani123")
	if err != nil {
		return models.User{}, err
	}

	// Migrasi otomatis jika akun seeder lama ("dosen") sudah terbuat sebelumnya
	if legacy, legErr := model.Query[models.User]().WhereEq("username", "dosen").First(ctx); legErr == nil {
		legacy.Username = "admindani"
		legacy.Password = hashed
		legacy.IsActive = true
		legacy.MustChangePassword = false
		if err := model.Save(ctx, &legacy); err != nil {
			return models.User{}, err
		}
		return legacy, nil
	}

	email := "rahmat.dani@kampus.ac.id"
	u := models.User{
		Username:           "admindani",
		Email:              &email,
		Name:               "Rahmat Dani S, S.Kom., M.Kom",
		Password:           hashed,
		Role:               models.RoleLecturer,
		MustChangePassword: false,
		IsActive:           true,
	}
	if err := model.Create(ctx, &u); err != nil {
		return models.User{}, err
	}
	return u, nil
}

func ensureClassroom(ctx context.Context, code, name, prodi string, cohort int16, term string) (models.Classroom, error) {
	existing, err := model.Query[models.Classroom]().WhereEq("code", code).First(ctx)
	if err == nil {
		return existing, nil
	}
	c := models.Classroom{
		Code:         code,
		Name:         name,
		StudyProgram: prodi,
		CohortYear:   cohort,
		AcademicTerm: term,
		IsActive:     true,
	}
	if err := model.Create(ctx, &c); err != nil {
		return models.Classroom{}, err
	}
	return c, nil
}

func ensureCourse(ctx context.Context, classroomID, curriculumID, lecturerID int64, code, title, schedule, track, community string) (models.Course, error) {
	existing, err := model.Query[models.Course]().
		WhereEq("classroom_id", classroomID).
		WhereEq("curriculum_id", curriculumID).
		First(ctx)
	if err == nil {
		return existing, nil
	}
	c := models.Course{
		ClassroomID:     classroomID,
		CurriculumID:    curriculumID,
		LecturerID:      lecturerID,
		Code:            &code,
		Title:           title,
		ScheduleText:    &schedule,
		CurriculumTrack: track,
		CommunityLink:   &community,
		ShowLeaderboard: true,
		IsPublished:     true,
	}
	if err := model.Create(ctx, &c); err != nil {
		return models.Course{}, err
	}
	return c, nil
}

func ensureChapterState(ctx context.Context, courseID, chapterID int64, unlocked bool) error {
	exists, err := db.Table("course_chapter_states").
		Where("course_id", "=", courseID).
		Where("chapter_id", "=", chapterID).
		Exists(ctx)
	if err != nil || exists {
		return err
	}
	st := models.CourseChapterState{
		CourseID:   courseID,
		ChapterID:  chapterID,
		IsUnlocked: unlocked,
	}
	return model.Create(ctx, &st)
}

func ensurePemrogramanWebCurriculum(ctx context.Context) (models.Curriculum, []models.Chapter, error) {
	curr, err := model.Query[models.Curriculum]().WhereEq("slug", "pemrograman-web-16-pertemuan").First(ctx)
	if err != nil {
		desc := "Paket materi 16 pertemuan berbasis RPS Pemrograman Web: HTML5 Semantik, CSS3, Flexbox & Grid, Tailwind CSS, JavaScript ES6+, DOM & LocalStorage, Fetch REST API, React + Vite, hingga Deployment."
		curr = models.Curriculum{
			Slug:        "pemrograman-web-16-pertemuan",
			Title:       "Kurikulum Pemrograman Web (16 Pertemuan)",
			Description: &desc,
			Version:     "2026.2",
		}
		if err := model.Create(ctx, &curr); err != nil {
			return curr, nil, err
		}
	}

	seeds := pemrogramanWebChapters()
	chapters := make([]models.Chapter, 0, len(seeds))

	for idx, chSeed := range seeds {
		ch, err := model.Query[models.Chapter]().
			WhereEq("curriculum_id", curr.ID).
			WhereEq("meeting_number", chSeed.MeetingNumber).
			First(ctx)
		if err != nil {
			ch = models.Chapter{
				CurriculumID:  curr.ID,
				MeetingNumber: chSeed.MeetingNumber,
				Title:         chSeed.Title,
				ChapterType:   chSeed.ChapterType,
				SortOrder:     int32(idx + 1),
			}
			if err := model.Create(ctx, &ch); err != nil {
				return curr, nil, err
			}
		} else {
			ch.Title = chSeed.Title
			ch.ChapterType = chSeed.ChapterType
			ch.SortOrder = int32(idx + 1)
			if err := model.Save(ctx, &ch); err != nil {
				return curr, nil, err
			}
		}
		chapters = append(chapters, ch)

		for lIdx, lSeed := range chSeed.Lessons {
			var prompt *string
			if lSeed.CheckpointPrompt != "" {
				p := lSeed.CheckpointPrompt
				prompt = &p
			}
			minScore := lSeed.MinQuizScore
			if minScore == 0 {
				minScore = 100
			}
			est := lSeed.EstimatedMinutes
			if est == 0 {
				est = 30
			}

			lesson, findErr := model.Query[models.Lesson]().
				WhereEq("chapter_id", ch.ID).
				WhereEq("slug", lSeed.Slug).
				First(ctx)
			if findErr != nil {
				lesson = models.Lesson{
					ChapterID:        ch.ID,
					Slug:             lSeed.Slug,
					Title:            lSeed.Title,
					ContentMD:        lSeed.ContentMD,
					Track:            lSeed.Track,
					VerificationType: lSeed.VerificationType,
					CheckpointPrompt: prompt,
					MinQuizScore:     minScore,
					EstimatedMinutes: est,
					SortOrder:        int32(lIdx + 1),
				}
				if err := model.Create(ctx, &lesson); err != nil {
					return curr, nil, fmt.Errorf("create lesson %s: %w", lSeed.Slug, err)
				}
			} else {
				lesson.Title = lSeed.Title
				lesson.ContentMD = lSeed.ContentMD
				lesson.Track = lSeed.Track
				lesson.VerificationType = lSeed.VerificationType
				lesson.CheckpointPrompt = prompt
				lesson.MinQuizScore = minScore
				lesson.EstimatedMinutes = est
				lesson.SortOrder = int32(lIdx + 1)
				if err := model.Save(ctx, &lesson); err != nil {
					return curr, nil, fmt.Errorf("update lesson %s: %w", lSeed.Slug, err)
				}
			}

			if err := syncQuizQuestions(ctx, lesson.ID, lSeed.Questions); err != nil {
				return curr, nil, fmt.Errorf("sync quiz for %s: %w", lSeed.Slug, err)
			}
		}
	}

	return curr, chapters, nil
}

func syncQuizQuestions(ctx context.Context, lessonID int64, questions []quizSeed) error {
	existing, err := model.Query[models.QuizQuestion]().
		WhereEq("lesson_id", lessonID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	for qIdx, qSeed := range questions {
		optsBytes, err := json.Marshal(qSeed.Options)
		if err != nil {
			return err
		}
		var exp *string
		if qSeed.Explanation != "" {
			e := qSeed.Explanation
			exp = &e
		}

		if qIdx < len(existing) {
			q := existing[qIdx]
			q.QuestionText = qSeed.QuestionText
			q.OptionsJSON = string(optsBytes)
			q.CorrectKey = qSeed.CorrectKey
			q.Explanation = exp
			q.SortOrder = int16(qIdx + 1)
			if err := model.Save(ctx, &q); err != nil {
				return err
			}
			continue
		}

		q := models.QuizQuestion{
			LessonID:     lessonID,
			QuestionText: qSeed.QuestionText,
			OptionsJSON:  string(optsBytes),
			CorrectKey:   qSeed.CorrectKey,
			Explanation:  exp,
			SortOrder:    int16(qIdx + 1),
		}
		if err := model.Create(ctx, &q); err != nil {
			return err
		}
	}

	for i := len(questions); i < len(existing); i++ {
		if err := model.Delete(ctx, &existing[i]); err != nil {
			return err
		}
	}
	return nil
}
