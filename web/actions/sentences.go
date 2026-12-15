package actions

import (
	"cmp"
	"context"
	"errors"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/reading"
)

// ErrPhraseMissing means the sentence doesn't contain the word or phrase it
// is mined for, so a review would have nothing to hide.
var ErrPhraseMissing = errors.New("the sentence doesn't use the phrase")

// Mining is a sentence to practise a word or phrase with.
type Mining struct {
	Language string
	// Text is the word or phrase, as the reader saves it.
	Text     string
	Sentence string
	// Phrase is the exact words to hide, when the reader knows them. Without
	// it, the sentence is searched for Text.
	Phrase      string
	Translation *string
	// Own is set for a sentence the learner wrote rather than read.
	Own bool
}

// MineSentence saves a sentence for a word or phrase, which puts the word
// in review as learning. Mining the same sentence again updates its
// translation.
func MineSentence(ctx context.Context, user *models.User, mining Mining) (models.MinedSentence, TermView, error) {
	sentence := strings.TrimSpace(mining.Sentence)
	phrase, ok := locate(sentence, cmp.Or(strings.TrimSpace(mining.Phrase), mining.Text))
	if !ok {
		return models.MinedSentence{}, TermView{}, ErrPhraseMissing
	}

	view, err := SaveTerm(ctx, user, TermChange{
		Language: mining.Language,
		Text:     mining.Text,
		Status:   models.Learning,
		Context:  &sentence,
	})
	if err != nil {
		return models.MinedSentence{}, TermView{}, err
	}

	// Forms linked to a lemma are reviewed through it, so the sentence goes
	// to the lemma's card, still hiding the form it uses.
	term, err := model.Find[models.Term](ctx, view.ID)
	if err != nil {
		return models.MinedSentence{}, TermView{}, err
	}
	cardID := term.ID
	if term.LemmaID != nil {
		cardID = *term.LemmaID
	}

	translation := mining.Translation
	if translation != nil {
		translation = blankToNil(*translation)
	}
	mined, _, err := model.UpdateOrCreate[models.MinedSentence](ctx,
		db.Values{"term_id": cardID, "text": sentence},
		db.Values{"user_id": user.ID, "phrase": phrase, "translation": translation, "own": mining.Own},
	)

	return mined, view, err
}

// locate finds phrase in sentence whatever its case, and with any spaces or
// punctuation between its words, returning the words as the sentence writes
// them.
func locate(sentence, phrase string) (string, bool) {
	words := strings.Fields(reading.Normalize(phrase))
	if len(words) == 0 {
		return "", false
	}
	for i, word := range words {
		words[i] = regexp.QuoteMeta(word)
	}
	found := regexp.MustCompile(`(?i)` + strings.Join(words, `[\s\p{P}]+`)).FindString(sentence)

	return found, found != ""
}
