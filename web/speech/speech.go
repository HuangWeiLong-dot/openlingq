// Package speech says which languages the web app and the native apps speak
// with Gradium's Phonon on the device, and where each language's model files
// are. The server never runs the models: it only tells devices where to fetch
// them, and can serve the files itself from a folder that speech:download
// fills.
package speech

import (
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Model is the Phonon checkpoint a language speaks with, pinned to a commit
// so a cached file never goes stale, and the voice it speaks in.
type Model struct {
	Repo     string
	Revision string
	// License is the checkpoint's licence, as Hugging Face names it.
	License string
	// Gated checkpoints need their terms accepted on Hugging Face, and a token,
	// to download: browsers can't fetch them from the Hub.
	Gated bool
	Voice Voice
	// CoreML is the checkpoint exported for Core ML, which is what Phonon
	// runs on iOS, where one is published.
	CoreML *Export
}

// Export is a Core ML bundle made by xn-ptts's export_coreml example: a zip
// of one folder holding bundle.json and the files it lists, published as an
// asset of an xn-ptts release.
type Export struct {
	// Asset is the zip's path under the releases' download address.
	Asset  string
	SHA256 string
}

// Voice is a voice from the gradium/phonon-voices catalog (voices.jsonl).
type Voice struct {
	Name string
	ID   string
}

// NonCommercial reports whether the checkpoint's licence forbids commercial
// use, which a server that charges must not do.
func (m Model) NonCommercial() bool {
	return strings.Contains(m.License, "-nc-")
}

// VoicesRepo is Gradium's voice catalog (Apache-2.0), pinned like the models.
const (
	VoicesRepo     = "gradium/phonon-voices"
	VoicesRevision = "48cc4f312168a83651a71485b58640f09ad4bc36"
)

// Models are the published checkpoints, by language. Each voice is a calm,
// clearly articulated native voice of the language, chosen from the catalog
// for a learner to hear well. There is none for Russian or Ukrainian, which
// keep the device's own voices.
var Models = map[string]Model{
	"en": {
		Repo: "gradium/phonon-31m-en", Revision: "0a1604157a6c659480e779361a61f809451d0d49", License: "apache-2.0", Voice: Voice{Name: "Hadley", ID: "bXwrkHhURL1VFJdG"},
		CoreML: &Export{Asset: "v0.9.0/phonon-31m-en-coreml.zip", SHA256: "4019f3cda8e9922872243e5fdbcf33b359ff47f09b66050d7715f993450a4d14"},
	},
	"es": {Repo: "gradium/phonon-40m-es", Revision: "10ebf088aa5f45982b1c418ecba239e6198efa40", License: "cc-by-nc-4.0", Gated: true, Voice: Voice{Name: "Nerea", ID: "EQcQFGkYfMn5YJgx"}},
	"it": {Repo: "gradium/phonon-40m-it", Revision: "8dee8696bdeb7e7df54792e656e9ae7c00ad1ea9", License: "cc-by-nc-4.0", Gated: true, Voice: Voice{Name: "Francesca", ID: "1QupXFbRKqU8ni74"}},
	"de": {Repo: "gradium/phonon-40m-de", Revision: "f373084f66f8921049f28700559cf54039e6ef31", License: "cc-by-nc-4.0", Gated: true, Voice: Voice{Name: "Nele", ID: "2A2fFf8SkDEJ8nzx"}},
	"fr": {Repo: "gradium/phonon-40m-fr", Revision: "313e09abe39ebe470160d58b6e9adfd59a0f3e6a", License: "cc-by-nc-4.0", Gated: true, Voice: Voice{Name: "Lucien", ID: "LIv4NaG8ay4Mhqtd"}},
	"pt": {Repo: "gradium/phonon-40m-multilingual", Revision: "6cd789ef4d045ecaaf164e8c49483f90f7346c48", License: "cc-by-nc-4.0", Gated: true, Voice: Voice{Name: "Flávia", ID: "gOc90Rjmv5CobHCj"}},
}

// Files are what a language's folder holds, as the server serves them.
var Files = []string{"config.json", "tokenizer.json", "model.q8.gguf", "voice.safetensors"}

// CoreMLFolder is the subfolder of a language's folder that holds its Core ML
// bundle, served at /speech/<language>/coreml/.
const CoreMLFolder = "coreml"

// Source is where a file of the model is on the Hub, relative to hub.
func (m Model) Source(file string) string {
	if file == "voice.safetensors" {
		return VoicesRepo + "/resolve/" + VoicesRevision + "/voices/" + m.Voice.ID + ".safetensors"
	}

	return m.Repo + "/resolve/" + m.Revision + "/" + file
}

// Settings are the server's choices, from the PHONON_* variables.
type Settings struct {
	Enabled bool
	// Languages are the languages to speak with Phonon. Those without a
	// checkpoint are left out.
	Languages []string
	// NonCommercial is the operator's word that the server doesn't charge,
	// which the CC BY-NC checkpoints need.
	NonCommercial bool
	// Dir is the folder the files are in, served at /speech; empty means
	// storage/app/speech.
	Dir string
	// URL is where devices fetch the files instead, such as a CDN holding the
	// same folders; empty means this server.
	URL string
	// Hub is Hugging Face, or a mirror of it.
	Hub string
	// Releases is where xn-ptts's release assets are downloaded from: GitHub,
	// or a mirror of it.
	Releases string
}

// ParseLanguages reads a comma-separated list of language codes.
func ParseLanguages(list string) []string {
	var languages []string
	for item := range strings.SplitSeq(list, ",") {
		if item = strings.ToLower(strings.TrimSpace(item)); item != "" {
			languages = append(languages, item)
		}
	}

	return languages
}

// Language is a language devices speak with Phonon, and its files.
type Language struct {
	Language   string    `json:"language"`
	Model      string    `json:"model"`
	Revision   string    `json:"revision"`
	License    string    `json:"license"`
	SampleRate int       `json:"sample_rate"`
	Files      ModelURLs `json:"files"`
	Voice      VoiceURL  `json:"voice"`
}

type ModelURLs struct {
	Config    string `json:"config"`
	Tokenizer string `json:"tokenizer"`
	WeightsQ8 string `json:"weights_q8"`
	// CoreML is the address of a Core ML bundle, ending in a slash, that
	// serves bundle.json and the files it lists, for iOS.
	CoreML string `json:"coreml,omitempty"`
}

type VoiceURL struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Offer is what the server tells devices: the languages to speak with
// Phonon, and where their files are.
type Offer struct {
	Phonon []Language `json:"phonon"`
}

// Allowed reports whether the server may offer the language: it is on, the
// language is chosen and has a checkpoint, and a non-commercial checkpoint
// has the operator's word.
func (s Settings) Allowed(language string) bool {
	model, ok := Models[language]

	return s.Enabled && ok && slices.Contains(s.Languages, language) && (!model.NonCommercial() || s.NonCommercial)
}

// Folder is where a language's files are on this server.
func (s Settings) Folder(storage, language string) string {
	dir := s.Dir
	if dir == "" {
		dir = filepath.Join(storage, "app", "speech")
	}

	return filepath.Join(dir, language)
}

// Offer lists the allowed languages whose files devices can fetch: from URL
// when it is set, else from this server once speech:download has fetched
// them, else from the Hub for a checkpoint that isn't gated. storage is the
// app's storage folder; local paths start with /speech.
func (s Settings) Offer(storage string) Offer {
	offer := Offer{Phonon: []Language{}}
	for _, language := range s.Languages {
		if !s.Allowed(language) || slices.ContainsFunc(offer.Phonon, func(l Language) bool { return l.Language == language }) {
			continue
		}
		model := Models[language]

		var at func(file string) string
		switch {
		case s.URL != "":
			at = func(file string) string { return pinned(strings.TrimRight(s.URL, "/")+"/"+language+"/"+file, model) }
		case downloaded(s.Folder(storage, language)):
			at = func(file string) string { return pinned("/speech/"+language+"/"+file, model) }
		case !model.Gated:
			at = func(file string) string { return strings.TrimRight(s.Hub, "/") + "/" + model.Source(file) }
		default:
			continue
		}

		files := ModelURLs{Config: at("config.json"), Tokenizer: at("tokenizer.json"), WeightsQ8: at("model.q8.gguf")}
		local := IsBundle(filepath.Join(s.Folder(storage, language), CoreMLFolder))
		switch {
		case s.URL != "" && (local || model.CoreML != nil):
			files.CoreML = strings.TrimRight(s.URL, "/") + "/" + language + "/" + CoreMLFolder + "/"
		case local:
			files.CoreML = "/speech/" + language + "/" + CoreMLFolder + "/"
		}

		offer.Phonon = append(offer.Phonon, Language{
			Language:   language,
			Model:      model.Repo,
			Revision:   model.Revision,
			License:    model.License,
			SampleRate: 24000,
			Files:      files,
			Voice:      VoiceURL{Name: model.Voice.Name, URL: at("voice.safetensors")},
		})
	}

	return offer
}

// Absolute turns the offer's local paths into full URLs, for the apps.
func (o Offer) Absolute(to func(path string) string) Offer {
	languages := make([]Language, len(o.Phonon))
	for i, l := range o.Phonon {
		fix := func(u string) string {
			if strings.HasPrefix(u, "/") {
				return to(u)
			}
			return u
		}
		l.Files = ModelURLs{Config: fix(l.Files.Config), Tokenizer: fix(l.Files.Tokenizer), WeightsQ8: fix(l.Files.WeightsQ8), CoreML: fix(l.Files.CoreML)}
		l.Voice.URL = fix(l.Voice.URL)
		languages[i] = l
	}

	return Offer{Phonon: languages}
}

// pinned adds the model's revision to a file's address, so browsers and the
// apps fetch it again when the checkpoint changes and cache it forever until
// then.
func pinned(address string, model Model) string {
	return address + "?rev=" + url.QueryEscape(Short(model.Revision))
}

// Short is the revision as file addresses carry it.
func Short(revision string) string {
	return revision[:min(12, len(revision))]
}

func downloaded(folder string) bool {
	for _, file := range Files {
		if info, err := os.Stat(filepath.Join(folder, file)); err != nil || info.Size() == 0 {
			return false
		}
	}

	return true
}
