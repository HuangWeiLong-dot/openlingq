package importers_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"app/importers"
	"app/tests"
)

// TestFetchYouTubeLive reads real videos with the installed yt-dlp. It needs
// the network, so it only runs with OPENLINGQ_LIVE_YOUTUBE=1.
func TestFetchYouTubeLive(t *testing.T) {
	if os.Getenv("OPENLINGQ_LIVE_YOUTUBE") == "" {
		t.Skip("set OPENLINGQ_LIVE_YOUTUBE=1 to read real YouTube videos")
	}

	videos := []struct {
		name, id, language string
		// contains is a piece of text the subtitles are known to have.
		contains string
	}{
		{"manual Spanish", "-Q5HjPa8iqk", "es", "Luna"},
		{"manual Latin American Spanish (es-419)", "zrFZbQc9xBs", "es", "economía"},
		{"manual Brazilian Portuguese (pt-BR)", "ZZEFReskU0Y", "pt", "inflação"},
		{"automatic Spanish", "SCS1dJ35lig", "es", "amigos"},
		{"automatic French", "Dvx6IAiDx_c", "fr", "Paris"},
		{"automatic Japanese", "wA6VBD5XEg8", "ja", "今日"},
		{"manual Chinese (zh-CN, zh-Hans)", "KAICBWsW8XM", "zh", "的"},
	}

	client := tests.New(t)
	for _, v := range videos {
		t.Run(v.name, func(t *testing.T) {
			video, err := importers.FetchYouTube(client.Context(), v.id, v.language)
			if err != nil {
				t.Fatal(err)
			}
			if video.Title == "" || len(video.Cues) < 5 {
				t.Fatalf("got %q with %d cues", video.Title, len(video.Cues))
			}

			var text strings.Builder
			for i, cue := range video.Cues {
				if cue.Text == "" || cue.EndMs <= cue.StartMs {
					t.Errorf("cue %d = %+v", i, cue)
				}
				if i > 0 && cue.StartMs < video.Cues[i-1].EndMs {
					t.Errorf("cue %d starts at %d, before cue %d ends at %d", i, cue.StartMs, i-1, video.Cues[i-1].EndMs)
				}
				if strings.HasPrefix(cue.Text, "[") && strings.HasSuffix(cue.Text, "]") {
					t.Errorf("cue %d is a sound label: %q", i, cue.Text)
				}
				text.WriteString(cue.Text + " ")
			}
			if !strings.Contains(text.String(), v.contains) {
				t.Errorf("subtitles lack %q", v.contains)
			}

			t.Logf("%s: %d cues", video.Title, len(video.Cues))
			for _, cue := range video.Cues[:min(8, len(video.Cues))] {
				t.Logf("  %6d-%6d %s", cue.StartMs, cue.EndMs, cue.Text)
			}
		})
	}

	t.Run("automatic captions translated from another language", func(t *testing.T) {
		if _, err := importers.FetchYouTube(client.Context(), "M6vUnUqgR0U", "es"); !errors.Is(err, importers.ErrNoSubtitles) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("unavailable video", func(t *testing.T) {
		_, err := importers.FetchYouTube(client.Context(), "aaaaaaaaaaa", "es")
		if err == nil || err.Error() != "yt-dlp couldn't read the video: This video is unavailable" {
			t.Errorf("err = %v", err)
		}
	})
}
