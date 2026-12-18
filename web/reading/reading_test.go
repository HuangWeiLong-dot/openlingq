package reading_test

import (
	"slices"
	"strings"
	"testing"

	"app/reading"
)

func TestSentencesSplitsAfterPunctuation(t *testing.T) {
	cases := map[string][]string{
		"Hola. ¿Qué tal? Muy bien!":  {"Hola.", "¿Qué tal?", "Muy bien!"},
		`He said "stop." Then left.`: {`He said "stop."`, "Then left."},
		"It costs 3.5 euros. Cheap.": {"It costs 3.5 euros.", "Cheap."},
		"今日は晴れです。明日は雨です。":            {"今日は晴れです。", "明日は雨です。"},
		"Wait... what?! No way":      {"Wait...", "what?!", "No way"},
		"「行こう！」と彼は言った。":              {"「行こう！」", "と彼は言った。"},
		"no punctuation at all":      {"no punctuation at all"},
	}

	for text, want := range cases {
		if got := reading.Sentences(text); !slices.Equal(got, want) {
			t.Errorf("Sentences(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestParagraphsDropsBlankLines(t *testing.T) {
	got := reading.Paragraphs("First  line.\r\n\r\n   \nSecond line.")
	if want := []string{"First line.", "Second line."}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNormalizeLowercasesAndTrimsPunctuation(t *testing.T) {
	cases := map[string]string{
		"¡Hola!":          "hola",
		"  Buenos   días": "buenos días",
		"«Straße»":        "straße",
		"l'homme":         "l'homme",
		"東京。":             "東京",
	}

	for in, want := range cases {
		if got := reading.Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeDropsCyrillicStressMarksOnly(t *testing.T) {
	cases := map[string]string{
		"Молоко́":    "молоко",
		"зна\u0300ю": "знаю",
		"бу́ду":      "буду",
		"cafe\u0301": "café",
		"está":       "está",
		"Ёлка":       "ёлка",
		"ї́жак":      "їжак",
	}

	for in, want := range cases {
		if got := reading.Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeDropsLatinMacrons(t *testing.T) {
	cases := map[string]string{
		"Rōma":                "roma",
		"puellā":              "puella",
		"Salvē, amīce!":       "salve, amice",
		"coti\u0304die\u0304": "cotidie",
		"Ēheu":                "eheu",
		"lūx":                 "lux",
		"ăn":                  "ăn",
		"ș":                   "ș",
	}

	for in, want := range cases {
		if got := reading.Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseHTMLKeepsBlocksAndSkipsChrome(t *testing.T) {
	doc, err := reading.ParseHTML(strings.NewReader(`<html><head><title>Page</title><style>p{}</style></head>
		<body><nav>Menu</nav><h1>El título</h1><p>Primer <b>párrafo</b>.</p>
		<div>Segundo<br>tercero</div><p><ruby>漢<rt>かん</rt></ruby>字</p><script>x()</script></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	if doc.Title != "El título" || doc.Heading != "El título" || doc.HeadTitle != "Page" {
		t.Errorf("title = %q, heading = %q, head title = %q", doc.Title, doc.Heading, doc.HeadTitle)
	}
	want := []string{"El título", "Primer párrafo.", "Segundo", "tercero", "漢字"}
	if !slices.Equal(doc.Paragraphs, want) {
		t.Errorf("paragraphs = %q, want %q", doc.Paragraphs, want)
	}
}

func TestParseJSON3(t *testing.T) {
	cues, err := reading.ParseJSON3([]byte(`{"events":[
		{"tStartMs":0,"dDurationMs":1500,"segs":[{"utf8":"Hola "},{"utf8":"mundo."}]},
		{"tStartMs":1500,"dDurationMs":10,"aAppend":1,"segs":[{"utf8":"\n"}]},
		{"tStartMs":2000,"dDurationMs":1000}
	]}`))
	if err != nil {
		t.Fatal(err)
	}

	if len(cues) != 1 || cues[0] != (reading.Cue{StartMs: 0, EndMs: 1500, Text: "Hola mundo."}) {
		t.Errorf("cues = %+v", cues)
	}
}

func TestParseVTTStripsTagsAndRollingDuplicates(t *testing.T) {
	cues := reading.ParseVTT(`WEBVTT

00:00:01.000 --> 00:00:02.500
<c>hello</c> there

00:00:02.500 --> 00:01:04.000 align:start
hello there
general Kenobi`)

	want := []reading.Cue{
		{StartMs: 1000, EndMs: 2500, Text: "hello there"},
		{StartMs: 2500, EndMs: 64000, Text: "general Kenobi"},
	}
	if !slices.Equal(cues, want) {
		t.Errorf("cues = %+v", cues)
	}
}

func TestMergeCuesJoinsPunctuatedSentences(t *testing.T) {
	cues := []reading.Cue{
		{0, 1000, "Esto es"},
		{1000, 2000, "una frase."},
		{2000, 3000, "Otra."},
	}

	got := reading.MergeCues(cues, 20000)
	want := []reading.Cue{{0, 2000, "Esto es una frase."}, {2000, 3000, "Otra."}}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}

	unpunctuated := []reading.Cue{{0, 1000, "so anyway"}, {1000, 2000, "we went home"}}
	if got := reading.MergeCues(unpunctuated, 20000); !slices.Equal(got, unpunctuated) {
		t.Errorf("unpunctuated cues changed: %+v", got)
	}
}

// Trimmed from YouTube's automatic Spanish captions: each line stays on screen
// while the next is spoken, an empty event adds a line break, and music is
// labelled.
func TestParseJSON3UntanglesAutomaticCaptions(t *testing.T) {
	cues, err := reading.ParseJSON3([]byte(`{"events":[
		{"tStartMs":0,"dDurationMs":478170,"id":1,"wpWinPosId":1,"wsWinStyleId":1},
		{"tStartMs":140910,"dDurationMs":5030,"wWinId":1,"segs":[{"utf8":"llevar","acAsrConf":240},{"utf8":" estos","tOffsetMs":360}]},
		{"tStartMs":143030,"dDurationMs":2910,"wWinId":1,"aAppend":1,"segs":[{"utf8":"\n"}]},
		{"tStartMs":143040,"dDurationMs":2900,"wWinId":1,"segs":[{"utf8":"muebles","acAsrConf":243},{"utf8":" antiguos","tOffsetMs":360}]},
		{"tStartMs":146900,"wWinId":1,"aAppend":1,"segs":[{"utf8":"\n"}]},
		{"tStartMs":146910,"dDurationMs":11719,"wWinId":1,"segs":[{"utf8":"[Música]"}]},
		{"tStartMs":155480,"dDurationMs":6539,"wWinId":1,"segs":[{"utf8":"el"},{"utf8":" brazo","tOffsetMs":330},{"utf8":" estaba","tOffsetMs":869}]}
	]}`))
	if err != nil {
		t.Fatal(err)
	}

	want := []reading.Cue{
		{StartMs: 140910, EndMs: 143040, Text: "llevar estos"},
		{StartMs: 143040, EndMs: 145940, Text: "muebles antiguos"},
		{StartMs: 155480, EndMs: 162019, Text: "el brazo estaba"},
	}
	if !slices.Equal(cues, want) {
		t.Errorf("cues = %+v", cues)
	}
}

func TestParseJSON3JoinsJapaneseLinesWithoutSpaces(t *testing.T) {
	cues, err := reading.ParseJSON3([]byte(`{"events":[
		{"tStartMs":20320,"dDurationMs":5920,"segs":[{"utf8":"休日は温泉行きますね。ここら辺の\n温泉。"}]},
		{"tStartMs":26240,"dDurationMs":2000,"segs":[{"utf8":"Easy Japanese\nです。"}]}
	]}`))
	if err != nil {
		t.Fatal(err)
	}

	if len(cues) != 2 || cues[0].Text != "休日は温泉行きますね。ここら辺の温泉。" || cues[1].Text != "Easy Japanese です。" {
		t.Errorf("cues = %+v", cues)
	}
}

func TestParseVTTDropsSoundLabels(t *testing.T) {
	cues := reading.ParseVTT(`WEBVTT

00:00:01.000 --> 00:00:02.000
[Music]

00:00:02.000 --> 00:00:04.000
♪ la la la ♪ [applause]`)

	if want := []reading.Cue{{StartMs: 2000, EndMs: 4000, Text: "la la la"}}; !slices.Equal(cues, want) {
		t.Errorf("cues = %+v", cues)
	}
}

func TestMergeCuesSplitsSentencesThatEndMidCue(t *testing.T) {
	cues := []reading.Cue{
		{0, 2000, "Esto es el"},
		{2000, 4000, "fin de la frase. Otra"},
		{4000, 5000, "más."},
	}

	got := reading.MergeCues(cues, 20000)
	want := []reading.Cue{{0, 3600, "Esto es el fin de la frase."}, {3600, 5000, "Otra más."}}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestMergeCuesJoinsJapaneseWithoutSpaces(t *testing.T) {
	got := reading.MergeCues([]reading.Cue{{0, 1000, "今日は"}, {1000, 2000, "晴れです。"}}, 20000)
	if want := []reading.Cue{{0, 2000, "今日は晴れです。"}}; !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestParseTTMLReadsClockAndTickTimes(t *testing.T) {
	cues, err := reading.ParseTTML([]byte(`<?xml version="1.0" encoding="utf-8"?>
<tt xmlns="http://www.w3.org/ns/ttml" xmlns:ttp="http://www.w3.org/ns/ttml#parameter" ttp:tickRate="10000000">
  <body><div>
    <p begin="00:00:01.500" end="00:00:03.000">Hola, <span>¿qué</span> tal?</p>
    <p begin="30000000t" dur="15000000t">Muy bien,<br/>gracias.</p>
    <p begin="5s" end="6s">[Música]</p>
  </div></body>
</tt>`))
	if err != nil {
		t.Fatal(err)
	}

	want := []reading.Cue{
		{StartMs: 1500, EndMs: 3000, Text: "Hola, ¿qué tal?"},
		{StartMs: 3000, EndMs: 4500, Text: "Muy bien, gracias."},
	}
	if !slices.Equal(cues, want) {
		t.Errorf("cues = %+v", cues)
	}
}
