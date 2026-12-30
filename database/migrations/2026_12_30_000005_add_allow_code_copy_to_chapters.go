package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAllowCodeCopyToChapters(ctx context.Context) error {
	return schema.Alter(ctx, "chapters", func(table *schema.Blueprint) {
		table.Boolean("allow_code_copy").Default(false)
	})
}
