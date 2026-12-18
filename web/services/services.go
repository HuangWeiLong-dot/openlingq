package services

import (
	"context"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"app/docs"
	"app/resources"
	"app/speech"
)

type Services struct {
	Transcription Transcription
	// YTDLP is the yt-dlp program that reads YouTube videos' subtitles.
	YTDLP string
	// ScrapeCreatorsKey is an api.scrapecreators.com key. With one, YouTube
	// imports that YouTube's bot check blocks are read through that service.
	ScrapeCreatorsKey string
	// DictionaryURL is the Wiktionary REST API that word lookups use.
	DictionaryURL string
	Stripe        Stripe
	Desertant     Desertant
	// Phonon is which languages devices speak with Gradium's Phonon models,
	// and where the model files are.
	Phonon speech.Settings
	Docs   *docs.Library
	// Registration is whether new people may sign up, with a password or
	// Google. A private install turns it off.
	Registration bool
	// SearchIndexing lets search engines index the public pages. Off by
	// default, so self-hosted servers stay out of search results and don't
	// compete with each other's copies of the same pages.
	SearchIndexing bool
	// DiscordEnabled is whether people can link their Discord account in
	// Settings: the Discord application's client ID and secret are set.
	DiscordEnabled bool
	// GoogleEnabled is whether people can sign in with Google, which the apps
	// read from /api/v1/instance.
	GoogleEnabled bool
}

// Desertant is Desert Ant Labs' on-device models (desertant.com), which the
// browser and the apps run themselves: Voz transcribes recordings and Tongue
// tells which language a text is in. They're on unless a server turns them
// off. A production install sets its free API key from platform.desertant.com;
// the key ships to devices, like any client key.
type Desertant struct {
	Enabled bool   `json:"enabled"`
	APIKey  string `json:"api_key"`
}

// Stripe sells the hosted version. Self-hosted installs leave it unset, and
// billing stays out of sight.
type Stripe struct {
	API           *httpclient.Client
	SecretKey     string
	WebhookSecret string
	// Prices are the Cloud plan's Stripe price IDs, by billing interval.
	Prices map[string]string
}

// Enabled reports whether checkout can run: a key and both prices are set.
func (s Stripe) Enabled() bool {
	return s.SecretKey != "" && s.Prices["monthly"] != "" && s.Prices["annually"] != ""
}

// stripeVersion pins the API version, so a change of the account's default in
// Stripe's dashboard can't change the responses billing.Sync reads.
const stripeVersion = "2025-03-31.basil"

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
		YTDLP:             env.String("YTDLP_PATH", "yt-dlp"),
		ScrapeCreatorsKey: env.String("SCRAPECREATORS_API_KEY", ""),
		Docs:              docsLibrary(env),
		Desertant: Desertant{
			Enabled: env.Bool("DESERTANT_ENABLED", true),
			APIKey:  env.String("DESERTANT_API_KEY", ""),
		},
		Phonon: speech.Settings{
			Enabled:       env.Bool("PHONON_ENABLED", true),
			Languages:     speech.ParseLanguages(env.String("PHONON_LANGUAGES", "en")),
			NonCommercial: env.Bool("PHONON_NONCOMMERCIAL", false),
			Dir:           env.String("PHONON_DIR", ""),
			URL:           env.String("PHONON_URL", ""),
			Hub:           env.String("PHONON_HUB_URL", "https://huggingface.co"),
			Releases:      env.String("PHONON_RELEASES_URL", "https://github.com/gradium-ai/xn-ptts/releases/download"),
		},
		DictionaryURL:  env.String("DICTIONARY_URL", "https://en.wiktionary.org/api/rest_v1"),
		Registration:   env.Bool("REGISTRATION_ENABLED", true),
		SearchIndexing: env.Bool("SEARCH_INDEXING", false),
		DiscordEnabled: env.String("DISCORD_CLIENT_ID", "") != "" && env.String("DISCORD_CLIENT_SECRET", "") != "",
		GoogleEnabled:  env.String("GOOGLE_CLIENT_ID", "") != "" && env.String("GOOGLE_CLIENT_SECRET", "") != "",
		Stripe: Stripe{
			API: httpclient.BaseURL("https://api.stripe.com/v1").
				Token(env.String("STRIPE_SECRET_KEY", "")).
				Header("Stripe-Version", stripeVersion).
				AcceptJSON().
				EnsureSuccessful(),
			SecretKey:     env.String("STRIPE_SECRET_KEY", ""),
			WebhookSecret: env.String("STRIPE_WEBHOOK_SECRET", ""),
			Prices: map[string]string{
				"monthly":  env.String("STRIPE_PRICE_MONTHLY", ""),
				"annually": env.String("STRIPE_PRICE_ANNUALLY", ""),
			},
		},
	}
}

// docsLibrary reads the documentation embedded in the binary, or, during local
// development, from resources/docs on every request, so edits show up
// without rebuilding the server.
func docsLibrary(env *config.Env) *docs.Library {
	const dir = "resources/docs"
	if env.String("APP_ENV", "production") == string(config.Local) {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return docs.NewLibrary(os.DirFS(dir), true)
		}
	}

	return docs.NewLibrary(resources.Docs, false)
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
