package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTaskTable(ctx context.Context) error {
	return schema.Create(ctx, "task", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamps()
	})
}
