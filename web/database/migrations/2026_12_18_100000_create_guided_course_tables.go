package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGuidedCoursesTable(ctx context.Context) error {
	return schema.Create(ctx, "guided_courses", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(64).Unique()
		table.String("language").Length(16)
		table.String("source_language").Length(16)
		table.String("title")
		table.Text("description")
		table.String("cefr").Length(16).Default("")
		table.String("content_hash").Length(64)
		table.Timestamps()
	})
}

func createGuidedUnitsTable(ctx context.Context) error {
	return schema.Create(ctx, "guided_units", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("guided_course_id").Constrained().CascadeOnDelete()
		table.String("slug").Length(64)
		table.Integer("position")
		table.String("title")
		table.Text("description")
		table.String("cefr").Length(16).Default("")
		table.JSONB("words")
		table.String("reading_title")
		table.Text("reading_text")
		table.Timestamps()

		table.Unique("guided_course_id", "slug")
	})
}

func createGuidedLessonsTable(ctx context.Context) error {
	return schema.Create(ctx, "guided_lessons", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("guided_course_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_unit_id").Constrained().CascadeOnDelete()
		table.String("slug").Length(64)
		table.Integer("position")
		table.String("title")
		table.Text("tip").Nullable()
		table.JSONB("words")
		table.Timestamps()

		table.Unique("guided_course_id", "slug")
		table.Index("guided_unit_id", "position")
	})
}

func createGuidedExercisesTable(ctx context.Context) error {
	return schema.Create(ctx, "guided_exercises", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("guided_course_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_unit_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_lesson_id").Nullable().Constrained().CascadeOnDelete()
		table.String("slug").Length(64)
		table.Integer("position")
		table.String("type").Length(16)
		table.JSONB("data")
		table.Timestamps()

		table.Unique("guided_course_id", "slug")
		table.Index("guided_lesson_id", "position")
		table.Index("guided_unit_id")
	})
}

func createGuidedEnrollmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "guided_enrollments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_course_id").Constrained().CascadeOnDelete()
		// The library course that holds the unit readings the user opened.
		table.ForeignID("course_id").Nullable().Constrained().NullOnDelete()
		table.Timestamp("last_played_at").Nullable()
		table.Timestamps()

		table.Unique("user_id", "guided_course_id")
	})
}

func createGuidedLessonCompletionsTable(ctx context.Context) error {
	return schema.Create(ctx, "guided_lesson_completions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_lesson_id").Constrained().CascadeOnDelete()
		table.Boolean("tested_out").Default(false)
		table.Integer("times").Default(1)
		table.Integer("best_score").Default(0)
		table.Timestamps()

		table.Unique("user_id", "guided_lesson_id")
	})
}

func createGuidedReadingsTable(ctx context.Context) error {
	return schema.Create(ctx, "guided_readings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_unit_id").Constrained().CascadeOnDelete()
		table.ForeignID("lesson_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("user_id", "guided_unit_id")
	})
}

func createGuidedAttemptsTable(ctx context.Context) error {
	return schema.Create(ctx, "guided_attempts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_course_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_unit_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_lesson_id").Nullable().Constrained().CascadeOnDelete()
		table.String("kind").Length(16)
		table.JSONB("exercise_ids")
		table.BigInteger("seed")
		table.Integer("score").Default(0)
		table.Integer("xp").Default(0)
		table.Boolean("passed").Default(false)
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
}

func createGuidedAnswersTable(ctx context.Context) error {
	return schema.Create(ctx, "guided_answers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("guided_attempt_id").Constrained().CascadeOnDelete()
		table.ForeignID("guided_exercise_id").Constrained().CascadeOnDelete()
		table.Text("given")
		table.String("verdict").Length(16)
		table.Boolean("retry").Default(false)
		table.Timestamps()

		table.Index("guided_attempt_id")
	})
}

func createStudyDaysTable(ctx context.Context) error {
	return schema.Create(ctx, "study_days", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Date("day")
		table.Integer("xp").Default(0)
		table.Integer("lessons").Default(0)
		table.Boolean("frozen").Default(false)
		table.Timestamps()

		table.Unique("user_id", "day")
	})
}

func addStudyGoalsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Integer("daily_goal").Default(20)
		table.Integer("streak_freezes").Default(1)
		table.String("time_zone").Length(64).Nullable()
	})
}
