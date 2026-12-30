package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAttachmentToLessons(ctx context.Context) error {
	return schema.Alter(ctx, "lessons", func(table *schema.Blueprint) {
		table.Text("attachment_path").Nullable()
		table.String("attachment_name").Nullable()
	})
}
