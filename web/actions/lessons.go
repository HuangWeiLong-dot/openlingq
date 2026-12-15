package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/importers"
	"app/models"
	"app/reading"
)

// CreateLesson saves a lesson with its text, split into paragraphs and
// sentences.
func CreateLesson(ctx context.Context, lesson *models.Lesson, paragraphs []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, lesson); err != nil {
			return err
		}

		return insertSentences(ctx, splitSentences(lesson.ID, paragraphs))
	})
}

// FillLesson gives a lesson that was waiting on an import its text, and makes
// it ready to read.
func FillLesson(ctx context.Context, lesson *models.Lesson, title string, paragraphs []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := replaceSentences(ctx, lesson, splitSentences(lesson.ID, paragraphs)); err != nil {
			return err
		}

		return ready(ctx, lesson, title)
	})
}

// FillTimedLesson gives a lesson the sentences of its audio or video, with
// their timings.
func FillTimedLesson(ctx context.Context, lesson *models.Lesson, title string, cues []reading.Cue) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := replaceSentences(ctx, lesson, timedSentences(lesson.ID, cues)); err != nil {
			return err
		}

		return ready(ctx, lesson, title)
	})
}

// CreateTimedLesson saves a lesson whose subtitles came with it, such as a
// video imported with its caption file.
func CreateTimedLesson(ctx context.Context, lesson *models.Lesson, cues []reading.Cue) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, lesson); err != nil {
			return err
		}

		return insertSentences(ctx, timedSentences(lesson.ID, cues))
	})
}

func timedSentences(lessonID int64, cues []reading.Cue) []models.Sentence {
	sentences := make([]models.Sentence, len(cues))
	for i, cue := range cues {
		sentences[i] = models.Sentence{
			LessonID: lessonID,
			Position: int64(i),
			Text:     cue.Text,
			StartMs:  &cue.StartMs,
			EndMs:    &cue.EndMs,
		}
	}

	return sentences
}

// FailLesson marks a lesson failed with the reason. An import that timed out
// has a cancelled ctx, so the write gets a few seconds of its own, or the
// lesson would stay processing forever.
func FailLesson(ctx context.Context, lesson *models.Lesson, cause error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	return model.Update(ctx, lesson, db.Values{"status": models.LessonFailed, "error": cause.Error()})
}

// ImportBook saves a book as a course with one lesson per chapter.
func ImportBook(ctx context.Context, user *models.User, language string, book importers.Book) (models.Course, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Course, error) {
		course := models.Course{UserID: user.ID, Language: language, Title: book.Title}
		if book.Author != "" {
			course.Author = &book.Author
		}
		if err := model.Create(ctx, &course); err != nil {
			return course, err
		}

		for i, chapter := range book.Chapters {
			lesson := models.Lesson{
				UserID:   user.ID,
				CourseID: &course.ID,
				Position: int64(i + 1),
				Language: language,
				Title:    truncate(chapter.Title, 255),
				Kind:     models.BookLesson,
			}
			if err := CreateLesson(ctx, &lesson, chapter.Paragraphs); err != nil {
				return course, fmt.Errorf("saving chapter %d: %w", i+1, err)
			}
		}

		return course, nil
	})
}

func splitSentences(lessonID int64, paragraphs []string) []models.Sentence {
	var sentences []models.Sentence
	for p, paragraph := range paragraphs {
		for _, text := range reading.Sentences(paragraph) {
			sentences = append(sentences, models.Sentence{
				LessonID:  lessonID,
				Position:  int64(len(sentences)),
				Paragraph: int64(p),
				Text:      text,
			})
		}
	}

	return sentences
}

func replaceSentences(ctx context.Context, lesson *models.Lesson, sentences []models.Sentence) error {
	if _, err := model.Query[models.Sentence]().WhereEq("lesson_id", lesson.ID).Delete(ctx); err != nil {
		return err
	}

	return insertSentences(ctx, sentences)
}

func insertSentences(ctx context.Context, sentences []models.Sentence) error {
	if len(sentences) == 0 {
		return nil
	}

	return model.InsertMany(ctx, sentences)
}

func ready(ctx context.Context, lesson *models.Lesson, title string) error {
	values := db.Values{"status": models.LessonReady, "error": nil}
	if title != "" {
		values["title"] = truncate(title, 255)
	}

	return model.Update(ctx, lesson, values)
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}

	return s
}
