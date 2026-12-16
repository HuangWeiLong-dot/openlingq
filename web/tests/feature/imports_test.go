package feature_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/processtest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func onlyLesson(t *testing.T, client *laraveltest.Client, user models.User) (models.Lesson, []string) {
	t.Helper()

	lesson, err := model.Query[models.Lesson]().WhereEq("user_id", user.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	sentences, err := model.Query[models.Sentence]().WhereEq("lesson_id", lesson.ID).OrderBy("position").Pluck[string](client.Context(), "text")
	if err != nil {
		t.Fatal(err)
	}

	return lesson, sentences
}

func TestImportingAnArticleQueuesItsDownload(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	queued := queuetest.New(client)

	client.ActingAs(&user).Post("/imports/articles", url.Values{"url": {"https://example.com/noticia"}, "language": {"es"}})

	lesson, _ := onlyLesson(t, client, user)
	if lesson.Status != models.LessonProcessing || lesson.Kind != models.ArticleLesson {
		t.Errorf("lesson = %+v", lesson)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.ImportArticle]) bool { return job.Job.Lesson.ID == lesson.ID })
}

func TestArticlesAreReadIntoSentences(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	httpclienttest.New(client).Respond("example.com/noticia", httpclienttest.Text(`<html><head><title>El tiempo | Diario</title></head><body>
		<nav><a href="/">Portada</a> <a href="/deportes">Deportes</a></nav>
		<article><h1>Llueve en Madrid</h1>
		<p>Hoy llueve mucho en Madrid. Los vecinos llevan paraguas por toda la ciudad, y los parques están vacíos.</p>
		<p>Mañana saldrá el sol, según los meteorólogos, que esperan temperaturas de hasta veinte grados en el centro.</p>
		<p>El fin de semana será tranquilo y seco en casi toda la península, con algo de viento en la costa norte.</p>
		</article><footer>© Diario</footer></body></html>`).WithHeader("Content-Type", "text/html"))

	client.ActingAs(&user).Post("/imports/articles", url.Values{"url": {"https://example.com/noticia"}, "language": {"es"}})

	lesson, sentences := onlyLesson(t, client, user)
	if lesson.Status != models.LessonReady {
		t.Fatalf("lesson = %+v (error %v)", lesson, lesson.Error)
	}
	if !strings.Contains(lesson.Title, "Llueve en Madrid") && !strings.Contains(lesson.Title, "El tiempo") {
		t.Errorf("title = %q", lesson.Title)
	}
	if len(sentences) < 4 || sentences[0] != "Hoy llueve mucho en Madrid." {
		t.Errorf("sentences = %q", sentences)
	}
	for _, s := range sentences {
		if strings.Contains(s, "Deportes") || strings.Contains(s, "©") {
			t.Errorf("kept page chrome: %q", s)
		}
	}
}

func TestAnArticleThatCantBeFetchedFailsWithTheReason(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	httpclienttest.New(client).Respond("*", httpclienttest.Status(503))

	client.ActingAs(&user).Post("/imports/articles", url.Values{"url": {"https://example.com/caido"}, "language": {"es"}})

	lesson, _ := onlyLesson(t, client, user)
	if lesson.Status != models.LessonFailed || lesson.Error == nil {
		t.Errorf("lesson = %+v", lesson)
	}
}

func TestArticleImportsRefusePrivateAddresses(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	for _, address := range []string{"http://localhost:8000/", "http://127.0.0.1/", "http://10.0.0.4/admin", "file:///etc/passwd", "notaurl"} {
		client.ActingAs(&user).Post("/imports/articles", url.Values{"url": {address}, "language": {"es"}}).AssertInvalid("url")
	}
	client.AssertDatabaseCount("lessons", 0)
}

func TestYouTubeVideosAreImportedWithTheirSubtitles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	info, _ := json.Marshal(map[string]any{
		"id":    "dQw4w9WgXcQ",
		"title": "Aprende español",
		"automatic_captions": map[string]any{
			"es-orig": []any{map[string]any{"ext": "json3", "url": "https://www.youtube.com/api/timedtext?lang=es&kind=asr&fmt=json3"}},
		},
		"subtitles": map[string]any{
			"en": []any{map[string]any{"ext": "vtt", "url": "https://www.youtube.com/api/timedtext?lang=en"}},
			"es": []any{
				map[string]any{"ext": "srv1", "url": "https://www.youtube.com/api/timedtext?lang=es&fmt=srv1"},
				map[string]any{"ext": "vtt", "url": "https://www.youtube.com/api/timedtext?lang=es&fmt=vtt"},
			},
		},
	})
	processes := processtest.New(client).Respond("yt-dlp *", processtest.Result{Output: string(info)}).PreventStrayProcesses()
	http := httpclienttest.New(client).Respond("lang=es&fmt=vtt", httpclienttest.Text("WEBVTT\n\n00:00:01.000 --> 00:00:03.000\nHola a todos.\n\n00:00:03.000 --> 00:00:05.500\nHoy aprendemos\n\n00:00:05.500 --> 00:00:07.000\nlos números."))

	client.ActingAs(&user).Post("/imports/videos", url.Values{"url": {"https://youtu.be/dQw4w9WgXcQ?t=10"}, "language": {"es"}})

	processes.AssertRanWhere(func(cmd *process.Command) bool {
		return cmd.Program == "yt-dlp" && cmd.Args[len(cmd.Args)-1] == "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
	})
	http.AssertSentCount(1)

	lesson, sentences := onlyLesson(t, client, user)
	if lesson.Status != models.LessonReady || lesson.Title != "Aprende español" || *lesson.YouTubeID != "dQw4w9WgXcQ" {
		t.Fatalf("lesson = %+v", lesson)
	}
	if want := []string{"Hola a todos.", "Hoy aprendemos los números."}; strings.Join(sentences, "|") != strings.Join(want, "|") {
		t.Errorf("sentences = %q", sentences)
	}

	timed, _ := model.Query[models.Sentence]().WhereEq("lesson_id", lesson.ID).OrderBy("position").Get(client.Context())
	if *timed[1].StartMs != 3000 || *timed[1].EndMs != 7000 {
		t.Errorf("second sentence runs %d-%d", *timed[1].StartMs, *timed[1].EndMs)
	}
}

func TestYouTubeImportsFallBackToAutomaticCaptions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	info, _ := json.Marshal(map[string]any{
		"id": "dQw4w9WgXcQ", "title": "Vlog",
		"automatic_captions": map[string]any{
			"es-orig": []any{map[string]any{"ext": "json3", "url": "https://www.youtube.com/api/timedtext?kind=asr"}},
		},
	})
	processtest.New(client).Respond("yt-dlp *", processtest.Result{Output: string(info)})
	httpclienttest.New(client).Respond("kind=asr", httpclienttest.Text(`{"events":[{"tStartMs":0,"dDurationMs":2000,"segs":[{"utf8":"bueno"},{"utf8":" vamos"}]},{"tStartMs":2000,"dDurationMs":1500,"segs":[{"utf8":"a empezar"}]}]}`))

	client.ActingAs(&user).Post("/imports/videos", url.Values{"url": {"https://www.youtube.com/watch?v=dQw4w9WgXcQ"}, "language": {"es"}})

	_, sentences := onlyLesson(t, client, user)
	if strings.Join(sentences, "|") != "bueno vamos|a empezar" {
		t.Errorf("sentences = %q", sentences)
	}
}

func TestVideosWithoutSubtitlesFail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	processtest.New(client).Respond("yt-dlp *", processtest.Result{Output: `{"id":"dQw4w9WgXcQ","title":"Silent","subtitles":{"en":[{"ext":"vtt","url":"https://x"}]}}`})

	client.ActingAs(&user).Post("/imports/videos", url.Values{"url": {"https://youtu.be/dQw4w9WgXcQ"}, "language": {"ja"}})

	lesson, _ := onlyLesson(t, client, user)
	if lesson.Status != models.LessonFailed || !strings.Contains(*lesson.Error, "no subtitles") {
		t.Errorf("lesson = %+v", lesson)
	}
}

func TestAutomaticCaptionsInAnotherLanguageThanTheVideosAreIgnored(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	processtest.New(client).Respond("yt-dlp *", processtest.Result{Output: `{"id":"dQw4w9WgXcQ","title":"Talk","language":"en",
		"automatic_captions":{"en-orig":[{"ext":"json3","url":"https://x"}],"es":[{"ext":"json3","url":"https://x"}],"es-orig":[{"ext":"json3","url":"https://x"}]}}`})
	http := httpclienttest.New(client)

	client.ActingAs(&user).Post("/imports/videos", url.Values{"url": {"https://youtu.be/dQw4w9WgXcQ"}, "language": {"es"}})

	http.AssertNothingSent()
	if lesson, _ := onlyLesson(t, client, user); lesson.Status != models.LessonFailed || !strings.Contains(*lesson.Error, "no subtitles") {
		t.Errorf("lesson = %+v", lesson)
	}
}

func TestVideoImportsExplainWhyYTDLPFailed(t *testing.T) {
	cases := map[string]string{
		"ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This video is private":                                                             "yt-dlp couldn't read the video: Video unavailable. This video is private",
		"ERROR: [youtube] dQw4w9WgXcQ: Sign in to confirm you’re not a bot. Use --cookies-from-browser or --cookies for the authentication.": "YouTube is asking this server to prove it isn't a bot",
	}
	for stderr, want := range cases {
		client := tests.New(t)
		user := client.Create(factories.User.State(factories.StudyingSpanish))
		processtest.New(client).Respond("yt-dlp *", processtest.Result{ExitCode: 1, ErrorOutput: "WARNING: something\n" + stderr + "\n"})

		client.ActingAs(&user).Post("/imports/videos", url.Values{"url": {"https://youtu.be/dQw4w9WgXcQ"}, "language": {"es"}})

		if lesson, _ := onlyLesson(t, client, user); lesson.Status != models.LessonFailed || !strings.HasPrefix(*lesson.Error, want) {
			t.Errorf("error = %q, want %q", *lesson.Error, want)
		}
	}
}

func TestVideosYouTubeHidesFromTheServerAreReadThroughScrapeCreators(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SCRAPECREATORS_API_KEY": "sc-test"}))
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	processtest.New(client).Respond("yt-dlp *", processtest.Result{ExitCode: 1, ErrorOutput: "ERROR: [youtube] dQw4w9WgXcQ: Sign in to confirm you’re not a bot.\n"})
	http := httpclienttest.New(client).
		Respond("api.scrapecreators.com/*", httpclienttest.JSON(map[string]any{"transcript": []any{
			map[string]any{"text": "¿Cómo estás?", "startMs": "1200", "endMs": "2750"},
			map[string]any{"text": "Buenos días.", "startMs": "0", "endMs": "1200"},
		}})).
		Respond("www.youtube.com/oembed*", httpclienttest.JSON(map[string]any{"title": "Charla"}))

	client.ActingAs(&user).Post("/imports/videos", url.Values{"url": {"https://youtu.be/dQw4w9WgXcQ"}, "language": {"es"}})

	http.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("x-api-key", "sc-test")
	})
	lesson, sentences := onlyLesson(t, client, user)
	if lesson.Status != models.LessonReady || lesson.Title != "Charla" {
		t.Fatalf("lesson = %+v", lesson)
	}
	if strings.Join(sentences, "|") != "Buenos días.|¿Cómo estás?" {
		t.Errorf("sentences = %q", sentences)
	}
}

func TestVideoImportsNeedAYouTubeLink(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Post("/imports/videos", url.Values{"url": {"https://vimeo.com/123"}, "language": {"es"}}).AssertInvalid("url")
}

// wav is one second of silence, 8 kHz mono.
var wav = func() []byte {
	samples := 8000
	var b bytes.Buffer
	le := func(v uint32, n int) {
		for i := range n {
			b.WriteByte(byte(v >> (8 * i)))
		}
	}
	b.WriteString("RIFF")
	le(uint32(36+samples), 4)
	b.WriteString("WAVEfmt ")
	le(16, 4)
	le(1, 2)
	le(1, 2)
	le(8000, 4)
	le(8000, 4)
	le(1, 2)
	le(8, 2)
	b.WriteString("data")
	le(uint32(samples), 4)
	b.Write(bytes.Repeat([]byte{128}, samples))

	return b.Bytes()
}()

func TestRecordingsTranscribedOnTheDeviceAreReadyAtOnce(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	q := queuetest.New(client)
	transcript := `[{"text":"Buenos","start":0,"end":0.4},{"text":"días.","start":0.4,"end":1.2},{"text":"¿Cómo","start":1.3,"end":1.8},{"text":"estás?","start":1.8,"end":2.75}]`

	client.ActingAs(&user).Upload("/imports/audio", url.Values{"title": {"Podcast 1"}, "language": {"es"}, "transcript": {transcript}}, webtest.File{
		Field: "audio", Name: "episode.wav", Content: wav,
	})

	q.AssertNothingPushed()
	lesson, sentences := onlyLesson(t, client, user)
	if lesson.Status != models.LessonReady || lesson.AudioPath == nil {
		t.Fatalf("lesson = %+v", lesson)
	}
	if strings.Join(sentences, "|") != "Buenos días.|¿Cómo estás?" {
		t.Errorf("sentences = %q", sentences)
	}
}

func TestATranscriptThatIsntJSONIsRefused(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Upload("/imports/audio", url.Values{"title": {"Podcast 1"}, "language": {"es"}, "transcript": {"nope"}}, webtest.File{
		Field: "audio", Name: "episode.wav", Content: wav,
	}).AssertInvalid("transcript")
}

func TestRecordingsAreTranscribedSentenceBySentence(t *testing.T) {
	client := tests.New(t,
		laraveltest.FakeDisk(),
		laraveltest.Env(map[string]string{"TRANSCRIPTION_API_KEY": "sk-test", "TRANSCRIPTION_URL": "https://stt.example.com/v1"}),
	)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	http := httpclienttest.New(client).Respond("stt.example.com/v1/audio/transcriptions", httpclienttest.JSON(map[string]any{
		"text": "Buenos días. ¿Cómo estás?",
		"segments": []any{
			map[string]any{"start": 0.0, "end": 1.2, "text": " Buenos días."},
			map[string]any{"start": 1.2, "end": 2.75, "text": " ¿Cómo estás?"},
		},
	}))

	client.ActingAs(&user).Upload("/imports/audio", url.Values{"title": {"Podcast 1"}, "language": {"es"}}, webtest.File{
		Field: "audio", Name: "episode.wav", Content: wav,
	})

	http.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Authorization", "Bearer sk-test")
	})

	lesson, sentences := onlyLesson(t, client, user)
	if lesson.Status != models.LessonReady || lesson.Title != "Podcast 1" || lesson.AudioPath == nil {
		t.Fatalf("lesson = %+v", lesson)
	}
	if strings.Join(sentences, "|") != "Buenos días.|¿Cómo estás?" {
		t.Errorf("sentences = %q", sentences)
	}
	client.Disk("local").AssertExists(*lesson.AudioPath)

	client.ActingAs(&user).Get(fmt.Sprintf("/lessons/%d/audio", lesson.ID)).AssertOK()
	stranger := client.Create(factories.User)
	client.ActingAs(&stranger).Get(fmt.Sprintf("/lessons/%d/audio", lesson.ID)).AssertNotFound()
}

func TestRecordingsFailClearlyWithoutATranscriptionService(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Upload("/imports/audio", url.Values{"title": {"Podcast"}, "language": {"es"}}, webtest.File{
		Field: "audio", Name: "episode.wav", Content: wav,
	}).AssertValid("audio")

	lesson, _ := onlyLesson(t, client, user)
	if lesson.Status != models.LessonFailed || !strings.Contains(*lesson.Error, "TRANSCRIPTION_API_KEY") {
		t.Errorf("lesson = %+v", lesson)
	}
}

func TestRecordingImportsRefuseOtherFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Upload("/imports/audio", url.Values{"title": {"x"}, "language": {"es"}}, webtest.FakeImage("audio", "photo.png", 10, 10)).
		AssertInvalid("audio")
}

func epub(t *testing.T, chapters map[string]string, order ...string) []byte {
	t.Helper()

	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	write := func(name, content string) {
		w, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(content))
	}

	write("mimetype", "application/epub+zip")
	write("META-INF/container.xml", `<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)

	var manifest, spine strings.Builder
	for i, name := range order {
		fmt.Fprintf(&manifest, `<item id="c%d" href="text/%s" media-type="application/xhtml+xml"/>`, i, name)
		fmt.Fprintf(&spine, `<itemref idref="c%d"/>`, i)
		write("OEBPS/text/"+name, chapters[name])
	}
	write("OEBPS/content.opf", `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>El principito</dc:title><dc:creator>Antoine de Saint-Exupéry</dc:creator></metadata><manifest>`+manifest.String()+`</manifest><spine>`+spine.String()+`</spine></package>`)

	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func TestBooksBecomeACourseWithAChapterPerLesson(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	book := epub(t, map[string]string{
		"cover.xhtml": `<html><body><img src="cover.jpg"/></body></html>`,
		"one.xhtml":   `<html><body><h2>Capítulo I</h2><p>Cuando yo tenía seis años vi una vez una lámina magnífica.</p></body></html>`,
		"two.xhtml":   `<html><body><h2>Capítulo II</h2><p>Viví así, solo. Nadie con quien hablar.</p></body></html>`,
	}, "cover.xhtml", "one.xhtml", "two.xhtml")

	res := client.ActingAs(&user).Upload("/imports/books", url.Values{"language": {"es"}}, webtest.File{Field: "book", Name: "principito.epub", Content: book})

	course, err := model.Query[models.Course]().WhereEq("user_id", user.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(fmt.Sprintf("/courses/%d", course.ID))
	if course.Title != "El principito" || *course.Author != "Antoine de Saint-Exupéry" {
		t.Errorf("course = %+v", course)
	}

	lessons, _ := model.Query[models.Lesson]().WhereEq("course_id", course.ID).OrderBy("position").Get(client.Context())
	if len(lessons) != 2 || lessons[0].Title != "Capítulo I" || lessons[1].Title != "Capítulo II" {
		t.Fatalf("lessons = %+v", lessons)
	}

	client.ActingAs(&user).Get(fmt.Sprintf("/lessons/%d", lessons[0].ID)).
		AssertProp("next.title", "Capítulo II").
		AssertProp("previous", nil)
}

func TestBookImportsRefuseFilesThatArentEPUBs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Upload("/imports/books", url.Values{"language": {"es"}}, webtest.File{Field: "book", Name: "book.epub", Content: []byte("not a zip")}).
		AssertInvalid("book")
	client.ActingAs(&user).Upload("/imports/books", url.Values{"language": {"es"}}, webtest.File{Field: "book", Name: "book.pdf", Content: []byte("%PDF")}).
		AssertInvalid("book")
	client.AssertDatabaseCount("courses", 0)
}
