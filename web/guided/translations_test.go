package guided_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"app/guided"
	"app/support/languages"
)

const frenchUnit = `
title: Un test
description: Un cours de test.
units:
  one:
    title: Un
    description: La première unité.
    lessons:
      l1:
        title: Bonjour
`

const spanishTranslation = `
title: Una prueba
description: Un curso de prueba.
units:
  one:
    title: Uno
    description: La primera unidad.
    lessons:
      l1:
        title: Hola
`

func translatedCourse(translations map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{
		"xx/course.yaml":    {Data: []byte(course)},
		"xx/units/one.yaml": {Data: []byte(goodUnit)},
	}
	for file, data := range translations {
		fsys["xx/i18n/"+file] = &fstest.MapFile{Data: []byte(data)}
	}

	return fsys
}

func problemsIn(problems []guided.Problem, warnings bool) string {
	var messages []string
	for _, p := range problems {
		if p.Warning == warnings {
			messages = append(messages, p.String())
		}
	}

	return strings.Join(messages, "\n")
}

func TestACourseWithItsTranslationsHasNoProblems(t *testing.T) {
	for _, p := range guided.ValidateCourse(translatedCourse(map[string]string{"fr.yaml": frenchUnit, "es.yaml": spanishTranslation}), "xx", languages.Codes()) {
		if !p.Warning || strings.Contains(p.File, "/i18n/") {
			t.Error(p)
		}
	}
}

func TestAMissingTranslationIsAWarning(t *testing.T) {
	problems := guided.ValidateCourse(translatedCourse(map[string]string{
		"fr.yaml": strings.Replace(frenchUnit, "        title: Bonjour\n", "        title: ''\n", 1),
	}), "xx", languages.Codes())

	if errs := problemsIn(problems, false); errs != "" {
		t.Errorf("errors:\n%s", errs)
	}
	warnings := problemsIn(problems, true)
	for _, want := range []string{
		"xx/i18n/es.yaml: warning: the course has no Spanish translation",
		"xx/i18n/fr.yaml: units.one.lessons.l1.title: warning: this has no French translation",
	} {
		if !strings.Contains(warnings, want) {
			t.Errorf("want %q in:\n%s", want, warnings)
		}
	}
}

func TestTheValidatorFindsMistakesInTranslations(t *testing.T) {
	cases := map[string]struct {
		file, from, to, want string
	}{
		"a unit the course doesn't have": {"fr.yaml", "  one:\n", "  two:\n", `units.two: error: the course has no unit "two"`},
		"a lesson the unit doesn't have": {"fr.yaml", "      l1:\n", "      l2:\n", `units.one.lessons.l2: error: the unit has no lesson "l2"`},
		"a tip for a lesson without one": {"fr.yaml", "title: Bonjour\n", "title: Bonjour\n        tip: Dites bonjour.\n", "the lesson has no tip to translate"},
		"a misspelled field":             {"fr.yaml", "    description: La", "    descripton: La", "field descripton not found"},
		"a blank translation":            {"fr.yaml", "title: Un test", "title: '  '", "title: error: the translation is blank"},
		"a locale with no interface":     {"de.yaml", "", "", `"de" is not an interface language`},
		"the course's own language":      {"en.yaml", "", "", "the course is written in en already"},
		"a file that isn't YAML":         {"fr.txt", "", "", "one <locale>.yaml file per interface language"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(frenchUnit, c.from) {
				t.Fatalf("the translation has no %q", c.from)
			}
			fsys := translatedCourse(map[string]string{"es.yaml": spanishTranslation, c.file: strings.Replace(frenchUnit, c.from, c.to, 1)})
			if errs := problemsIn(guided.ValidateCourse(fsys, "xx", languages.Codes()), false); !strings.Contains(errs, c.want) {
				t.Errorf("want an error with %q, got:\n%s", c.want, errs)
			}
		})
	}
}

func TestFrenchTypographyIsChecked(t *testing.T) {
	fsys := translatedCourse(map[string]string{
		"es.yaml": spanishTranslation,
		"fr.yaml": strings.Replace(frenchUnit, "description: Un cours de test.", `description: "Un cours : \"le test\"."`, 1),
	})
	warnings := problemsIn(guided.ValidateCourse(fsys, "xx", languages.Codes()), true)
	for _, want := range []string{`":" has a plain space`, "guillemets « »"} {
		if !strings.Contains(warnings, want) {
			t.Errorf("want %q in:\n%s", want, warnings)
		}
	}
}

func TestTextsComeInTheInterfaceLanguage(t *testing.T) {
	fsys := translatedCourse(map[string]string{"fr.yaml": frenchUnit})
	fsys["xx/course.yaml"] = &fstest.MapFile{Data: []byte(strings.Replace(course, "title: Test", "title: Spanish", 1))}
	c, err := guided.LoadCourse(fsys, "xx")
	if err != nil {
		t.Fatal(err)
	}
	unit, lesson := c.Units[0], c.Units[0].Lessons[0]
	lesson.Tip = "Say hello."

	if got := c.TextIn("fr"); got.Title != "Un test" || got.Description != "Un cours de test." {
		t.Errorf("French course = %+v", got)
	}
	if got := c.TextIn("es"); got.Title != "Español" || got.Description != "A test course." {
		t.Errorf("Spanish course, named after its language, untranslated = %+v", got)
	}
	if got := c.TextIn("en"); got.Title != "Spanish" {
		t.Errorf("English course = %+v", got)
	}
	if got := c.UnitTextIn(unit, "fr"); got.Title != "Un" || got.Description != "La première unité." {
		t.Errorf("French unit = %+v", got)
	}
	if got := c.LessonTextIn(unit, lesson, "fr"); got.Title != "Bonjour" || got.Tip != "Say hello." {
		t.Errorf("French lesson, with an untranslated tip = %+v", got)
	}
	if got := c.LessonTextIn(unit, lesson, "es"); got.Title != "Hello" {
		t.Errorf("Spanish lesson, untranslated = %+v", got)
	}
}

func TestATranslationIsPartOfTheContentHash(t *testing.T) {
	hash := func(translations map[string]string) string {
		t.Helper()
		c, err := guided.LoadCourse(translatedCourse(translations), "xx")
		if err != nil {
			t.Fatal(err)
		}

		return c.Hash
	}

	plain := hash(nil)
	french := hash(map[string]string{"fr.yaml": frenchUnit})
	changed := hash(map[string]string{"fr.yaml": strings.Replace(frenchUnit, "Bonjour", "Salut", 1)})
	if plain == french || french == changed {
		t.Errorf("hashes = %s, %s, %s: a translation must change the hash", plain, french, changed)
	}
}
