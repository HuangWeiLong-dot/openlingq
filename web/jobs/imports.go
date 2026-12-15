package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/importers"
	"app/models"
)

// An import that fails marks its lesson failed with the reason, so the reader
// can tell the user what went wrong, instead of retrying...

type ImportArticle struct {
	Lesson models.Lesson `queue:"model"`
}

func (j ImportArticle) Handle(ctx context.Context) error {
	doc, err := importers.FetchArticle(ctx, *j.Lesson.SourceURL)
	if err != nil {
		return actions.FailLesson(ctx, &j.Lesson, err)
	}

	return actions.FillLesson(ctx, &j.Lesson, doc.Title, doc.Paragraphs)
}

type ImportYouTube struct {
	Lesson models.Lesson `queue:"model"`
}

func (ImportYouTube) JobOptions() queue.Options {
	return queue.Options{Timeout: 3 * time.Minute}
}

func (j ImportYouTube) Handle(ctx context.Context) error {
	video, err := importers.FetchYouTube(ctx, *j.Lesson.YouTubeID, j.Lesson.Language)
	if err != nil {
		return actions.FailLesson(ctx, &j.Lesson, err)
	}

	return actions.FillTimedLesson(ctx, &j.Lesson, video.Title, video.Cues)
}

type TranscribeAudio struct {
	Lesson models.Lesson `queue:"model"`
}

func (TranscribeAudio) JobOptions() queue.Options {
	return queue.Options{Timeout: 15 * time.Minute}
}

func (j TranscribeAudio) Handle(ctx context.Context) error {
	cues, err := importers.Transcribe(ctx, *j.Lesson.AudioPath, j.Lesson.Language)
	if err != nil {
		return actions.FailLesson(ctx, &j.Lesson, err)
	}

	return actions.FillTimedLesson(ctx, &j.Lesson, "", cues)
}
