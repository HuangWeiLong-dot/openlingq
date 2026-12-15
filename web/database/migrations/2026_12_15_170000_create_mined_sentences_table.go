package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createMinedSentencesTable holds the sentences learners mine for a word or
// phrase: the line they read it in, and the ones they write with it. Reviews
// hide the phrase in one of them.
func createMinedSentencesTable(ctx context.Context) error {
	return schema.Create(ctx, "mined_sentences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("term_id").Constrained().CascadeOnDelete()
		table.Text("text")
		// The words to hide: the term's text, or the form of it the sentence
		// uses (went, for a card about go).
		table.String("phrase")
		table.Text("translation").Nullable()
		// Whether the learner wrote it, rather than mined it from a lesson.
		table.Boolean("own").Default(false)
		table.Timestamps()

		table.Index("term_id")
	})
}
