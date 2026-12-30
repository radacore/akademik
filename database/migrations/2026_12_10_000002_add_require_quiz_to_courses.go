package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRequireQuizToCourses(ctx context.Context) error {
	return schema.Alter(ctx, "courses", func(table *schema.Blueprint) {
		table.Boolean("require_quiz_to_advance").Default(false)
	})
}
