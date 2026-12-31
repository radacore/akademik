package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = []string{"*"}
			m.Web.Append(auth.Session[models.User]{Username: "username"})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	var authUser map[string]any
	if user := models.CurrentUser(r); user != nil {
		var classCode, studyProgram string
		if user.ClassroomID != nil {
			if cl, err := model.Find[models.Classroom](r, *user.ClassroomID); err == nil {
				classCode = cl.Code
				studyProgram = cl.StudyProgram
			}
		}
		authUser = map[string]any{
			"id":                   user.ID,
			"username":             user.Username,
			"nim":                  user.NIM,
			"email":                user.Email,
			"name":                 user.Name,
			"role":                 user.Role,
			"role_label":           models.RoleLabel(user.Role),
			"classroom_id":         user.ClassroomID,
			"classroom_code":       classCode,
			"study_program":        studyProgram,
			"must_change_password": user.MustChangePassword,
		}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth": map[string]any{
			"user": authUser,
		},
	}, nil
}
