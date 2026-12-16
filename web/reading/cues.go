package reading

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Cue is a piece of text with its place in a recording.
type Cue struct {
	StartMs int64
	EndMs   int64
	Text    string
}

// ParseJSON3 reads YouTube's json3 subtitle format.
func ParseJSON3(data []byte) ([]Cue, error) {
	var file struct {
		Events []struct {
			StartMs    int64 `json:"tStartMs"`
			DurationMs int64 `json:"dDurationMs"`
			Segs       []struct {
				UTF8 string `json:"utf8"`
			} `json:"segs"`
		} `json:"events"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("reading json3 subtitles: %w", err)
	}

	// Sound labels stay until the cues are untangled, so the line before
	// "[Music]" ends when the music starts.
	var cues []Cue
	for _, event := range file.Events {
		var text strings.Builder
		for _, seg := range event.Segs {
			text.WriteString(seg.UTF8)
		}
		if t := collapseSpaces(text.String()); t != "" {
			cues = append(cues, Cue{StartMs: event.StartMs, EndMs: event.StartMs + event.DurationMs, Text: text.String()})
		}
	}

	var spoken []Cue
	for _, cue := range untangle(cues) {
		if cue.Text = joinLines(strings.Split(cue.Text, "\n")); cue.Text != "" {
			spoken = append(spoken, cue)
		}
	}

	return spoken, nil
}

var (
	vttTiming = regexp.MustCompile(`(\d+:)?(\d{2}):(\d{2})[.,](\d{3})\s+-->\s+(\d+:)?(\d{2}):(\d{2})[.,](\d{3})`)
	vttTag    = regexp.MustCompile(`<[^>]*>`)
	// soundLabel matches captions that describe sound rather than speech,
	// such as "[Música]", and music notes around lyrics.
	soundLabel = regexp.MustCompile(`\[[^\]]*\]|[♪♫]`)
)

// ParseVTT reads WebVTT or SRT subtitles. Auto-generated captions repeat the
// previous line at the start of each cue, so a line equal to the last one kept
// is dropped...
func ParseVTT(data string) []Cue {
	var cues []Cue
	var last string

	blocks := regexp.MustCompile(`\r?\n\s*\r?\n`).Split(strings.TrimSpace(data), -1)
	for _, block := range blocks {
		lines := strings.Split(block, "\n")
		for i, line := range lines {
			m := vttTiming.FindStringSubmatch(line)
			if m == nil {
				continue
			}

			var kept []string
			for _, text := range lines[i+1:] {
				text = clean(vttTag.ReplaceAllString(text, ""))
				if text == "" || text == last {
					continue
				}
				kept = append(kept, text)
				last = text
			}
			if len(kept) > 0 {
				cues = append(cues, Cue{
					StartMs: timestamp(m[1], m[2], m[3], m[4]),
					EndMs:   timestamp(m[5], m[6], m[7], m[8]),
					Text:    joinLines(kept),
				})
			}
			break
		}
	}

	return untangle(cues)
}

// MergeCues regroups cues into whole sentences when the subtitles are
// punctuated, so audio loops one sentence rather than one caption line. A cue
// holding several sentences is split, sharing its time among them by length.
// A merged cue never runs past maxMs.
func MergeCues(cues []Cue, maxMs int64) []Cue {
	if !punctuated(cues) {
		return cues
	}

	var merged []Cue
	open := false
	for _, cue := range cues {
		for _, piece := range splitCue(cue) {
			if n := len(merged); open && piece.EndMs-merged[n-1].StartMs <= maxMs {
				merged[n-1].Text = joinText(merged[n-1].Text, piece.Text)
				merged[n-1].EndMs = piece.EndMs
			} else {
				merged = append(merged, piece)
			}
			open = !endsSentence(piece.Text)
		}
	}

	return merged
}

func splitCue(cue Cue) []Cue {
	sentences := Sentences(cue.Text)
	if len(sentences) < 2 {
		return []Cue{cue}
	}

	total := int64(utf8.RuneCountInString(strings.Join(sentences, "")))
	pieces := make([]Cue, len(sentences))
	start, done := cue.StartMs, int64(0)
	for i, sentence := range sentences {
		done += int64(utf8.RuneCountInString(sentence))
		end := cue.StartMs + (cue.EndMs-cue.StartMs)*done/total
		pieces[i] = Cue{StartMs: start, EndMs: end, Text: sentence}
		start = end
	}

	return pieces
}

// untangle ends each cue by the time the next one starts. Automatic captions
// keep a line on screen while the next one is spoken, so their times overlap.
func untangle(cues []Cue) []Cue {
	for i := range len(cues) - 1 {
		if next := cues[i+1].StartMs; next > cues[i].StartMs && next < cues[i].EndMs {
			cues[i].EndMs = next
		}
	}

	return cues
}

func clean(line string) string {
	return collapseSpaces(soundLabel.ReplaceAllString(line, " "))
}

// joinLines joins a cue's lines, dropping sound labels.
func joinLines(lines []string) string {
	var text string
	for _, line := range lines {
		text = joinText(text, clean(line))
	}

	return text
}

// joinText joins two pieces of text with a space, except between the
// characters of languages written without spaces, such as Chinese and
// Japanese.
func joinText(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	last, _ := utf8.DecodeLastRuneInString(a)
	first, _ := utf8.DecodeRuneInString(b)
	if isSpaceless(last) && isSpaceless(first) {
		return a + b
	}

	return a + " " + b
}

func isSpaceless(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) || isWideTerminal(r) || strings.ContainsRune("、，：；ー「」『』（）", r)
}

// punctuated reports whether the cues mark where sentences end. Captions
// often break lines mid-sentence, so a cue counts when a sentence ends
// anywhere in it.
func punctuated(cues []Cue) bool {
	ends := 0
	for _, cue := range cues {
		if endsSentence(cue.Text) || len(Sentences(cue.Text)) > 1 {
			ends++
		}
	}

	return len(cues) > 0 && ends*5 >= len(cues)
}

func endsSentence(text string) bool {
	text = strings.TrimRightFunc(text, isClosing)
	if text == "" {
		return false
	}
	r := []rune(text)

	return isTerminal(r[len(r)-1])
}

func timestamp(h, m, s, ms string) int64 {
	hours, _ := strconv.ParseInt(strings.TrimSuffix(h, ":"), 10, 64)
	minutes, _ := strconv.ParseInt(m, 10, 64)
	seconds, _ := strconv.ParseInt(s, 10, 64)
	millis, _ := strconv.ParseInt(ms, 10, 64)

	return ((hours*60+minutes)*60+seconds)*1000 + millis
}

// Word is one word of a transcript made on the user's device, with its
// times in seconds, as speech-to-text models such as Voz give them.
type Word struct {
	Text  string  `json:"text"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// CuesFromWords groups a transcript's words into cues: a cue ends with a
// sentence, at a pause, or after a few seconds, so even an unpunctuated
// transcript reads as lines.
func CuesFromWords(words []Word) []Cue {
	const pauseMs, longestMs = 1200, 8000

	var cues []Cue
	for _, w := range words {
		text := strings.TrimSpace(w.Text)
		if text == "" {
			continue
		}
		start, end := int64(w.Start*1000), int64(w.End*1000)
		if n := len(cues); n > 0 {
			last := &cues[n-1]
			if !endsSentence(last.Text) && start-last.EndMs < pauseMs && end-last.StartMs < longestMs {
				last.Text = joinText(last.Text, text)
				last.EndMs = end
				continue
			}
		}
		cues = append(cues, Cue{StartMs: start, EndMs: end, Text: text})
	}

	return cues
}
