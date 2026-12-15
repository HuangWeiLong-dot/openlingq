package importers

import "testing"

func TestPickTrackFindsTheLanguageUnderYouTubesKeys(t *testing.T) {
	tracks := func(keys ...string) map[string][]track {
		m := map[string][]track{}
		for _, key := range keys {
			m[key] = []track{{Ext: "vtt", URL: key + ".vtt"}, {Ext: "json3", URL: key + ".json3"}}
		}
		return m
	}

	cases := []struct {
		tracks         map[string][]track
		language, want string
		suffix         string
	}{
		{tracks("en", "es", "es-419"), "es", "es.json3", ""},
		{tracks("en", "es-419"), "es", "es-419.json3", ""},
		{tracks("pt-BR", "pt-PT"), "pt", "pt-BR.json3", ""},
		{tracks("zh-CN", "zh-HK", "zh-Hans", "zh-TW"), "zh", "zh-Hans.json3", ""},
		{tracks("zh-TW", "zh-Hant"), "zh", "zh-Hant.json3", ""},
		{tracks("iw"), "he", "iw.json3", ""},
		{tracks("es", "es-orig", "es-US-orig"), "es", "es-orig.json3", "-orig"},
		{tracks("es", "fr", "fr-orig"), "es", "", "-orig"},
	}
	for _, c := range cases {
		got, _ := pickTrack(c.tracks, youtubeCodes(c.language), c.suffix)
		if got.URL != c.want {
			t.Errorf("pickTrack(%v, %q, %q) = %q, want %q", c.tracks, c.language, c.suffix, got.URL, c.want)
		}
	}
}

func TestPickTrackFallsBackToVTT(t *testing.T) {
	got, ok := pickTrack(map[string][]track{"es": {{Ext: "srv1", URL: "es.srv1"}, {Ext: "vtt", URL: "es.vtt"}}}, []string{"es"}, "")
	if !ok || got.URL != "es.vtt" {
		t.Errorf("got %+v", got)
	}
}
