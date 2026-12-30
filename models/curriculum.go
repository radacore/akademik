package models

import "time"

const (
	ChapterRegular = "regular"
	ChapterUTS     = "uts"
	ChapterUAS     = "uas"

	LessonTrackCore      = "core"
	LessonTrackExtension = "extension"

	VerifyQuiz       = "quiz"
	VerifyCheckpoint = "checkpoint"
	VerifyNone       = "none"
)

type Curriculum struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	AIContext   *string   `json:"ai_context"`
	Version     string    `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Curriculum) TableName() string {
	return "curriculums"
}

type Chapter struct {
	ID            int64     `json:"id"`
	CurriculumID  int64     `json:"curriculum_id"`
	MeetingNumber int16     `json:"meeting_number"`
	Title         string    `json:"title"`
	ChapterType   string    `json:"chapter_type"`
	AllowCodeCopy bool      `json:"allow_code_copy"`
	SortOrder     int32     `json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Chapter) TableName() string {
	return "chapters"
}

type Lesson struct {
	ID               int64     `json:"id"`
	ChapterID        int64     `json:"chapter_id"`
	Slug             string    `json:"slug"`
	Title            string    `json:"title"`
	ContentMD        string    `json:"content_md"`
	AttachmentPath   *string   `json:"attachment_path"`
	AttachmentName   *string   `json:"attachment_name"`
	Track            string    `json:"track"`
	VerificationType string    `json:"verification_type"`
	CheckpointPrompt *string   `json:"checkpoint_prompt"`
	MinQuizScore     int16     `json:"min_quiz_score"`
	EstimatedMinutes int16     `json:"estimated_minutes"`
	SortOrder        int32     `json:"sort_order"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (Lesson) TableName() string {
	return "lessons"
}

type QuizOption struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type QuizQuestion struct {
	ID           int64     `json:"id"`
	LessonID     int64     `json:"lesson_id"`
	QuestionText string    `json:"question_text"`
	OptionsJSON  string    `json:"options_json"`
	CorrectKey   string    `json:"correct_key"`
	Explanation  *string   `json:"explanation"`
	SortOrder    int16     `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (QuizQuestion) TableName() string {
	return "quiz_questions"
}
