package importers

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"path"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/storage"

	"app/reading"
	"app/services"
)

var ErrTranscriptionNotConfigured = errors.New("transcription isn't set up: set TRANSCRIPTION_API_KEY (and TRANSCRIPTION_URL for a provider other than OpenAI)")

// Transcribe sends a recording from storage to the speech-to-text API and
// returns what was said, sentence by sentence, with timings.
func Transcribe(ctx context.Context, audioPath, language string) ([]reading.Cue, error) {
	api := services.From(ctx).Transcription
	if api.Key == "" {
		return nil, ErrTranscriptionNotConfigured
	}

	audio, err := storage.GetWithLimit(ctx, audioPath, 200<<20)
	if err != nil {
		return nil, err
	}

	res, err := httpclient.EnsureSuccessful().
		Token(api.Key).
		Timeout(10 * time.Minute).
		Attach("file", httpclient.AttachData(audio, path.Base(audioPath))).
		Form(url.Values{
			"model":                     {api.Model},
			"language":                  {language},
			"response_format":           {"verbose_json"},
			"timestamp_granularities[]": {"segment"},
		}).
		Post(ctx, strings.TrimRight(api.URL, "/")+"/audio/transcriptions")
	if err != nil {
		return nil, fmt.Errorf("transcribing: %w", err)
	}

	transcript, err := res.JSON[struct {
		Text     string `json:"text"`
		Segments []struct {
			Start float64 `json:"start"`
			End   float64 `json:"end"`
			Text  string  `json:"text"`
		} `json:"segments"`
	}]()
	if err != nil {
		return nil, err
	}

	var cues []reading.Cue
	for _, s := range transcript.Segments {
		if text := strings.TrimSpace(s.Text); text != "" {
			cues = append(cues, reading.Cue{
				StartMs: int64(math.Round(s.Start * 1000)),
				EndMs:   int64(math.Round(s.End * 1000)),
				Text:    text,
			})
		}
	}
	if len(cues) == 0 && strings.TrimSpace(transcript.Text) != "" {
		cues = []reading.Cue{{Text: strings.TrimSpace(transcript.Text)}}
	}
	if len(cues) == 0 {
		return nil, errors.New("the recording has no speech the transcriber could hear")
	}

	return reading.MergeCues(cues, 30000), nil
}
