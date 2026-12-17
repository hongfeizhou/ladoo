package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addModuleSourceAndTags(ctx context.Context) error {
	hasSource, err := schema.HasColumn(ctx, "ir_module_module", "source")
	if err != nil {
		return err
	}
	hasTags, err := schema.HasColumn(ctx, "ir_module_module", "tags")
	if err != nil {
		return err
	}
	if hasSource && hasTags {
		return nil
	}

	return schema.Alter(ctx, "ir_module_module", func(table *schema.Blueprint) {
		if !hasSource {
			table.String("source").Length(32).Default("official")
		}
		if !hasTags {
			table.JSONB("tags").Default("[]")
		}
	})
}
