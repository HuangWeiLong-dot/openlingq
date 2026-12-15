package reading

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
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

	var cues []Cue
	for _, event := range file.Events {
		var text strings.Builder
		for _, seg := range event.Segs {
			text.WriteString(seg.UTF8)
		}
		if t := collapseSpaces(text.String()); t != "" {
			cues = append(cues, Cue{StartMs: event.StartMs, EndMs: event.StartMs + event.DurationMs, Text: t})
		}
	}

	return cues, nil
}

var (
	vttTiming = regexp.MustCompile(`(\d+:)?(\d{2}):(\d{2})[.,](\d{3})\s+-->\s+(\d+:)?(\d{2}):(\d{2})[.,](\d{3})`)
	vttTag    = regexp.MustCompile(`<[^>]*>`)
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
				text = collapseSpaces(vttTag.ReplaceAllString(text, ""))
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
					Text:    strings.Join(kept, " "),
				})
			}
			break
		}
	}

	return cues
}

// MergeCues joins cues into whole sentences when the subtitles are punctuated,
// so audio loops one sentence rather than one caption line. A merged cue never
// runs past maxMs.
func MergeCues(cues []Cue, maxMs int64) []Cue {
	if !punctuated(cues) {
		return cues
	}

	var merged []Cue
	for _, cue := range cues {
		if n := len(merged); n > 0 && !endsSentence(merged[n-1].Text) && cue.EndMs-merged[n-1].StartMs <= maxMs {
			merged[n-1].Text = merged[n-1].Text + " " + cue.Text
			merged[n-1].EndMs = cue.EndMs
			continue
		}
		merged = append(merged, cue)
	}

	return merged
}

func punctuated(cues []Cue) bool {
	ends := 0
	for _, cue := range cues {
		if endsSentence(cue.Text) {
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
