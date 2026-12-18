package guided

import (
	"math/rand/v2"
	"strings"
	"unicode"
)

// View is an exercise as the player shows it: the right answers stay on the
// server, choices and tiles come shuffled, and the words of the visible text
// in the course's language come with their glosses.
type View struct {
	ID             int64       `json:"id"`
	Key            string      `json:"key"`
	Type           string      `json:"type"`
	Prompt         string      `json:"prompt,omitempty"`
	PromptLanguage string      `json:"prompt_language"`
	AnswerLanguage string      `json:"answer_language"`
	Choices        []string    `json:"choices,omitempty"`
	Tiles          []string    `json:"tiles,omitempty"`
	Pairs          [][2]string `json:"pairs,omitempty"`
	Text           string      `json:"text,omitempty"`
	Translation    string      `json:"translation,omitempty"`
	Mode           string      `json:"mode,omitempty"`
	Words          []Gloss     `json:"words"`
}

// Gloss is a word of an exercise with its meaning. New marks the words the
// lesson teaches.
type Gloss struct {
	Text  string `json:"text"`
	Gloss string `json:"gloss"`
	New   bool   `json:"new"`
}

// NewView prepares an exercise for the player. seed fixes the order of its
// choices and tiles, so reloading the lesson shows the same ones.
func NewView(course Course, glossary map[string]Word, fresh map[string]bool, e Exercise, seed uint64) View {
	random := rand.New(rand.NewPCG(seed, 0x6f6c71))
	view := View{
		Key:            e.ID,
		Type:           e.Type,
		PromptLanguage: e.PromptLanguage(course),
		AnswerLanguage: e.AnswerLanguage(course),
		Translation:    e.Translation,
		Mode:           e.Mode,
		Words:          []Gloss{},
	}
	inTarget := view.PromptLanguage == course.Language

	switch e.Type {
	case Choose:
		view.Prompt = e.Prompt
		view.Choices = shuffled(random, e.Choices)
		if inTarget {
			view.Words = glosses(course, glossary, fresh, e.Prompt)
		}
	case Translate:
		view.Prompt = e.Prompt
		if inTarget {
			view.Words = glosses(course, glossary, fresh, e.Prompt)
		}
	case Build:
		view.Prompt = e.Prompt
		view.Tiles = shuffled(random, append(Tiles(Display(e.Answer)), e.Distractors...))
		if inTarget {
			view.Words = glosses(course, glossary, fresh, e.Prompt)
		}
	case Match:
		view.Pairs = e.Pairs
	case Gap:
		view.Text = e.Text
		view.Choices = shuffled(random, e.Choices)
		view.Words = glosses(course, glossary, fresh, strings.Replace(e.Text, GapMarker, " ", 1))
	case Listen:
		view.Text = e.Text
		view.Choices = shuffled(random, e.Choices)
	case Speak:
		view.Text = e.Text
		view.Words = glosses(course, glossary, fresh, e.Text)
	}

	return view
}

// Tiles splits a sentence into the word tiles to build it from, as written
// but without the punctuation around each word.
func Tiles(sentence string) []string {
	var tiles []string
	for _, field := range strings.Fields(sentence) {
		tile := strings.TrimFunc(field, func(r rune) bool {
			return unicode.IsPunct(r) && !isApostrophe(r) || unicode.IsSymbol(r)
		})
		if tile != "" {
			tiles = append(tiles, tile)
		}
	}

	return tiles
}

func shuffled(random *rand.Rand, items []string) []string {
	if len(items) == 0 {
		return nil
	}
	out := append([]string(nil), items...)
	random.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })

	return out
}

// glosses lists the glossary entries a text uses, phrases first, each once.
func glosses(course Course, glossary map[string]Word, fresh map[string]bool, text string) []Gloss {
	words := Words(text, course.Language)
	used := make([]bool, len(words))
	seen := map[string]bool{}
	out := []Gloss{}

	add := func(word Word) {
		key := Key(word.Text, course.Language)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, Gloss{Text: word.Text, Gloss: word.Gloss, New: fresh[key]})
	}

	for size := min(4, len(words)); size >= 1; size-- {
		for i := 0; i+size <= len(words); i++ {
			if anyUsed(used[i : i+size]) {
				continue
			}
			word, ok := glossary[Key(strings.Join(words[i:i+size], " "), course.Language)]
			if !ok {
				continue
			}
			for j := i; j < i+size; j++ {
				used[j] = true
			}
			add(word)
		}
	}

	return out
}

func anyUsed(flags []bool) bool {
	for _, f := range flags {
		if f {
			return true
		}
	}

	return false
}

// TestSize is how many exercises a unit test draws from the unit's lessons.
const TestSize = 12

// InTest reports whether a unit test may draw an exercise from a lesson:
// matching shows its answers, and speaking can't be done everywhere.
func InTest(e Exercise) bool {
	return e.Type != Match && e.Type != Speak
}

// DrawTest picks up to TestSize items spread evenly over the pools (one per
// lesson), in an order fixed by seed.
func DrawTest[T any](pools [][]T, seed uint64) []T {
	random := rand.New(rand.NewPCG(seed, 0x74657374))
	shuffledPools := make([][]T, len(pools))
	for i, pool := range pools {
		shuffledPools[i] = append([]T(nil), pool...)
		random.Shuffle(len(shuffledPools[i]), func(a, b int) {
			shuffledPools[i][a], shuffledPools[i][b] = shuffledPools[i][b], shuffledPools[i][a]
		})
	}

	var drawn []T
	for round := 0; len(drawn) < TestSize; round++ {
		added := false
		for _, pool := range shuffledPools {
			if round < len(pool) && len(drawn) < TestSize {
				drawn = append(drawn, pool[round])
				added = true
			}
		}
		if !added {
			break
		}
	}
	random.Shuffle(len(drawn), func(a, b int) { drawn[a], drawn[b] = drawn[b], drawn[a] })

	return drawn
}
