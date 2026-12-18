package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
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
	token    string
	noCoreML bool
}

func (*DownloadSpeech) Name() string { return "speech:download" }
func (*DownloadSpeech) Description() string {
	return "Download the Phonon speech models and voices the server offers to devices"
}

func (d *DownloadSpeech) Flags(flags *flag.FlagSet) {
	flags.StringVar(&d.token, "token", "", "A Hugging Face access token, for the gated checkpoints (default: $HF_TOKEN)")
	flags.BoolVar(&d.noCoreML, "no-coreml", false, "Skip the Core ML bundles that iOS runs")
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

		if !d.noCoreML {
			if err := d.coreML(ctx, c, settings, language, model, folder); err != nil {
				return err
			}
		}

		if !settings.Allowed(language) {
			c.Warn(offHint(settings, language, model))
		}
	}

	return nil
}

// coreML fetches the language's published Core ML bundle, for iOS, or says
// how to export one.
func (d *DownloadSpeech) coreML(ctx context.Context, c *console.Console, settings speech.Settings, language string, model speech.Model, folder string) error {
	bundle := filepath.Join(folder, speech.CoreMLFolder)
	if model.CoreML == nil {
		if speech.IsBundle(bundle) {
			if err := speech.VerifyBundle(bundle); err != nil {
				c.Errorf("The Core ML bundle in %s is broken: %v. Export it again.", bundle, err)
				return console.Exit(1)
			}
			c.Successf("%s: the Core ML bundle in %s is whole; iOS speaks with it.", language, bundle)
			return nil
		}
		c.Info(fmt.Sprintf("%s: no Core ML bundle is published, so iOS uses the system's voices. To export one into %s, "+
			"see /docs/self-hosting/configuration, Core ML bundles for iOS.", language, bundle))
		return nil
	}

	err := speech.DownloadCoreML(ctx, settings.Releases, *model.CoreML, folder, func(size int64) {
		c.Step(fmt.Sprintf("%s (%s)", model.CoreML.Asset, megabytes(size)))
	})
	if err != nil {
		return fmt.Errorf("core ml bundle: %w", err)
	}
	c.Successf("%s: the Core ML bundle for iOS is in %s.", language, bundle)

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
