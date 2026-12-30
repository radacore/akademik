package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAIContextToCurriculums(ctx context.Context) error {
	return schema.Alter(ctx, "curriculums", func(table *schema.Blueprint) {
		table.Text("ai_context").Nullable()
	})
}
