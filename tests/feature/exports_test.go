package feature_test

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersExportEverythingAsJSON(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lesson := client.Create(factories.Lesson.For("user", user), func(l *models.Lesson) { l.Title = "Mi lección" })
	model.InsertMany(client.Context(), []models.Sentence{{LessonID: lesson.ID, Text: "Hola."}})
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("hola"), factories.Status(models.Known)))
	client.Create(factories.Term.State(factories.Owner(client.Create(factories.User)), factories.Text("secreto")))

	res := client.ActingAs(&user).Get("/exports/json").AssertOK().AssertDownload("openlingq-" + client.Now().Format("2006-01-02") + ".json")

	var data struct {
		User    struct{ Email string }
		Terms   []struct{ Text, Status string }
		Lessons []struct {
			Title     string
			Sentences []struct{ Text string }
		}
	}
	if err := json.Unmarshal([]byte(res.Body), &data); err != nil {
		t.Fatal(err)
	}
	if data.User.Email != user.Email || len(data.Terms) != 1 || data.Terms[0].Text != "hola" {
		t.Errorf("export = %+v", data)
	}
	if len(data.Lessons) != 1 || data.Lessons[0].Sentences[0].Text != "Hola." {
		t.Errorf("lessons = %+v", data.Lessons)
	}
}

func TestUsersExportEverythingAsCSV(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("hola")), func(term *models.Term) { term.Meaning = new("hello, hi") })

	res := client.ActingAs(&user).Get("/exports/csv").AssertOK()

	archive, err := zip.NewReader(bytes.NewReader([]byte(res.Body)), int64(len(res.Body)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range archive.File {
		names = append(names, f.Name)
	}
	if strings.Join(names, ",") != "words.csv,lessons.csv,reviews.csv" {
		t.Errorf("files = %v", names)
	}

	file, _ := archive.Open("words.csv")
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1][1] != "hola" || rows[1][3] != "hello, hi" {
		t.Errorf("rows = %q", rows)
	}
}

func TestUsersExportTheirWordsToAnki(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("zorro")), func(term *models.Term) {
		term.Meaning = new("fox")
		term.Context = new("El <zorro> corre.")
	})
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("hola"), factories.Status(models.Known)))

	res := client.ActingAs(&user).Get("/exports/anki").AssertOK()

	body, _ := io.ReadAll(strings.NewReader(res.Body))
	want := "#separator:tab\n#html:true\n#notetype:Basic\n#deck:openlingq::es\n#tags column:3\n" +
		"zorro\tfox<br><br><i>El &lt;zorro&gt; corre.</i>\topenlingq es\n"
	if string(body) != want {
		t.Errorf("deck =\n%s\nwant\n%s", body, want)
	}
}

func TestUnknownExportFormatsAreNotFound(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Get("/exports/xml").AssertNotFound()
	client.Get("/exports/json").AssertRedirect("/login")
}
