package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLMSTables(ctx context.Context) error {
	if err := schema.Create(ctx, "curriculums", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(120).Unique()
		table.String("title").Length(200)
		table.Text("description").Nullable()
		table.String("version").Length(20).Default("1.0")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "courses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("classroom_id").References("classrooms").CascadeOnDelete()
		table.ForeignID("curriculum_id").References("curriculums").RestrictOnDelete()
		table.ForeignID("lecturer_id").References("users").RestrictOnDelete()
		table.String("code").Length(40).Nullable()
		table.String("title").Length(200)
		table.String("schedule_text").Length(120).Nullable()
		table.String("curriculum_track").Length(20).Default("core")
		table.Text("community_link").Nullable()
		table.Boolean("show_leaderboard").Default(true)
		table.Boolean("is_published").Default(true)
		table.Timestamps()

		table.Check("courses_track_check", "curriculum_track IN ('core', 'full')")
		table.Unique("classroom_id", "curriculum_id")
		table.Index("classroom_id", "is_published")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "chapters", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("curriculum_id").References("curriculums").CascadeOnDelete()
		table.SmallInteger("meeting_number")
		table.String("title").Length(200)
		table.String("chapter_type").Length(20).Default("regular")
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Check("chapters_type_check", "chapter_type IN ('regular', 'uts', 'uas')")
		table.Unique("curriculum_id", "meeting_number")
		table.Index("curriculum_id", "sort_order")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "course_chapter_states", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").References("courses").CascadeOnDelete()
		table.ForeignID("chapter_id").References("chapters").CascadeOnDelete()
		table.Boolean("is_unlocked").Default(true)
		table.Timestamp("unlocked_at").Nullable()
		table.Timestamps()

		table.Unique("course_id", "chapter_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "lessons", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chapter_id").References("chapters").CascadeOnDelete()
		table.String("slug").Length(150)
		table.String("title").Length(200)
		table.Text("content_md")
		table.String("track").Length(20).Default("core")
		table.String("verification_type").Length(20).Default("quiz")
		table.Text("checkpoint_prompt").Nullable()
		table.SmallInteger("min_quiz_score").Default(100)
		table.SmallInteger("estimated_minutes").Default(15)
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Check("lessons_track_check", "track IN ('core', 'extension')")
		table.Check("lessons_verification_check", "verification_type IN ('quiz', 'checkpoint', 'none')")
		table.Index("chapter_id", "sort_order")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "quiz_questions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("lesson_id").References("lessons").CascadeOnDelete()
		table.Text("question_text")
		table.JSONB("options_json").Default("[]")
		table.String("correct_key").Length(10)
		table.Text("explanation").Nullable()
		table.SmallInteger("sort_order").Default(1)
		table.Timestamps()

		table.Index("lesson_id", "sort_order")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "quiz_attempts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("course_id").References("courses").CascadeOnDelete()
		table.ForeignID("lesson_id").References("lessons").CascadeOnDelete()
		table.JSONB("answers_json").Default("{}")
		table.SmallInteger("score_percent").Default(0)
		table.Boolean("passed").Default(false)
		table.Timestamps()

		table.Index("user_id", "course_id", "lesson_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "lesson_progress", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("course_id").References("courses").CascadeOnDelete()
		table.ForeignID("lesson_id").References("lessons").CascadeOnDelete()
		table.Boolean("is_completed").Default(false)
		table.Timestamp("completed_at").Nullable()
		table.Integer("attempts_count").Default(0)
		table.Timestamp("last_opened_at").UseCurrent()
		table.Timestamps()

		table.Unique("user_id", "course_id", "lesson_id")
		table.Index("course_id", "user_id", "is_completed")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "showcases", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("classroom_id").References("classrooms").CascadeOnDelete()
		table.ForeignID("course_id").References("courses").CascadeOnDelete()
		table.String("project_type").Length(20).Default("uas")
		table.String("title").Length(200)
		table.Text("description")
		table.Text("team_members").Nullable()
		table.Text("demo_url")
		table.Text("repo_url")
		table.Text("thumbnail_path").Nullable()
		table.JSONB("tech_tags").Default("[]")
		table.String("status").Length(20).Default("submitted")
		table.Text("lecturer_feedback").Nullable()
		table.Timestamps()

		table.Check("showcases_type_check", "project_type IN ('uts', 'uas', 'practice')")
		table.Check("showcases_status_check", "status IN ('submitted', 'approved', 'revision', 'featured')")
		table.Index("classroom_id", "course_id", "status")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "import_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("classroom_id").References("classrooms").CascadeOnDelete()
		table.ForeignID("imported_by").References("users").RestrictOnDelete()
		table.String("filename").Length(255)
		table.Integer("total_rows").Default(0)
		table.Integer("created_count").Default(0)
		table.Integer("updated_count").Default(0)
		table.Integer("failed_count").Default(0)
		table.JSONB("error_details").Default("[]")
		table.Timestamps()

		table.Index("classroom_id", "created_at")
	})
}
