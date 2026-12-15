package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions"
	"app/models"
	"app/reading"
	"app/support/languages"
)

type tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	run         func(ctx context.Context, user *models.User, arguments json.RawMessage) (any, error)
}

func toolList() []tool {
	return tools
}

var languageProperty = map[string]any{
	"type":        "string",
	"description": "ISO 639-1 code of the language, like es or ja. Defaults to the language the user is studying.",
}

func schema(required []string, properties map[string]any) map[string]any {
	s := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		s["required"] = required
	}

	return s
}

var tools = []tool{
	{
		Name:        "get_progress",
		Description: "The user's progress in a language: known and learning word counts, reviews due, and lessons. Also lists the languages they have words in.",
		InputSchema: schema(nil, map[string]any{"language": languageProperty}),
		run:         getProgress,
	},
	{
		Name:        "list_words",
		Description: "The words and phrases the user has marked in a language, with their status (known, learning or ignored) and meaning. Words not listed are new to the user.",
		InputSchema: schema(nil, map[string]any{
			"language": languageProperty,
			"status":   map[string]any{"type": "string", "enum": []string{"known", "learning", "ignored"}},
			"limit":    map[string]any{"type": "integer", "minimum": 1, "maximum": 5000, "default": 1000},
			"offset":   map[string]any{"type": "integer", "minimum": 0, "default": 0},
		}),
		run: listWords,
	},
	{
		Name:        "list_lessons",
		Description: "The user's most recent lessons in a language.",
		InputSchema: schema(nil, map[string]any{
			"language": languageProperty,
			"limit":    map[string]any{"type": "integer", "minimum": 1, "maximum": 200, "default": 50},
		}),
		run: listLessons,
	},
	{
		Name:        "get_lesson",
		Description: "A lesson's full text, and the user's words that appear in it.",
		InputSchema: schema([]string{"id"}, map[string]any{"id": map[string]any{"type": "integer"}}),
		run:         getLesson,
	},
	{
		Name:        "create_lesson",
		Description: "Saves a text as a new lesson the user can read in openlingq. Every line break starts a new paragraph, and blank lines are dropped, so keep each paragraph on one line.",
		InputSchema: schema([]string{"title", "text"}, map[string]any{
			"language": languageProperty,
			"title":    map[string]any{"type": "string", "maxLength": 255},
			"text":     map[string]any{"type": "string", "maxLength": 200000},
		}),
		run: createLesson,
	},
	{
		Name:        "mark_words",
		Description: "Sets the status of words or phrases, for example to record words the user says they already know.",
		InputSchema: schema([]string{"words", "status"}, map[string]any{
			"language": languageProperty,
			"words":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "maxItems": 500},
			"status":   map[string]any{"type": "string", "enum": []string{"known", "learning", "ignored"}},
		}),
		run: markWords,
	},
}

func getProgress(ctx context.Context, user *models.User, arguments json.RawMessage) (any, error) {
	var args struct {
		Language string `json:"language"`
	}
	if err := decode(arguments, &args); err != nil {
		return nil, err
	}
	language, err := languageOf(user, args.Language)
	if err != nil {
		return nil, err
	}

	stats, err := actions.ProgressStats(ctx, user, language)
	if err != nil {
		return nil, err
	}

	studied, err := model.Query[models.Term]().Scope(models.OwnedBy[models.Term](user)).Distinct().OrderBy("language").Pluck[string](ctx, "language")
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"language":          language,
		"studying":          user.Language(),
		"known_words":       stats.Known,
		"learning_words":    stats.Learning,
		"reviews_due":       stats.Due,
		"lessons":           stats.Lessons,
		"lessons_completed": stats.Completed,
		"languages":         studied,
	}, nil
}

func listWords(ctx context.Context, user *models.User, arguments json.RawMessage) (any, error) {
	var args struct {
		Language string `json:"language"`
		Status   string `json:"status"`
		Limit    int    `json:"limit"`
		Offset   int    `json:"offset"`
	}
	if err := decode(arguments, &args); err != nil {
		return nil, err
	}
	language, err := languageOf(user, args.Language)
	if err != nil {
		return nil, err
	}
	if args.Limit <= 0 || args.Limit > 5000 {
		args.Limit = 1000
	}

	query := model.Query[models.Term]().Scope(models.OwnedBy[models.Term](user)).WhereEq("language", language).With("lemma")
	switch models.TermStatus(args.Status) {
	case models.Known, models.Learning, models.Ignored:
		query = query.WhereEq("status", args.Status)
	case "":
	default:
		return nil, fmt.Errorf("status must be known, learning or ignored")
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, err
	}
	terms, err := query.OrderBy("text").Offset(max(args.Offset, 0)).Limit(args.Limit).Get(ctx)
	if err != nil {
		return nil, err
	}

	type word struct {
		Word    string  `json:"word"`
		Status  string  `json:"status"`
		Meaning *string `json:"meaning,omitempty"`
		Lemma   *string `json:"lemma,omitempty"`
	}
	words := make([]word, len(terms))
	for i, t := range terms {
		words[i] = word{Word: t.Text, Status: string(t.Status), Meaning: t.Meaning}
		if t.Lemma != nil {
			words[i].Lemma = &t.Lemma.Text
		}
	}

	return map[string]any{"language": language, "total": total, "words": words}, nil
}

func listLessons(ctx context.Context, user *models.User, arguments json.RawMessage) (any, error) {
	var args struct {
		Language string `json:"language"`
		Limit    int    `json:"limit"`
	}
	if err := decode(arguments, &args); err != nil {
		return nil, err
	}
	language, err := languageOf(user, args.Language)
	if err != nil {
		return nil, err
	}
	if args.Limit <= 0 || args.Limit > 200 {
		args.Limit = 50
	}

	lessons, err := model.Query[models.Lesson]().Scope(models.OwnedBy[models.Lesson](user)).
		WhereEq("language", language).Latest("created_at").Limit(args.Limit).Get(ctx)
	if err != nil {
		return nil, err
	}

	type summary struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		Kind      string `json:"kind"`
		Status    string `json:"status"`
		Completed bool   `json:"completed"`
	}
	list := make([]summary, len(lessons))
	for i, l := range lessons {
		list[i] = summary{ID: l.ID, Title: l.Title, Kind: string(l.Kind), Status: string(l.Status), Completed: l.CompletedAt != nil}
	}

	return map[string]any{"language": language, "lessons": list}, nil
}

func getLesson(ctx context.Context, user *models.User, arguments json.RawMessage) (any, error) {
	var args struct {
		ID int64 `json:"id"`
	}
	if err := decode(arguments, &args); err != nil {
		return nil, err
	}

	lesson, err := model.Query[models.Lesson]().Scope(models.OwnedBy[models.Lesson](user)).Find(ctx, args.ID)
	if err != nil {
		return nil, fmt.Errorf("no lesson with id %d", args.ID)
	}
	sentences, err := model.Query[models.Sentence]().WhereEq("lesson_id", lesson.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return nil, err
	}

	var text strings.Builder
	paragraph := int64(-1)
	for _, s := range sentences {
		switch {
		case paragraph == -1:
		case s.Paragraph != paragraph:
			text.WriteString("\n\n")
		default:
			text.WriteString(" ")
		}
		paragraph = s.Paragraph
		text.WriteString(s.Text)
	}

	terms, err := actions.TermsIn(ctx, user, lesson.Language, text.String())
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"id":       lesson.ID,
		"title":    lesson.Title,
		"language": lesson.Language,
		"status":   lesson.Status,
		"text":     text.String(),
		"words":    terms,
	}, nil
}

func createLesson(ctx context.Context, user *models.User, arguments json.RawMessage) (any, error) {
	var args struct {
		Language string `json:"language"`
		Title    string `json:"title"`
		Text     string `json:"text"`
	}
	if err := decode(arguments, &args); err != nil {
		return nil, err
	}
	language, err := languageOf(user, args.Language)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(args.Title)
	paragraphs := reading.Paragraphs(args.Text)
	switch {
	case title == "" || len([]rune(title)) > 255:
		return nil, errors.New("title is required, and at most 255 characters")
	case len(paragraphs) == 0 || utf8.RuneCountInString(args.Text) > 200_000:
		return nil, errors.New("text is required, and at most 200,000 characters")
	}

	lesson := models.Lesson{UserID: user.ID, Language: language, Title: title, Kind: models.TextLesson}
	if err := actions.CreateLesson(ctx, &lesson, paragraphs); err != nil {
		return nil, err
	}

	link, err := urls.Route(ctx, "lessons.show", "lesson", &lesson)
	if err != nil {
		return nil, err
	}

	return map[string]any{"id": lesson.ID, "title": lesson.Title, "language": language, "url": link}, nil
}

func markWords(ctx context.Context, user *models.User, arguments json.RawMessage) (any, error) {
	var args struct {
		Language string   `json:"language"`
		Words    []string `json:"words"`
		Status   string   `json:"status"`
	}
	if err := decode(arguments, &args); err != nil {
		return nil, err
	}
	language, err := languageOf(user, args.Language)
	if err != nil {
		return nil, err
	}
	status := models.TermStatus(args.Status)
	if status != models.Known && status != models.Learning && status != models.Ignored {
		return nil, errors.New("status must be known, learning or ignored")
	}
	if len(args.Words) > 500 {
		return nil, errors.New("mark at most 500 words at a time")
	}

	marked := 0
	for _, word := range args.Words {
		if _, err := actions.SaveTerm(ctx, user, actions.TermChange{Language: language, Text: word, Status: status}); err != nil {
			if errors.Is(err, actions.ErrEmptyTerm) {
				continue
			}
			return nil, err
		}
		marked++
	}

	return map[string]any{"language": language, "marked": marked, "status": status}, nil
}

func languageOf(user *models.User, code string) (string, error) {
	if code == "" {
		code = user.Language()
	}
	if code == "" {
		return "", errors.New("the user hasn't chosen a language yet; pass language")
	}
	if _, ok := languages.Find(code); !ok {
		return "", fmt.Errorf("unsupported language %q", code)
	}

	return code, nil
}

func decode(arguments json.RawMessage, v any) error {
	if err := json.Unmarshal(arguments, v); err != nil {
		return fmt.Errorf("invalid arguments: %v", err)
	}

	return nil
}
