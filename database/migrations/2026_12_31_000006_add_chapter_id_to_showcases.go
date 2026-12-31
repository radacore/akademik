package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addChapterIDToShowcases(ctx context.Context) error {
	return schema.Alter(ctx, "showcases", func(table *schema.Blueprint) {
		table.ForeignID("chapter_id").Nullable().References("chapters").NullOnDelete()
	})
}
