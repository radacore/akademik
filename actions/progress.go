package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type CourseProgressSummary struct {
	CompletedRequired   int    `json:"completed_required"`
	TotalRequired       int    `json:"total_required"`
	BonusCompleted      int    `json:"bonus_completed"`
	Percent             int    `json:"percent"`
	ActiveMeetingsCount int    `json:"active_meetings_count"`
	CompletedMeetings   int    `json:"completed_meetings"`
	HasPreUTSLessons    bool   `json:"has_pre_uts_lessons"`
	HasPostUTSLessons   bool   `json:"has_post_uts_lessons"`
	PreUTSDone          bool   `json:"pre_uts_done"`
	PostUTSDone         bool   `json:"post_uts_done"`
	ExtensionDone       bool   `json:"extension_done"`
	HasShowcase         bool   `json:"has_showcase"`
	ShowcaseCount       int    `json:"showcase_count"`
	ResumeLessonID      *int64 `json:"resume_lesson_id"`
}

type lessonProgressRow struct {
	LessonID      int64  `json:"lesson_id"`
	MeetingNumber int16  `json:"meeting_number"`
	Track         string `json:"track"`
	IsUnlocked    bool   `json:"is_unlocked"`
	IsCompleted   bool   `json:"is_completed"`
}

func CalculateCourseProgress(ctx context.Context, userID int64, course models.Course) (CourseProgressSummary, error) {
	rows, err := db.Select[lessonProgressRow](ctx, `
		select l.id as lesson_id,
		       ch.meeting_number,
		       l.track,
		       coalesce(ccs.is_unlocked, true) as is_unlocked,
		       coalesce(lp.is_completed, false) as is_completed
		from chapters ch
		join lessons l on l.chapter_id = ch.id
		left join course_chapter_states ccs on ccs.course_id = ? and ccs.chapter_id = ch.id
		left join lesson_progress lp on lp.course_id = ? and lp.user_id = ? and lp.lesson_id = l.id
		where ch.curriculum_id = ?
		order by ch.sort_order asc, ch.meeting_number asc, l.sort_order asc, l.id asc
	`, course.ID, course.ID, userID, course.CurriculumID)
	if err != nil {
		return CourseProgressSummary{}, fmt.Errorf("calculate progress: %w", err)
	}

	var summary CourseProgressSummary
	preUTSTotal, preUTSDone := 0, 0
	postUTSTotal, postUTSDone := 0, 0
	extTotal, extDone := 0, 0
	meetingTotal := make(map[int16]int)
	meetingDone := make(map[int16]int)

	for _, row := range rows {
		isRequired := course.CurriculumTrack == models.TrackFull || row.Track == models.LessonTrackCore
		if isRequired {
			summary.TotalRequired++
			meetingTotal[row.MeetingNumber]++
			if row.IsCompleted {
				summary.CompletedRequired++
				meetingDone[row.MeetingNumber]++
			} else if summary.ResumeLessonID == nil && row.IsUnlocked {
				id := row.LessonID
				summary.ResumeLessonID = &id
			}
			if row.MeetingNumber >= 1 && row.MeetingNumber <= 7 {
				preUTSTotal++
				if row.IsCompleted {
					preUTSDone++
				}
			}
			if row.MeetingNumber >= 9 && row.MeetingNumber <= 14 {
				postUTSTotal++
				if row.IsCompleted {
					postUTSDone++
				}
			}
			if row.Track == models.LessonTrackExtension {
				extTotal++
				if row.IsCompleted {
					extDone++
				}
			}
		} else if row.IsCompleted {
			summary.BonusCompleted++
		}
	}

	summary.ActiveMeetingsCount = len(meetingTotal)
	for m, total := range meetingTotal {
		if total > 0 && meetingDone[m] == total {
			summary.CompletedMeetings++
		}
	}

	if summary.ResumeLessonID == nil && len(rows) > 0 {
		id := rows[0].LessonID
		summary.ResumeLessonID = &id
	}

	if summary.TotalRequired > 0 {
		summary.Percent = (summary.CompletedRequired * 100) / summary.TotalRequired
	}
	summary.HasPreUTSLessons = preUTSTotal > 0
	summary.HasPostUTSLessons = postUTSTotal > 0
	summary.PreUTSDone = preUTSTotal > 0 && preUTSDone == preUTSTotal
	summary.PostUTSDone = postUTSTotal > 0 && postUTSDone == postUTSTotal
	summary.ExtensionDone = extTotal == 0 || extDone == extTotal

	showcaseCount, _ := db.Table("showcases").
		Where("user_id", "=", userID).
		Where("course_id", "=", course.ID).
		Count(ctx)
	summary.ShowcaseCount = int(showcaseCount)
	summary.HasShowcase = showcaseCount > 0

	return summary, nil
}

type QuestionFeedback struct {
	QuestionID  int64  `json:"question_id"`
	Correct     bool   `json:"correct"`
	Explanation string `json:"explanation"`
}

type VerificationResult struct {
	Passed       bool               `json:"passed"`
	ScorePercent int16              `json:"score_percent"`
	CorrectCount int                `json:"correct_count"`
	TotalCount   int                `json:"total_count"`
	Feedback     []QuestionFeedback `json:"feedback"`
}

var ErrVerificationInput = errors.New("jawaban verifikasi belum lengkap")

func VerifyLessonQuiz(
	ctx context.Context,
	userID int64,
	course models.Course,
	lesson models.Lesson,
	answers map[string]string,
) (VerificationResult, error) {
	questions, err := model.Query[models.QuizQuestion]().
		WhereEq("lesson_id", lesson.ID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return VerificationResult{}, fmt.Errorf("load quiz questions: %w", err)
	}
	if len(questions) == 0 {
		if err := markLessonCompleted(ctx, userID, course.ID, lesson.ID, true); err != nil {
			return VerificationResult{}, err
		}
		return VerificationResult{Passed: true, ScorePercent: 100}, nil
	}

	feedback := make([]QuestionFeedback, 0, len(questions))
	correctCount := 0
	for _, q := range questions {
		chosen := strings.ToLower(strings.TrimSpace(answers[fmt.Sprint(q.ID)]))
		if chosen == "" {
			return VerificationResult{}, ErrVerificationInput
		}
		isCorrect := chosen == strings.ToLower(strings.TrimSpace(q.CorrectKey))
		if isCorrect {
			correctCount++
		}
		exp := ""
		if q.Explanation != nil {
			exp = *q.Explanation
		}
		feedback = append(feedback, QuestionFeedback{
			QuestionID:  q.ID,
			Correct:     isCorrect,
			Explanation: exp,
		})
	}

	score := int16((correctCount * 100) / len(questions))
	minScore := lesson.MinQuizScore
	if minScore <= 0 {
		minScore = 100
	}
	passed := score >= minScore

	ansBytes, _ := json.Marshal(answers)
	attempt := models.QuizAttempt{
		UserID:       userID,
		CourseID:     course.ID,
		LessonID:     lesson.ID,
		AnswersJSON:  string(ansBytes),
		ScorePercent: score,
		Passed:       passed,
	}
	if err := model.Create(ctx, &attempt); err != nil {
		return VerificationResult{}, fmt.Errorf("record quiz attempt: %w", err)
	}

	if err := markLessonCompleted(ctx, userID, course.ID, lesson.ID, passed); err != nil {
		return VerificationResult{}, err
	}

	return VerificationResult{
		Passed:       passed,
		ScorePercent: score,
		CorrectCount: correctCount,
		TotalCount:   len(questions),
		Feedback:     feedback,
	}, nil
}

func VerifyLessonCheckpoint(
	ctx context.Context,
	userID int64,
	course models.Course,
	lesson models.Lesson,
	responseText string,
	confirmed bool,
) (VerificationResult, error) {
	cleaned := strings.TrimSpace(responseText)
	if !confirmed || len(cleaned) < 8 {
		return VerificationResult{}, ErrVerificationInput
	}

	payload, _ := json.Marshal(map[string]any{
		"checkpoint_response": cleaned,
		"confirmed":           confirmed,
	})
	attempt := models.QuizAttempt{
		UserID:       userID,
		CourseID:     course.ID,
		LessonID:     lesson.ID,
		AnswersJSON:  string(payload),
		ScorePercent: 100,
		Passed:       true,
	}
	if err := model.Create(ctx, &attempt); err != nil {
		return VerificationResult{}, fmt.Errorf("record checkpoint attempt: %w", err)
	}

	if err := markLessonCompleted(ctx, userID, course.ID, lesson.ID, true); err != nil {
		return VerificationResult{}, err
	}

	return VerificationResult{
		Passed:       true,
		ScorePercent: 100,
		CorrectCount: 1,
		TotalCount:   1,
	}, nil
}

func VerifyLessonNone(
	ctx context.Context,
	userID int64,
	course models.Course,
	lesson models.Lesson,
) (VerificationResult, error) {
	if err := markLessonCompleted(ctx, userID, course.ID, lesson.ID, true); err != nil {
		return VerificationResult{}, err
	}
	return VerificationResult{
		Passed:       true,
		ScorePercent: 100,
		CorrectCount: 1,
		TotalCount:   1,
	}, nil
}

func TouchLessonOpened(ctx context.Context, userID, courseID, lessonID int64) error {
	now := date.Now(ctx)
	existing, err := model.Query[models.LessonProgress]().
		WhereEq("user_id", userID).
		WhereEq("course_id", courseID).
		WhereEq("lesson_id", lessonID).
		First(ctx)
	if err == nil {
		existing.LastOpenedAt = now
		return model.Save(ctx, &existing)
	}
	rec := models.LessonProgress{
		UserID:        userID,
		CourseID:      courseID,
		LessonID:      lessonID,
		IsCompleted:   false,
		AttemptsCount: 0,
		LastOpenedAt:  now,
	}
	return model.Create(ctx, &rec)
}

func markLessonCompleted(ctx context.Context, userID, courseID, lessonID int64, passed bool) error {
	now := date.Now(ctx)
	existing, err := model.Query[models.LessonProgress]().
		WhereEq("user_id", userID).
		WhereEq("course_id", courseID).
		WhereEq("lesson_id", lessonID).
		First(ctx)
	if err == nil {
		existing.AttemptsCount++
		existing.LastOpenedAt = now
		if passed && !existing.IsCompleted {
			existing.IsCompleted = true
			existing.CompletedAt = &now
		}
		return model.Save(ctx, &existing)
	}

	rec := models.LessonProgress{
		UserID:        userID,
		CourseID:      courseID,
		LessonID:      lessonID,
		IsCompleted:   passed,
		AttemptsCount: 1,
		LastOpenedAt:  now,
	}
	if passed {
		rec.CompletedAt = &now
	}
	return model.Create(ctx, &rec)
}
