package guided

import (
	"slices"
	"strings"
)

// Verdict is how an answer went.
type Verdict string

const (
	Correct Verdict = "correct"
	// NearMiss is accepted, with the right spelling shown: a typo, or a
	// missing accent.
	NearMiss Verdict = "near_miss"
	Wrong    Verdict = "wrong"
	// Skipped is a listening or speaking exercise the learner couldn't do
	// at the moment. It is not a mistake.
	Skipped Verdict = "skipped"
)

// Notes say why an answer was a near miss.
const (
	NoteTypo   = "typo"
	NoteAccent = "accent"
	NoteSpeech = "speech"
	NoteMatch  = "match"
)

// Accepted reports whether a verdict counts as a right answer.
func (v Verdict) Accepted() bool {
	return v == Correct || v == NearMiss
}

// Answer is what the learner gave: the text they typed, chose, built or said,
// or for a match exercise the pairs they made and how many wrong taps it took.
type Answer struct {
	Text     string
	Pairs    [][2]string
	Mistakes int
	Skipped  bool
}

// Result is the verdict on an answer, with the answer to show: the right one
// when the learner was wrong, or the right spelling of a near miss.
type Result struct {
	Verdict  Verdict `json:"verdict"`
	Expected string  `json:"expected"`
	Note     string  `json:"note"`
}

// Checker checks answers for one course. Known holds the course's own words,
// without accents, so a "typo" that spells another word of the course (hablo
// for habla) counts as wrong.
type Checker struct {
	Course Course
	Known  map[string]bool
}

func NewChecker(course Course) Checker {
	known := map[string]bool{}
	for _, unit := range course.Units {
		for _, word := range unit.Words {
			for _, w := range strings.Fields(Bare(Key(word.Text, course.Language), course.Language)) {
				known[w] = true
			}
		}
	}

	return Checker{Course: course, Known: known}
}

// loose is the form typos are looked for in: without accents, so a typo and a
// missing accent together are still a near miss. English has none to drop.
func (c Checker) loose(key, language string) string {
	if language == "en" {
		return key
	}

	return Bare(key, language)
}

// Check gives the verdict on an answer to an exercise.
func (c Checker) Check(e Exercise, answer Answer) Result {
	if answer.Skipped {
		if e.Type == Listen || e.Type == Speak {
			return Result{Verdict: Skipped, Expected: c.expected(e)}
		}

		return Result{Verdict: Wrong, Expected: c.expected(e)}
	}

	switch e.Type {
	case Match:
		return c.match(e, answer)
	case Choose:
		return c.pick(answer.Text, e.Answer, e.AnswerLanguage(c.Course))
	case Gap:
		if len(e.Choices) > 0 {
			return c.pick(answer.Text, Display(e.Answers[0]), c.Course.Language)
		}
	case Listen:
		if e.Mode == Pick {
			return c.pick(answer.Text, e.Text, c.Course.Language)
		}
	case Speak:
		return c.speech(answer.Text, e.Accepted())
	case Build:
		return c.text(answer.Text, e.Accepted(), e.AnswerLanguage(c.Course), false)
	}

	return c.text(answer.Text, e.Accepted(), e.AnswerLanguage(c.Course), true)
}

func (c Checker) expected(e Exercise) string {
	switch e.Type {
	case Match:
		return ""
	case Choose:
		return e.Answer
	}
	if accepted := e.Accepted(); len(accepted) > 0 {
		return accepted[0]
	}

	return ""
}

func (c Checker) pick(given, answer, language string) Result {
	if Key(given, language) == Key(answer, language) {
		return Result{Verdict: Correct, Expected: answer}
	}

	return Result{Verdict: Wrong, Expected: answer}
}

func (c Checker) match(e Exercise, answer Answer) Result {
	want := map[string]string{}
	for _, pair := range e.Pairs {
		want[Key(pair[0], c.Course.Language)] = Key(pair[1], c.Course.From)
	}

	matched := 0
	for _, pair := range answer.Pairs {
		if right, ok := want[Key(pair[0], c.Course.Language)]; ok && right == Key(pair[1], c.Course.From) {
			matched++
		}
	}
	if matched != len(e.Pairs) || len(answer.Pairs) != len(e.Pairs) {
		return Result{Verdict: Wrong}
	}
	if answer.Mistakes > 0 {
		return Result{Verdict: NearMiss, Note: NoteMatch}
	}

	return Result{Verdict: Correct}
}

// text compares a written answer with every accepted one: an exact match is
// correct, and one that differs only by accents, or by a small typo that
// spells no other word of the course, is a near miss.
func (c Checker) text(given string, accepted []string, language string, typos bool) Result {
	if len(accepted) == 0 {
		return Result{Verdict: Wrong}
	}

	givenKey := Key(given, language)
	for _, answer := range accepted {
		if givenKey == Key(answer, language) {
			return Result{Verdict: Correct, Expected: answer}
		}
	}

	if givenKey == "" {
		return Result{Verdict: Wrong, Expected: accepted[0]}
	}

	if language != "en" {
		for _, answer := range accepted {
			if Bare(givenKey, language) == Bare(Key(answer, language), language) {
				return Result{Verdict: NearMiss, Expected: answer, Note: NoteAccent}
			}
		}
	}

	if typos {
		for _, answer := range accepted {
			if c.typo(c.loose(givenKey, language), c.loose(Key(answer, language), language), language) {
				return Result{Verdict: NearMiss, Expected: answer, Note: NoteTypo}
			}
		}
	}

	return Result{Verdict: Wrong, Expected: closest(givenKey, accepted, language)}
}

// typo reports whether given is expected with a slip of the keyboard: one
// word (two in a long sentence) off by one letter, or one space too many or
// too few. Short words must be exact, and a slip that makes another word of
// the course is a real mistake.
func (c Checker) typo(given, expected, language string) bool {
	givenWords, expectedWords := strings.Fields(given), strings.Fields(expected)

	if len(givenWords) != len(expectedWords) {
		joined := strings.ReplaceAll(given, " ", "") == strings.ReplaceAll(expected, " ", "")

		return joined && abs(len(givenWords)-len(expectedWords)) == 1
	}

	allowed := 1
	if len(expectedWords) >= 6 {
		allowed = 2
	}

	slips := 0
	for i, word := range expectedWords {
		got := givenWords[i]
		if got == word {
			continue
		}
		slips++
		if slips > allowed {
			return false
		}

		size := len([]rune(word))
		limit := 1
		if size >= 8 {
			limit = 2
		}
		if size < 4 || distance(got, word) > limit {
			return false
		}
		if language == c.Course.Language && c.Known[got] {
			return false
		}
	}

	return slips > 0
}

// speech compares a transcript with the sentence to say. Transcription
// mishears now and then, so most words in order are enough.
func (c Checker) speech(transcript string, accepted []string) Result {
	language := c.Course.Language
	said := strings.Fields(Bare(Key(transcript, language), language))

	best, bestScore := "", 0.0
	for _, answer := range accepted {
		want := strings.Fields(Bare(Key(answer, language), language))
		if slices.Equal(said, want) {
			return Result{Verdict: Correct, Expected: answer}
		}
		if score := float64(commonInOrder(said, want)) / float64(max(len(want), len(said), 1)); score > bestScore {
			best, bestScore = answer, score
		}
	}

	if bestScore >= 0.75 {
		return Result{Verdict: NearMiss, Expected: best, Note: NoteSpeech}
	}

	return Result{Verdict: Wrong, Expected: accepted[0]}
}

func closest(given string, accepted []string, language string) string {
	best, bestDistance := accepted[0], -1
	for _, answer := range accepted {
		if d := distance(given, Key(answer, language)); bestDistance < 0 || d < bestDistance {
			best, bestDistance = answer, d
		}
	}

	return best
}

// distance is the Damerau-Levenshtein distance (with adjacent swaps) between
// two strings, counted in characters.
func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}

	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}

	return d[len(x)][len(y)]
}

// commonInOrder is the length of the longest common subsequence of words.
func commonInOrder(a, b []string) int {
	d := make([][]int, len(a)+1)
	for i := range d {
		d[i] = make([]int, len(b)+1)
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				d[i][j] = d[i-1][j-1] + 1
			} else {
				d[i][j] = max(d[i-1][j], d[i][j-1])
			}
		}
	}

	return d[len(a)][len(b)]
}

func abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}
