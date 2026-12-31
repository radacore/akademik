package migrations

import (
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: cache.CreateTables},
	{Name: "0001_01_01_000002_create_jobs_table", Run: queue.CreateTables},
	{Name: "2026_12_10_000001_create_lms_tables", Run: createLMSTables},
	{Name: "2026_12_10_000002_add_require_quiz_to_courses", Run: addRequireQuizToCourses},
	{Name: "2026_12_10_000003_add_attachment_to_lessons", Run: addAttachmentToLessons},
	{Name: "2026_12_10_000004_add_ai_context_to_curriculums", Run: addAIContextToCurriculums},
	{Name: "2026_12_30_000005_add_allow_code_copy_to_chapters", Run: addAllowCodeCopyToChapters},
	{Name: "2026_12_31_000006_add_chapter_id_to_showcases", Run: addChapterIDToShowcases},
}
