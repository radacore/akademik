package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	if err := schema.Create(ctx, "classrooms", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(30).Unique()
		table.String("name").Length(120)
		table.String("study_program").Length(120)
		table.SmallInteger("cohort_year")
		table.String("academic_term").Length(60)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("is_active", "cohort_year")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("classroom_id").Nullable().References("classrooms").NullOnDelete()
		table.String("username").Length(150).Unique()
		table.String("nim").Length(30).Nullable().Unique()
		table.String("email").Length(150).Nullable().Unique()
		table.String("name").Length(150)
		table.String("password")
		table.String("role").Length(20).Default("student")
		table.Boolean("must_change_password").Default(true)
		table.Boolean("is_active").Default(true)
		table.Timestamp("last_login_at").Nullable()
		table.RememberToken()
		table.Timestamps()

		table.Check("users_role_check", "role IN ('student', 'lecturer')")
		table.Index("role", "classroom_id")
	}); err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
