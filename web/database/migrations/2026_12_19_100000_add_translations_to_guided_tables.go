package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addTranslationsToGuidedTables keeps the titles, descriptions and tips of the
// courses, units and lessons in the other interface languages, by locale.
func addTranslationsToGuidedTables(ctx context.Context) error {
	for _, table := range []string{"guided_courses", "guided_units", "guided_lessons"} {
		if err := schema.Alter(ctx, table, func(table *schema.Blueprint) {
			table.JSONB("translations").Default("{}")
		}); err != nil {
			return err
		}
	}

	return nil
}
