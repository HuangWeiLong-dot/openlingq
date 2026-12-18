package guided_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"app/guided"
	"app/resources"
	"app/support/languages"
)

// Every course that ships must pass the validator without errors.
func TestTheShippedCoursesAreValid(t *testing.T) {
	problems := guided.Validate(resources.Courses, languages.Codes())
	for _, problem := range problems {
		if problem.Warning {
			t.Log(problem)
		} else {
			t.Error(problem)
		}
	}

	courses, err := guided.Load(resources.Courses)
	if err != nil {
		t.Fatal(err)
	}
	if len(courses) == 0 {
		t.Fatal("no courses ship")
	}
}

const course = `
id: xx
language: es
from: en
title: Test
description: A test course.
names: [Ana]
units: [one]
`

const goodUnit = `
id: one
title: One
description: The first unit.
words:
  - { text: hola, gloss: hello }
  - { text: buenos días, gloss: good morning }
  - { text: gracias, gloss: thank you }
  - { text: adiós, gloss: goodbye }
lessons:
  - id: l1
    title: Hello
    words: [hola, buenos días, gracias, adiós]
    exercises:
      - { id: e1, type: choose, prompt: Hola, choices: [Hello, Goodbye], answer: Hello }
      - { id: e2, type: translate, from: es, prompt: "Hola, Ana.", answers: ["[Hello|Hi], Ana."] }
      - { id: e3, type: build, from: en, prompt: "Hello, good morning.", answer: "Hola, buenos días.", distractors: [adiós] }
      - { id: e4, type: match, pairs: [[hola, hello], [gracias, thank you], [adiós, goodbye]] }
      - { id: e5, type: gap, text: "___, Ana.", translation: "Thank you, Ana.", answers: [Gracias] }
      - { id: e6, type: listen, mode: pick, text: Buenos días., translation: Good morning., choices: [Buenos días., Adiós.] }
      - { id: e7, type: speak, text: Gracias., translation: Thank you. }
reading:
  title: Hola
  text: Hola, Ana. Buenos días. Gracias. Adiós.
`

func validate(t *testing.T, unit string) []guided.Problem {
	t.Helper()
	fsys := fstest.MapFS{
		"xx/course.yaml":    {Data: []byte(course)},
		"xx/units/one.yaml": {Data: []byte(unit)},
	}

	return guided.ValidateCourse(fsys, "xx", languages.Codes())
}

func errorsIn(problems []guided.Problem) []string {
	var messages []string
	for _, p := range problems {
		if !p.Warning {
			messages = append(messages, p.Where+": "+p.Message)
		}
	}

	return messages
}

func TestAGoodUnitHasNoErrors(t *testing.T) {
	if errs := errorsIn(validate(t, goodUnit)); len(errs) > 0 {
		t.Errorf("errors:\n%s", strings.Join(errs, "\n"))
	}
}

func TestTheValidatorFindsMistakes(t *testing.T) {
	cases := map[string]struct{ from, to, want string }{
		"a word without a gloss": {
			"{ text: adiós, gloss: goodbye }", "{ text: adiós, gloss: '' }", `"adiós" has no gloss`,
		},
		"a word nobody glossed": {
			"prompt: Hola, choices", "prompt: Hola amigo, choices", `"amigo" has no glossary entry`,
		},
		"a duplicate id": {
			"{ id: e2, type: translate", "{ id: e1, type: translate", `the id "e1" is already used`,
		},
		"an answer that isn't a choice": {
			"choices: [Hello, Goodbye], answer: Hello", "choices: [Hi, Goodbye], answer: Hello", `the answer "Hello" is not one of the choices`,
		},
		"a type that doesn't exist": {
			"type: speak", "type: sing", `"sing" is not an exercise type`,
		},
		"a field the type ignores": {
			"type: speak, text", "type: speak, answer: x, text", "a speak exercise has no answer",
		},
		"a translation without answers": {
			`answers: ["[Hello|Hi], Ana."]`, "answers: []", "a translate exercise needs answers",
		},
		"an unbalanced alternative": {
			`answers: ["[Hello|Hi], Ana."]`, `answers: ["[Hello|Hi, Ana."]`, "has a [ without a ]",
		},
		"a build alternative with other words": {
			"distractors: [adiós] }", "answers: [Hola gracias], distractors: [adiós] }", `can't be built from the tiles`,
		},
		"a gap without its marker": {
			`text: "___, Ana."`, `text: "Gracias, Ana."`, "exactly one ___",
		},
		"a listen exercise without a mode": {
			"type: listen, mode: pick,", "type: listen,", "a listen exercise's mode",
		},
		"too few pairs": {
			"pairs: [[hola, hello], [gracias, thank you], [adiós, goodbye]]", "pairs: [[hola, hello], [gracias, thank you]]", "takes 3 to 6 pairs",
		},
		"a word no lesson teaches": {
			"words: [hola, buenos días, gracias, adiós]", "words: [hola, buenos días, gracias]", `no lesson of the unit teaches "adiós"`,
		},
		"a lemma without an entry": {
			"{ text: gracias, gloss: thank you }", "{ text: gracias, gloss: thank you, lemma: gracia }", `the lemma "gracia" of "gracias" has no glossary entry`,
		},
		"a reading with a new word": {
			"text: Hola, Ana. Buenos días.", "text: Hola, Ana. Buenas noches.", `"buenas" has no glossary entry`,
		},
		"a lesson that is too short": {
			"      - { id: e7, type: speak, text: Gracias., translation: Thank you. }\n", "", "a lesson needs at least 7 exercises",
		},
		"two right choices": {
			"choices: [Buenos días., Adiós.]", "choices: [Buenos días., ¡Buenos días!]", "is a choice twice",
		},
		"a field misspelled": {
			"translation: Good morning.,", "translaton: Good morning.,", "field translaton not found",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(goodUnit, c.from) {
				t.Fatalf("the unit has no %q", c.from)
			}
			errs := errorsIn(validate(t, strings.Replace(goodUnit, c.from, c.to, 1)))
			if !strings.Contains(strings.Join(errs, "\n"), c.want) {
				t.Errorf("want an error with %q, got:\n%s", c.want, strings.Join(errs, "\n"))
			}
		})
	}
}

func TestAWordUsedBeforeItsLessonIsAnError(t *testing.T) {
	unit := strings.Replace(goodUnit, "words: [hola, buenos días, gracias, adiós]", "words: [hola, buenos días, gracias]", 1)
	unit = strings.Replace(unit, "reading:", `  - id: l2
    title: Goodbye
    words: [adiós]
    exercises:
      - { id: f1, type: choose, prompt: Adiós, choices: [Hello, Goodbye], answer: Goodbye }
      - { id: f2, type: translate, from: es, prompt: Adiós, answers: [Goodbye] }
      - { id: f3, type: speak, text: Adiós., translation: Goodbye. }
      - { id: f4, type: listen, mode: type, text: Adiós., translation: Goodbye. }
      - { id: f5, type: choose, from: en, prompt: Goodbye, choices: [Adiós, Hola], answer: Adiós }
      - { id: f6, type: speak, text: Hola., translation: Hello. }
reading:`, 1)

	errs := strings.Join(errorsIn(validate(t, unit)), "\n")
	if !strings.Contains(errs, `"adiós" is used before a lesson teaches it`) {
		t.Errorf("errors:\n%s", errs)
	}
}
