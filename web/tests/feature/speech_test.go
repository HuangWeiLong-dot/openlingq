package feature_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/speech"
	"app/tests"
)

// withSpeech configures Phonon with a folder of its own, so a test sees only
// the files it downloads.
func withSpeech(t *testing.T, env map[string]string) (*laraveltest.Client, string) {
	t.Helper()

	return withSpeechIn(t, t.TempDir(), env)
}

func withSpeechIn(t *testing.T, dir string, env map[string]string) (*laraveltest.Client, string) {
	t.Helper()

	settings := map[string]string{
		"PHONON_ENABLED":       "true",
		"PHONON_LANGUAGES":     "en",
		"PHONON_NONCOMMERCIAL": "false",
		"PHONON_DIR":           dir,
		"PHONON_URL":           "",
		"PHONON_HUB_URL":       "https://huggingface.co",
	}
	if _, ok := env["PHONON_RELEASES_URL"]; !ok {
		settings["PHONON_RELEASES_URL"] = fakeRelease(t).URL
	}
	for name, value := range env {
		settings[name] = value
	}

	return tests.New(t, laraveltest.Env(settings)), dir
}

// downloaded puts a language's files where speech:download would.
func downloaded(t *testing.T, dir, language string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(dir, language), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, file := range speech.Files {
		if err := os.WriteFile(filepath.Join(dir, language, file), []byte(language+" "+file), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheAppsSpeakEnglishWithPhononFromTheHubOutOfTheBox(t *testing.T) {
	client, _ := withSpeech(t, nil)

	en := speech.Models["en"]
	client.GetJSON("/api/v1/instance").
		AssertOK().
		AssertJSONCount("speech.phonon", 1).
		AssertJSONPath("speech.phonon.0.language", "en").
		AssertJSONPath("speech.phonon.0.model", "gradium/phonon-31m-en").
		AssertJSONPath("speech.phonon.0.license", "apache-2.0").
		AssertJSONPath("speech.phonon.0.sample_rate", 24000).
		AssertJSONPath("speech.phonon.0.files.weights_q8", "https://huggingface.co/gradium/phonon-31m-en/resolve/"+en.Revision+"/model.q8.gguf").
		AssertJSONPath("speech.phonon.0.voice.name", "Hadley").
		AssertJSONPath("speech.phonon.0.voice.url", "https://huggingface.co/gradium/phonon-voices/resolve/"+speech.VoicesRevision+"/voices/bXwrkHhURL1VFJdG.safetensors")
}

func TestNonCommercialCheckpointsNeedTheOperatorsWord(t *testing.T) {
	client, dir := withSpeech(t, map[string]string{"PHONON_LANGUAGES": "en,es,ru"})
	downloaded(t, dir, "es")

	client.GetJSON("/api/v1/instance").
		AssertOK().
		AssertJSONCount("speech.phonon", 1).
		AssertJSONPath("speech.phonon.0.language", "en")
}

func TestTheAppsDownloadNonCommercialCheckpointsFromTheServer(t *testing.T) {
	client, dir := withSpeech(t, map[string]string{"PHONON_LANGUAGES": "en, es, it, ru", "PHONON_NONCOMMERCIAL": "true"})
	downloaded(t, dir, "es")

	rev := speech.Short(speech.Models["es"].Revision)
	client.GetJSON("/api/v1/instance").
		AssertOK().
		// Italian isn't downloaded and is gated, and Russian has no checkpoint.
		AssertJSONCount("speech.phonon", 2).
		AssertJSONPath("speech.phonon.1.language", "es").
		AssertJSONPath("speech.phonon.1.license", "cc-by-nc-4.0").
		AssertJSONPath("speech.phonon.1.files.config", "http://example.com/speech/es/config.json?rev="+rev).
		AssertJSONPath("speech.phonon.1.files.tokenizer", "http://example.com/speech/es/tokenizer.json?rev="+rev).
		AssertJSONPath("speech.phonon.1.files.weights_q8", "http://example.com/speech/es/model.q8.gguf?rev="+rev).
		AssertJSONPath("speech.phonon.1.voice.name", "Nerea").
		AssertJSONPath("speech.phonon.1.voice.url", "http://example.com/speech/es/voice.safetensors?rev="+rev)
}

func TestPagesGetTheSpeechSettings(t *testing.T) {
	client, dir := withSpeech(t, map[string]string{"PHONON_LANGUAGES": "es", "PHONON_NONCOMMERCIAL": "true"})
	downloaded(t, dir, "es")
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Get("/guided").
		AssertOK().
		AssertProp("speech.phonon.0.language", "es").
		AssertProp("speech.phonon.0.files.weights_q8", "/speech/es/model.q8.gguf?rev="+speech.Short(speech.Models["es"].Revision))
}

func TestAServerCanServeTheModelsFromACDN(t *testing.T) {
	client, _ := withSpeech(t, map[string]string{"PHONON_LANGUAGES": "de", "PHONON_NONCOMMERCIAL": "true", "PHONON_URL": "https://cdn.example.com/phonon/"})

	client.GetJSON("/api/v1/instance").
		AssertOK().
		AssertJSONPath("speech.phonon.0.files.weights_q8", "https://cdn.example.com/phonon/de/model.q8.gguf?rev="+speech.Short(speech.Models["de"].Revision))
}

func TestAServerCanTurnPhononOff(t *testing.T) {
	client, _ := withSpeech(t, map[string]string{"PHONON_ENABLED": "false"})

	client.GetJSON("/api/v1/instance").AssertOK().AssertJSONCount("speech.phonon", 0)
}

func TestTheServerServesDownloadedModelFiles(t *testing.T) {
	client, dir := withSpeech(t, map[string]string{"PHONON_LANGUAGES": "es", "PHONON_NONCOMMERCIAL": "true"})
	downloaded(t, dir, "es")
	rev := speech.Short(speech.Models["es"].Revision)

	client.Get("/speech/es/model.q8.gguf?rev="+rev).
		AssertOK().
		AssertSee("es model.q8.gguf").
		AssertHeader("Cache-Control", "public, max-age=31536000, immutable").
		AssertHeader("Access-Control-Allow-Origin", "*")
	client.Get("/speech/es/config.json?rev=old").AssertOK().AssertHeader("Cache-Control", "no-cache")
	client.Get("/speech/es/phonon.json").AssertNotFound()
	client.Get("/speech/es/..%2F..%2F.env").AssertNotFound()
	client.Get("/speech/it/config.json").AssertNotFound()
}

func TestTheServerServesNoNonCommercialFilesWithoutTheOperatorsWord(t *testing.T) {
	client, dir := withSpeech(t, map[string]string{"PHONON_LANGUAGES": "es"})
	downloaded(t, dir, "es")

	client.Get("/speech/es/config.json").AssertNotFound()
}

// fakeHub answers like Hugging Face: gated repos need the token.
func fakeHub(t *testing.T) *httptest.Server {
	t.Helper()

	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "phonon-40m") && r.Header.Get("Authorization") != "Bearer hf_test" {
			http.Error(w, "Access to model is restricted.", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte("bytes of " + r.URL.Path))
	}))
	t.Cleanup(hub.Close)

	return hub
}

func TestTheDownloadCommandFetchesACheckpointAndItsVoice(t *testing.T) {
	hub := fakeHub(t)
	client, dir := withSpeech(t, map[string]string{"PHONON_HUB_URL": hub.URL, "PHONON_LANGUAGES": "it", "PHONON_NONCOMMERCIAL": "true"})

	client.CommandArgs([]string{"speech:download", "--token", "hf_test", "it"}).
		AssertSuccessful().
		AssertErrorOutputContains("CC BY-NC 4.0").
		AssertErrorOutputContains("it is in " + filepath.Join(dir, "it"))

	it := speech.Models["it"]
	weights, err := os.ReadFile(filepath.Join(dir, "it", "model.q8.gguf"))
	if err != nil || string(weights) != "bytes of /gradium/phonon-40m-it/resolve/"+it.Revision+"/model.q8.gguf" {
		t.Fatalf("model.q8.gguf = %q, %v", weights, err)
	}
	voice, err := os.ReadFile(filepath.Join(dir, "it", "voice.safetensors"))
	if err != nil || string(voice) != "bytes of /gradium/phonon-voices/resolve/"+speech.VoicesRevision+"/voices/"+it.Voice.ID+".safetensors" {
		t.Fatalf("voice.safetensors = %q, %v", voice, err)
	}
	if about, err := os.ReadFile(filepath.Join(dir, "it", "phonon.json")); err != nil || !strings.Contains(string(about), it.Revision) {
		t.Fatalf("phonon.json = %q, %v", about, err)
	}

	client.GetJSON("/api/v1/instance").AssertOK().AssertJSONPath("speech.phonon.0.language", "it")
}

func TestTheDownloadCommandExplainsGatedCheckpoints(t *testing.T) {
	hub := fakeHub(t)
	client, dir := withSpeech(t, map[string]string{"PHONON_HUB_URL": hub.URL})
	t.Setenv("HF_TOKEN", "")

	client.Command("speech:download de").
		AssertFailed().
		AssertErrorOutputContains("accept the model's terms").
		AssertErrorOutputContains("https://huggingface.co/gradium/phonon-40m-de")
	if _, err := os.Stat(filepath.Join(dir, "de", "config.json")); err == nil {
		t.Fatal("a refused download left a file behind")
	}
}

func TestTheDownloadCommandSaysWhatKeepsALanguageOff(t *testing.T) {
	hub := fakeHub(t)
	client, _ := withSpeech(t, map[string]string{"PHONON_HUB_URL": hub.URL})

	client.Command("speech:download en").AssertSuccessful().AssertErrorOutputMissing("PHONON_LANGUAGES")
	client.CommandArgs([]string{"speech:download", "--token", "hf_test", "es"}).
		AssertSuccessful().
		AssertErrorOutputContains("Add es to PHONON_LANGUAGES")
	client.Command("speech:download ru").AssertFailed().AssertErrorOutputContains(`no Phonon checkpoint for "ru"`)
}

// bundleFiles are the files of a small Core ML bundle, as export_coreml lays
// them out.
var bundleFiles = map[string]string{
	"flow.mlpackage/Manifest.json":                       `{"fileFormatVersion": "1.0.0"}`,
	"flow.mlpackage/Data/com.apple.CoreML/model.mlmodel": "model",
	"tokenizer.json":                  "{}",
	"voices/Hadley.safetensors":       "hadley",
	"voices/Old Mortlake.safetensors": "a voice with a space",
}

// bundleJSON is the bundle.json of bundleFiles.
func bundleJSON(t *testing.T, built int) []byte {
	t.Helper()

	var files []map[string]any
	for _, name := range slices.Sorted(maps.Keys(bundleFiles)) {
		content := bundleFiles[name]
		sum := sha256.Sum256([]byte(content))
		files = append(files, map[string]any{"path": name, "size": len(content), "sha256": hex.EncodeToString(sum[:])})
	}
	data, err := json.Marshal(map[string]any{"built": built, "languages": []string{"en"}, "files": files})
	if err != nil {
		t.Fatal(err)
	}

	return data
}

// writeBundle puts a Core ML bundle in a language's folder, as an operator's
// export would be.
func writeBundle(t *testing.T, dir, language string) {
	t.Helper()

	bundle := filepath.Join(dir, language, speech.CoreMLFolder)
	for name, content := range bundleFiles {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(bundle, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bundle, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bundle, "bundle.json"), bundleJSON(t, 1), 0o644); err != nil {
		t.Fatal(err)
	}
}

type release struct {
	*httptest.Server
	downloads *atomic.Int32
}

// fakeRelease publishes a zip of a Core ML bundle like xn-ptts's releases,
// and makes it the English checkpoint's for the test.
func fakeRelease(t *testing.T) release {
	t.Helper()

	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	add := func(name string, content []byte) {
		file, err := writer.Create("phonon-31m-en/" + name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = file.Write(content)
	}
	add("bundle.json", bundleJSON(t, 1797317237))
	for _, name := range slices.Sorted(maps.Keys(bundleFiles)) {
		add(name, []byte(bundleFiles[name]))
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(archive.Bytes())

	downloads := &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v9/phonon-31m-en-coreml.zip" {
			http.NotFound(w, r)
			return
		}
		downloads.Add(1)
		_, _ = w.Write(archive.Bytes())
	}))
	t.Cleanup(server.Close)

	en := speech.Models["en"]
	speech.Models["en"] = speech.Model{
		Repo: en.Repo, Revision: en.Revision, License: en.License, Voice: en.Voice,
		CoreML: &speech.Export{Asset: "v9/phonon-31m-en-coreml.zip", SHA256: hex.EncodeToString(sum[:])},
	}
	t.Cleanup(func() { speech.Models["en"] = en })

	return release{Server: server, downloads: downloads}
}

func TestEnglishPublishesACoreMLBundleForIOS(t *testing.T) {
	if export := speech.Models["en"].CoreML; export == nil || !strings.HasSuffix(export.Asset, "/phonon-31m-en-coreml.zip") || len(export.SHA256) != 64 {
		t.Fatalf("export = %+v", export)
	}
	for language, model := range speech.Models {
		if model.NonCommercial() && model.CoreML != nil {
			t.Errorf("%s: a CC BY-NC checkpoint must not be bundled", language)
		}
	}
}

func TestTheDownloadCommandFetchesTheCoreMLBundleForIOS(t *testing.T) {
	hub := fakeHub(t)
	releases := fakeRelease(t)
	client, dir := withSpeech(t, map[string]string{"PHONON_HUB_URL": hub.URL, "PHONON_RELEASES_URL": releases.URL})

	client.GetJSON("/api/v1/instance").AssertOK().AssertJSONMissingPath("speech.phonon.0.files.coreml")

	client.Command("speech:download en").
		AssertSuccessful().
		AssertErrorOutputContains("the Core ML bundle for iOS is in " + filepath.Join(dir, "en", "coreml"))
	if data, err := os.ReadFile(filepath.Join(dir, "en", "coreml", "voices", "Old Mortlake.safetensors")); err != nil || string(data) != "a voice with a space" {
		t.Fatalf("voice = %q, %v", data, err)
	}

	client.GetJSON("/api/v1/instance").
		AssertOK().
		AssertJSONPath("speech.phonon.0.files.coreml", "http://example.com/speech/en/coreml/").
		AssertJSONPath("speech.phonon.0.files.weights_q8", "http://example.com/speech/en/model.q8.gguf?rev="+speech.Short(speech.Models["en"].Revision))

	client.Get("/speech/en/coreml/bundle.json").AssertOK().AssertSee(`"built":1797317237`).AssertHeader("Cache-Control", "no-cache")
	client.Get("/speech/en/coreml/voices/Old%20Mortlake.safetensors").AssertOK().AssertSee("a voice with a space")
	client.Get("/speech/en/coreml/flow.mlpackage/Data/com.apple.CoreML/model.mlmodel").AssertOK().AssertSee("model")
	client.Get("/speech/en/coreml/phonon.json").AssertNotFound()
	client.Get("/speech/en/coreml/..%2Fconfig.json").AssertNotFound()
	client.Get("/speech/es/coreml/bundle.json").AssertNotFound()

	client.Command("speech:download en").AssertSuccessful()
	if n := releases.downloads.Load(); n != 1 {
		t.Errorf("the bundle was downloaded %d times", n)
	}
}

func TestTheDownloadCommandRefusesABundleThatDoesntMatchItsChecksum(t *testing.T) {
	hub := fakeHub(t)
	client, dir := withSpeech(t, map[string]string{"PHONON_HUB_URL": hub.URL})
	en := speech.Models["en"]
	export := *en.CoreML
	export.SHA256 = strings.Repeat("0", 64)
	en.CoreML = &export
	speech.Models["en"] = en

	client.Command("speech:download en").AssertFailed().AssertErrorOutputContains("doesn't match its SHA-256")
	if _, err := os.Stat(filepath.Join(dir, "en", "coreml")); err == nil {
		t.Fatal("a refused bundle was kept")
	}
	client.GetJSON("/api/v1/instance").AssertOK().AssertJSONMissingPath("speech.phonon.0.files.coreml")
}

func TestAnOperatorsCoreMLExportIsServedToIOS(t *testing.T) {
	hub := fakeHub(t)
	client, dir := withSpeech(t, map[string]string{"PHONON_HUB_URL": hub.URL, "PHONON_LANGUAGES": "es", "PHONON_NONCOMMERCIAL": "true"})
	downloaded(t, dir, "es")
	writeBundle(t, dir, "es")

	client.GetJSON("/api/v1/instance").AssertOK().AssertJSONPath("speech.phonon.0.files.coreml", "http://example.com/speech/es/coreml/")
	client.Get("/speech/es/coreml/tokenizer.json").AssertOK()
	client.CommandArgs([]string{"speech:download", "--token", "hf_test", "es"}).
		AssertSuccessful().
		AssertErrorOutputContains("the Core ML bundle in " + filepath.Join(dir, "es", "coreml") + " is whole")

	if err := os.WriteFile(filepath.Join(dir, "es", "coreml", "tokenizer.json"), []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	client.CommandArgs([]string{"speech:download", "--token", "hf_test", "es"}).AssertFailed().AssertErrorOutputContains("is broken")

	other, _ := withSpeechIn(t, t.TempDir(), map[string]string{"PHONON_HUB_URL": hub.URL})
	other.CommandArgs([]string{"speech:download", "--token", "hf_test", "de"}).
		AssertSuccessful().
		AssertErrorOutputContains("no Core ML bundle is published")
}

func TestACDNServesTheCoreMLBundleToo(t *testing.T) {
	client, _ := withSpeech(t, map[string]string{"PHONON_LANGUAGES": "en,de", "PHONON_NONCOMMERCIAL": "true", "PHONON_URL": "https://cdn.example.com/phonon/"})

	client.GetJSON("/api/v1/instance").
		AssertOK().
		AssertJSONPath("speech.phonon.0.files.coreml", "https://cdn.example.com/phonon/en/coreml/").
		AssertJSONMissingPath("speech.phonon.1.files.coreml")
}
