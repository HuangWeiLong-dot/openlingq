package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/services"
	"app/speech"
)

// DownloadSpeech fetches Phonon checkpoints and their voices from Hugging
// Face into the folder the server serves them from, so browsers and the apps
// speak those languages on the device without reaching the Hub.
type DownloadSpeech struct {
	token string
}

func (*DownloadSpeech) Name() string { return "speech:download" }
func (*DownloadSpeech) Description() string {
	return "Download the Phonon speech models and voices the server offers to devices"
}

func (d *DownloadSpeech) Flags(flags *flag.FlagSet) {
	flags.StringVar(&d.token, "token", "", "A Hugging Face access token, for the gated checkpoints (default: $HF_TOKEN)")
}

func (*DownloadSpeech) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "LANGUAGE", Description: "Languages to download (en, es, it, de, fr, pt); default: those in PHONON_LANGUAGES", Many: true}}
}

func (d *DownloadSpeech) Run(ctx context.Context, c *console.Console) error {
	settings := services.From(ctx).Phonon
	wanted := c.Args
	if len(wanted) == 0 {
		wanted = settings.Languages
	}
	token := d.token
	if token == "" {
		token = os.Getenv("HF_TOKEN")
	}

	for _, language := range wanted {
		model, ok := speech.Models[language]
		if !ok {
			c.Errorf("There is no Phonon checkpoint for %q. Languages with one: %s.", language, strings.Join(sortedKeys(speech.Models), ", "))
			return console.Exit(1)
		}

		c.Info(fmt.Sprintf("%s: %s, voice %s, licence %s.", language, model.Repo, model.Voice.Name, model.License))
		if model.NonCommercial() {
			c.Warn("CC BY-NC 4.0: free for non-commercial use only. A server that charges for access must not offer it.")
		}

		folder := settings.Folder(config.From(ctx).App.StoragePath(), language)
		err := speech.Download(ctx, settings.Hub, model, folder, token, func(file string, size int64) {
			c.Step(fmt.Sprintf("%s (%s)", file, megabytes(size)))
		})
		if errors.Is(err, speech.ErrGated) {
			c.Errorf("Hugging Face refused %s. Sign in at https://huggingface.co/%s and accept the model's terms, "+
				"create a read token at https://huggingface.co/settings/tokens, then run this again with HF_TOKEN set or --token.", model.Repo, model.Repo)
			return console.Exit(1)
		}
		if err != nil {
			return err
		}
		c.Successf("%s is in %s.", language, folder)

		if !settings.Allowed(language) {
			c.Warn(offHint(settings, language, model))
		}
	}

	return nil
}

// offHint says what keeps a downloaded language off.
func offHint(settings speech.Settings, language string, model speech.Model) string {
	switch {
	case !settings.Enabled:
		return "PHONON_ENABLED is false: devices won't use it until it is true."
	case !slices.Contains(settings.Languages, language):
		return fmt.Sprintf("Add %s to PHONON_LANGUAGES for devices to use it.", language)
	case model.NonCommercial() && !settings.NonCommercial:
		return "Set PHONON_NONCOMMERCIAL=true, if the server doesn't charge, for devices to use it."
	}

	return ""
}

func megabytes(size int64) string {
	if size < 0 {
		return "size unknown"
	}

	return fmt.Sprintf("%.1f MB", float64(size)/1e6)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	return keys
}
