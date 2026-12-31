package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/chapterimport"
	"app/handlers/chapters"
	"app/handlers/classrooms"
	"app/handlers/coursechapters"
	"app/handlers/coursequizpolicy"
	"app/handlers/courses"
	"app/handlers/curriculumimport"
	"app/handlers/curriculums"
	"app/handlers/dashboard"
	"app/handlers/leaderboard"
	"app/handlers/lessonimport"
	"app/handlers/lessonmedia"
	"app/handlers/lessons"
	"app/handlers/lessonverify"
	"app/handlers/passwords"
	"app/handlers/progressexport"
	"app/handlers/reader"
	"app/handlers/sessions"
	"app/handlers/showcasefiles"
	"app/handlers/showcasereviews"
	"app/handlers/showcases"
	"app/handlers/studentimport"
	"app/handlers/studentresets"
	"app/handlers/students"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		if auth.Check(r) {
			return web.RedirectRoute("dashboard")
		}
		return web.RedirectRoute("login")
	})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		// Account Password
		route.Get("/password/change", passwords.Edit).Name("password.edit")
		route.Put("/password/change", passwords.Update).Name("password.update")

		// Student & Lecturer Course Reader + Quiz/Checkpoint Verification Gate + Live Playground
		route.Get("/courses/{course}/learn", reader.Show).Name("courses.learn")
		route.Get("/courses/{course}/learn/{lesson}", reader.Show).Name("courses.learn.lesson")
		route.Get("/courses/{course}/lessons/{lesson}/playground", reader.Playground).Name("courses.lessons.playground")
		route.Post("/courses/{course}/lessons/{lesson}/verify", lessonverify.Store).Name("courses.lessons.verify")
		route.Get("/lesson-media/{file}", lessonmedia.ShowImage).Name("lessons.media.show")

		// Showcases & Leaderboard
		route.Get("/showcases", showcases.Index).Name("showcases.index")
		route.Get("/showcases/create", showcases.Create).Name("showcases.create")
		route.Post("/showcases", showcases.Store).Name("showcases.store")
		route.Delete("/showcases/{showcase}", showcases.Destroy).Name("showcases.destroy")
		route.Put("/showcases/{showcase}/review", showcasereviews.Update).Name("showcases.review")
		route.Get("/showcases/{showcase}/thumbnail", showcasefiles.Show).Name("showcases.thumbnail")
		route.Get("/leaderboard", leaderboard.Index).Name("leaderboard.index")

		// Lecturer Administration: 1. Classes -> 2. Courses -> 3. Import Students
		route.Get("/admin/classes", classrooms.Index).Name("admin.classes.index")
		route.Get("/admin/classes/create", classrooms.Create).Name("admin.classes.create")
		route.Post("/admin/classes", classrooms.Store).Name("admin.classes.store")
		route.Get("/admin/classes/{classroom}", classrooms.Show).Name("admin.classes.show")
		route.Get("/admin/classes/{classroom}/edit", classrooms.Edit).Name("admin.classes.edit")
		route.Put("/admin/classes/{classroom}", classrooms.Update).Name("admin.classes.update")
		route.Delete("/admin/classes/{classroom}", classrooms.Destroy).Name("admin.classes.destroy")

		// Import & Student Management
		route.Get("/admin/students", students.Index).Name("admin.students.index")
		route.Post("/admin/students", students.StoreDirect).Name("admin.students.store")
		route.Post("/admin/students/bulk-assign", students.BulkAssign).Name("admin.students.bulk_assign")
		route.Put("/admin/students/{student}", students.Update).Name("admin.students.update")
		route.Get("/admin/students/template", studentimport.Template).Name("admin.students.template")
		route.Get("/admin/classes/{classroom}/import", studentimport.Create).Name("admin.classes.import")
		route.Post("/admin/classes/{classroom}/import", studentimport.Store).Name("admin.classes.import.store")
		route.Post("/admin/classes/{classroom}/students", students.Store).Name("admin.classes.students.store")
		route.Delete("/admin/students/{student}", students.Destroy).Name("admin.students.destroy")
		route.Post("/admin/students/{student}/reset-password", studentresets.Store).Name("admin.students.reset")

		// Courses per Class (linked to Shared Curriculums)
		route.Get("/admin/courses", courses.Index).Name("admin.courses.index")
		route.Get("/admin/courses/create", courses.Create).Name("admin.courses.create")
		route.Post("/admin/courses", courses.Store).Name("admin.courses.store")
		route.Get("/admin/courses/{course}", courses.Show).Name("admin.courses.show")
		route.Get("/admin/courses/{course}/edit", courses.Edit).Name("admin.courses.edit")
		route.Put("/admin/courses/{course}", courses.Update).Name("admin.courses.update")
		route.Delete("/admin/courses/{course}", courses.Destroy).Name("admin.courses.destroy")
		route.Post("/admin/courses/{course}/chapters", chapters.StoreForCourse).Name("admin.courses.chapters.store")
		route.Put("/admin/courses/{course}/chapters/{chapter}", coursechapters.Update).Name("admin.courses.chapters.update")
		route.Put("/admin/courses/{course}/quiz-policy", coursequizpolicy.Update).Name("admin.courses.quizpolicy.update")
		route.Get("/admin/courses/{course}/export", progressexport.Show).Name("admin.courses.export")

		// Shared Curriculum Packages, On-Demand Chapters & Lesson Editor
		route.Get("/admin/curriculums", curriculums.Index).Name("admin.curriculums.index")
		route.Post("/admin/curriculums", curriculums.Store).Name("admin.curriculums.store")
		route.Get("/admin/curriculums/{curriculum}", curriculums.Show).Name("admin.curriculums.show")
		route.Delete("/admin/curriculums/{curriculum}", curriculums.Destroy).Name("admin.curriculums.destroy")
		route.Put("/admin/curriculums/{curriculum}/context", curriculums.UpdateContext).Name("admin.curriculums.context.update")
		route.Get("/admin/curriculums/{curriculum}/template", curriculumimport.Template).Name("admin.curriculums.template")
		route.Post("/admin/curriculums/{curriculum}/import", curriculumimport.Store).Name("admin.curriculums.import")
		route.Post("/admin/curriculums/{curriculum}/chapters", chapters.Store).Name("admin.curriculums.chapters.store")
		route.Put("/admin/chapters/{chapter}", chapters.Update).Name("admin.chapters.update")
		route.Put("/admin/chapters/{chapter}/code-copy", chapters.ToggleCodeCopy).Name("admin.chapters.code_copy")
		route.Delete("/admin/chapters/{chapter}", chapters.Destroy).Name("admin.chapters.destroy")
		route.Post("/admin/chapters/{chapter}/lessons", lessons.Store).Name("admin.chapters.lessons.store")
		route.Get("/admin/chapters/{chapter}/template", chapterimport.Template).Name("admin.chapters.template")
		route.Post("/admin/chapters/{chapter}/import", chapterimport.Store).Name("admin.chapters.import")
		route.Delete("/admin/chapters/{chapter}/lessons", chapterimport.ClearLessons).Name("admin.chapters.lessons.clear")
		route.Get("/admin/lessons/{lesson}/edit", lessons.Edit).Name("admin.lessons.edit")
		route.Put("/admin/lessons/{lesson}", lessons.Update).Name("admin.lessons.update")
		route.Delete("/admin/lessons/{lesson}", lessons.Destroy).Name("admin.lessons.destroy")
		route.Get("/admin/lessons/{lesson}/template", lessonimport.Template).Name("admin.lessons.template")
		route.Post("/admin/lessons/{lesson}/import", lessonimport.Store).Name("admin.lessons.import")
		route.Get("/admin/lessons/{lesson}/quizzes/export", lessonimport.ExportQuizzes).Name("admin.lessons.quizzes.export")
		route.Post("/admin/lessons/{lesson}/quizzes/import", lessonimport.ImportQuizzes).Name("admin.lessons.quizzes.import")
		route.Post("/admin/lessons/{lesson}/images", lessonmedia.StoreImage).Name("admin.lessons.images.store")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
