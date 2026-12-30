package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

const (
	TrackCore = "core"
	TrackFull = "full"
)

type Classroom struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	StudyProgram string    `json:"study_program"`
	CohortYear   int16     `json:"cohort_year"`
	AcademicTerm string    `json:"academic_term"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Classroom) TableName() string {
	return "classrooms"
}

type Course struct {
	ID              int64     `json:"id"`
	ClassroomID     int64     `json:"classroom_id"`
	CurriculumID    int64     `json:"curriculum_id"`
	LecturerID      int64     `json:"lecturer_id"`
	Code            *string   `json:"code"`
	Title           string    `json:"title"`
	ScheduleText    *string   `json:"schedule_text"`
	CurriculumTrack string    `json:"curriculum_track"`
	CommunityLink        *string   `json:"community_link"`
	ShowLeaderboard      bool      `json:"show_leaderboard"`
	IsPublished          bool      `json:"is_published"`
	RequireQuizToAdvance bool      `json:"require_quiz_to_advance"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (Course) TableName() string {
	return "courses"
}

type CourseChapterState struct {
	ID         int64      `json:"id"`
	CourseID   int64      `json:"course_id"`
	ChapterID  int64      `json:"chapter_id"`
	IsUnlocked bool       `json:"is_unlocked"`
	UnlockedAt *time.Time `json:"unlocked_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (CourseChapterState) TableName() string {
	return "course_chapter_states"
}

func AccessCourse(course *Course) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user == nil {
			return auth.Deny("Autentikasi diperlukan.")
		}
		if user.IsLecturer() {
			return auth.Allow(true)
		}
		if user.ClassroomID != nil && *user.ClassroomID == course.ClassroomID && course.IsPublished {
			return auth.Allow(true)
		}
		return auth.Deny("Anda tidak terdaftar pada kelas mata kuliah ini.")
	}
}
