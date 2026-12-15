package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestAnImportThatTimesOutIsMarkedFailed(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).PreventStrayRequests()
	lesson := client.Create(factories.Lesson, func(l *models.Lesson) {
		l.Kind = models.ArticleLesson
		l.Status = models.LessonProcessing
		l.SourceURL = new("https://example.com/noticia")
	})

	// The worker cancels the attempt's context when its timeout runs out.
	ctx, cancel := context.WithCancel(client.Context())
	cancel()
	if err := (jobs.ImportArticle{Lesson: lesson}).Handle(ctx); err != nil {
		t.Fatal(err)
	}

	lesson, err := model.Find[models.Lesson](client.Context(), lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	if lesson.Status != models.LessonFailed || lesson.Error == nil {
		t.Errorf("lesson = %+v", lesson)
	}
}
