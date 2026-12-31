package models

import "time"

const (
	ShowcaseTypeUTS      = "uts"
	ShowcaseTypeUAS      = "uas"
	ShowcaseTypePractice = "practice"

	ShowcaseStatusSubmitted = "submitted"
	ShowcaseStatusApproved  = "approved"
	ShowcaseStatusRevision  = "revision"
	ShowcaseStatusFeatured  = "featured"
)

type Showcase struct {
	ID               int64     `json:"id"`
	UserID           int64     `json:"user_id"`
	ClassroomID      int64     `json:"classroom_id"`
	CourseID         int64     `json:"course_id"`
	ChapterID        *int64    `json:"chapter_id"`
	ProjectType      string    `json:"project_type"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	TeamMembers      *string   `json:"team_members"`
	DemoURL          string    `json:"demo_url"`
	RepoURL          string    `json:"repo_url"`
	ThumbnailPath    *string   `json:"thumbnail_path"`
	TechTags         string    `json:"tech_tags"`
	Status           string    `json:"status"`
	LecturerFeedback *string   `json:"lecturer_feedback"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (Showcase) TableName() string {
	return "showcases"
}
