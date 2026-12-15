package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Transcription Transcription
	// YTDLP is the yt-dlp program that reads YouTube videos' subtitles.
	YTDLP string
	// DictionaryURL is the Wiktionary REST API that word lookups use.
	DictionaryURL string
}

// Transcription is an OpenAI-compatible speech-to-text API, such as OpenAI,
// Groq, or a self-hosted faster-whisper server.
type Transcription struct {
	URL   string
	Key   string
	Model string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Transcription: Transcription{
			URL:   env.String("TRANSCRIPTION_URL", "https://api.openai.com/v1"),
			Key:   env.String("TRANSCRIPTION_API_KEY", ""),
			Model: env.String("TRANSCRIPTION_MODEL", "whisper-1"),
		},
		YTDLP:         env.String("YTDLP_PATH", "yt-dlp"),
		DictionaryURL: env.String("DICTIONARY_URL", "https://en.wiktionary.org/api/rest_v1"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
