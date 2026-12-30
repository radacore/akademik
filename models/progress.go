package models

import "time"

type QuizAttempt struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	CourseID     int64     `json:"course_id"`
	LessonID     int64     `json:"lesson_id"`
	AnswersJSON  string    `json:"answers_json"`
	ScorePercent int16     `json:"score_percent"`
	Passed       bool      `json:"passed"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (QuizAttempt) TableName() string {
	return "quiz_attempts"
}

type LessonProgress struct {
	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	CourseID      int64      `json:"course_id"`
	LessonID      int64      `json:"lesson_id"`
	IsCompleted   bool       `json:"is_completed"`
	CompletedAt   *time.Time `json:"completed_at"`
	AttemptsCount int32      `json:"attempts_count"`
	LastOpenedAt  time.Time  `json:"last_opened_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (LessonProgress) TableName() string {
	return "lesson_progress"
}

type ImportLog struct {
	ID           int64     `json:"id"`
	ClassroomID  int64     `json:"classroom_id"`
	ImportedBy   int64     `json:"imported_by"`
	Filename     string    `json:"filename"`
	TotalRows    int32     `json:"total_rows"`
	CreatedCount int32     `json:"created_count"`
	UpdatedCount int32     `json:"updated_count"`
	FailedCount  int32     `json:"failed_count"`
	ErrorDetails string    `json:"error_details"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (ImportLog) TableName() string {
	return "import_logs"
}
