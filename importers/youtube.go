package importers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/httpclient"
	"go.laravel.com/process"

	"app/reading"
	"app/services"
)

var ErrNoSubtitles = errors.New("this video has no subtitles in that language")

var youtubeID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

type Video struct {
	ID    string
	Title string
	Cues  []reading.Cue
}

type track struct {
	Ext string `json:"ext"`
	URL string `json:"url"`
}

// YouTubeID returns the video ID of a youtube.com or youtu.be link.
func YouTubeID(rawURL string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", false
	}

	var id string
	switch host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."); host {
	case "youtu.be":
		id = strings.Trim(u.Path, "/")
	case "youtube.com", "m.youtube.com", "music.youtube.com":
		id = u.Query().Get("v")
		if id == "" {
			parts := strings.Split(strings.Trim(u.Path, "/"), "/")
			if len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "embed" || parts[0] == "live") {
				id = parts[1]
			}
		}
	}

	return id, youtubeID.MatchString(id)
}

// FetchYouTube reads a video's title and its subtitles in the given language
// with yt-dlp, preferring subtitles a person wrote over automatic captions.
func FetchYouTube(ctx context.Context, id, language string) (Video, error) {
	res, err := process.EnsureSuccessful().Run(ctx, services.From(ctx).YTDLP,
		"--dump-single-json", "--skip-download", "--no-warnings", "--no-playlist",
		"https://www.youtube.com/watch?v="+id)
	if err != nil {
		return Video{}, fmt.Errorf("reading the video with yt-dlp: %w", err)
	}

	var info struct {
		ID                string             `json:"id"`
		Title             string             `json:"title"`
		Subtitles         map[string][]track `json:"subtitles"`
		AutomaticCaptions map[string][]track `json:"automatic_captions"`
	}
	if err := json.Unmarshal([]byte(res.Output), &info); err != nil {
		return Video{}, fmt.Errorf("reading yt-dlp's output: %w", err)
	}

	chosen, ok := pickTrack(info.Subtitles, language)
	if !ok {
		chosen, ok = pickTrack(info.AutomaticCaptions, language)
	}
	if !ok {
		return Video{}, ErrNoSubtitles
	}

	subtitles, err := httpclient.EnsureSuccessful().Header("User-Agent", UserAgent).Get(ctx, chosen.URL)
	if err != nil {
		return Video{}, fmt.Errorf("downloading subtitles: %w", err)
	}

	var cues []reading.Cue
	if chosen.Ext == "json3" {
		if cues, err = reading.ParseJSON3(subtitles.Body); err != nil {
			return Video{}, err
		}
	} else {
		cues = reading.ParseVTT(subtitles.Text())
	}
	if len(cues) == 0 {
		return Video{}, ErrNoSubtitles
	}

	return Video{ID: info.ID, Title: info.Title, Cues: reading.MergeCues(cues, 20000)}, nil
}

// pickTrack finds the subtitles for a language: an exact match, YouTube's
// untranslated captions ("es-orig"), or a regional variant ("es-419"), in
// json3 or else vtt format.
func pickTrack(tracks map[string][]track, language string) (track, bool) {
	keys := []string{language, language + "-orig"}
	for key := range tracks {
		if strings.HasPrefix(key, language+"-") && key != language+"-orig" {
			keys = append(keys, key)
		}
	}

	for _, ext := range []string{"json3", "vtt"} {
		for _, key := range keys {
			for _, t := range tracks[key] {
				if t.Ext == ext && t.URL != "" {
					return t, true
				}
			}
		}
	}

	return track{}, false
}
