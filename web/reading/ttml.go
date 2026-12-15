package reading

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// ParseTTML reads TTML (DFXP) subtitles, the format LingQ's YouTube importers
// download first: each <p> is a cue, and <br/> breaks its lines.
func ParseTTML(data []byte) ([]Cue, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = false

	tickRate := 10_000_000.0
	var cues []Cue
	var current *Cue
	var lines []string
	var line strings.Builder

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading ttml subtitles: %w", err)
		}

		switch t := token.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "tt":
				if rate, err := strconv.ParseFloat(attr(t, "tickRate"), 64); err == nil && rate > 0 {
					tickRate = rate
				}
			case "p":
				start, ok := ttmlTime(attr(t, "begin"), tickRate)
				if !ok {
					continue
				}
				end, ok := ttmlTime(attr(t, "end"), tickRate)
				if !ok {
					dur, _ := ttmlTime(attr(t, "dur"), tickRate)
					end = start + dur
				}
				current = &Cue{StartMs: start, EndMs: end}
				lines, line = nil, strings.Builder{}
			case "br":
				lines = append(lines, line.String())
				line.Reset()
			}
		case xml.CharData:
			if current != nil {
				line.Write(t)
			}
		case xml.EndElement:
			if t.Name.Local == "p" && current != nil {
				if text := joinLines(append(lines, line.String())); text != "" {
					current.Text = text
					cues = append(cues, *current)
				}
				current = nil
			}
		}
	}

	return untangle(cues), nil
}

func attr(element xml.StartElement, name string) string {
	for _, a := range element.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}

	return ""
}

// ttmlTime reads a clock time (00:01:02.500) or an offset (62.5s, 62500ms,
// 625000000t) in milliseconds.
func ttmlTime(value string, tickRate float64) (int64, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}

	if parts := strings.Split(value, ":"); len(parts) >= 3 {
		hours, err1 := strconv.ParseFloat(parts[0], 64)
		minutes, err2 := strconv.ParseFloat(parts[1], 64)
		seconds, err3 := strconv.ParseFloat(parts[2], 64)
		if err1 != nil || err2 != nil || err3 != nil {
			return 0, false
		}

		return int64(math.Round(((hours*60+minutes)*60 + seconds) * 1000)), true
	}

	units := map[string]float64{"ms": 1, "s": 1000, "m": 60_000, "h": 3_600_000, "t": 1000 / tickRate}
	for _, unit := range []string{"ms", "s", "m", "h", "t"} {
		if number, ok := strings.CutSuffix(value, unit); ok {
			n, err := strconv.ParseFloat(number, 64)
			if err != nil {
				return 0, false
			}

			return int64(math.Round(n * units[unit])), true
		}
	}

	return 0, false
}
