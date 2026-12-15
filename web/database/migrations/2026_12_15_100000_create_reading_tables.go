package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStudyLanguageToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("study_language").Length(16).Nullable()
	})
}

func createCoursesTable(ctx context.Context) error {
	return schema.Create(ctx, "courses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("language").Length(16)
		table.String("title")
		table.String("author").Nullable()
		table.Timestamps()

		table.Index("user_id", "language")
	})
}

func createLessonsTable(ctx context.Context) error {
	return schema.Create(ctx, "lessons", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("course_id").Nullable().Constrained().CascadeOnDelete()
		table.Integer("position").Default(0)
		table.String("language").Length(16)
		table.String("title")
		table.String("kind").Length(16).Default("text")
		table.String("status").Length(16).Default("ready")
		table.Text("error").Nullable()
		table.Text("source_url").Nullable()
		table.String("youtube_id").Length(32).Nullable()
		table.String("audio_path").Nullable()
		table.Timestamp("opened_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "language")
		table.Index("course_id", "position")
	})
}

func createSentencesTable(ctx context.Context) error {
	return schema.Create(ctx, "sentences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("lesson_id").Constrained().CascadeOnDelete()
		table.Integer("position")
		table.Integer("paragraph").Default(0)
		table.Text("text")
		table.BigInteger("start_ms").Nullable()
		table.BigInteger("end_ms").Nullable()

		table.Index("lesson_id", "position")
	})
}

func createTermsTable(ctx context.Context) error {
	return schema.Create(ctx, "terms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("lemma_id").Nullable().References("terms").NullOnDelete()
		table.String("language").Length(16)
		table.String("text")
		table.String("status").Length(16).Default("learning")
		table.Text("meaning").Nullable()
		table.Text("context").Nullable()
		table.Integer("srs_interval").Default(0)
		table.Double("srs_ease").Default(2.5)
		table.Integer("srs_reps").Default(0)
		table.Integer("srs_lapses").Default(0)
		table.Timestamp("due_at").Nullable()
		table.Timestamp("last_reviewed_at").Nullable()
		table.Timestamp("known_at").Nullable()
		table.Timestamps()

		table.Unique("user_id", "language", "text")
		table.Index("user_id", "language", "status")
		table.Index("user_id", "due_at")
	})
}

func createReviewsTable(ctx context.Context) error {
	return schema.Create(ctx, "reviews", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("term_id").Constrained().CascadeOnDelete()
		table.SmallInteger("rating")
		table.Timestamp("reviewed_at")

		table.Index("user_id", "reviewed_at")
	})
}

func createAPITokensTable(ctx context.Context) error {
	return schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("token_hash").Length(64).Unique()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
}
