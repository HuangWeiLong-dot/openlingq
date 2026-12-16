package importers

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/httpclient"
	"go.laravel.com/process"

	"app/reading"
	"app/services"
)

var ErrNoSubtitles = errors.New("this video has no subtitles in that language")

// ErrBotCheck means YouTube wants the server to sign in before it shares a
// video, which it asks of addresses it sees many requests from. yt-dlp then
// needs a YouTube account's cookies, given with --cookies in its config file.
var ErrBotCheck = errors.New("YouTube is asking this server to prove it isn't a bot. Try again later, or give yt-dlp a YouTube account's cookies")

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
		err = ytdlpError(err)
		if errors.Is(err, ErrBotCheck) && services.From(ctx).ScrapeCreatorsKey != "" {
			return fetchFromScrapeCreators(ctx, id, language)
		}

		return Video{}, err
	}

	var info struct {
		ID                string             `json:"id"`
		Title             string             `json:"title"`
		Language          string             `json:"language"`
		Subtitles         map[string][]track `json:"subtitles"`
		AutomaticCaptions map[string][]track `json:"automatic_captions"`
	}
	if err := json.Unmarshal([]byte(res.Output), &info); err != nil {
		return Video{}, fmt.Errorf("reading yt-dlp's output: %w", err)
	}

	codes := youtubeCodes(language)
	chosen, ok := pickTrack(info.Subtitles, codes, "")
	if !ok && spokenIn(info.Language, codes) {
		chosen, ok = pickTrack(info.AutomaticCaptions, codes, "-orig")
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

// ytdlpError keeps yt-dlp's own reason, such as "This video is unavailable",
// since the lesson shows it to the person who imported the video.
func ytdlpError(err error) error {
	var started *process.StartError
	if errors.As(err, &started) {
		return fmt.Errorf("yt-dlp isn't installed (set YTDLP_PATH to its location): %w", err)
	}

	var failed *process.ExitError
	if !errors.As(err, &failed) {
		return fmt.Errorf("reading the video with yt-dlp: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(failed.Result.ErrorOutput), "\n")
	for _, line := range slices.Backward(lines) {
		reason, ok := strings.CutPrefix(line, "ERROR: ")
		if !ok {
			continue
		}
		if strings.Contains(reason, "not a bot") {
			return ErrBotCheck
		}

		return fmt.Errorf("yt-dlp couldn't read the video: %s", ytdlpPrefix.ReplaceAllString(reason, ""))
	}

	return fmt.Errorf("reading the video with yt-dlp: %w", err)
}

// ytdlpPrefix matches the "[youtube] dQw4w9WgXcQ: " yt-dlp puts before errors.
var ytdlpPrefix = regexp.MustCompile(`^\[[^\]]+\] [A-Za-z0-9_-]+: `)

// youtubeCodes lists the codes YouTube files a language's subtitles under.
func youtubeCodes(language string) []string {
	if language == "he" {
		return []string{"he", "iw"}
	}

	return []string{language}
}

// spokenIn reports whether a video is spoken in the language, as far as
// YouTube knows. Automatic captions in other languages are machine
// translations, or captions of a dubbed audio track the player may not play.
func spokenIn(videoLanguage string, codes []string) bool {
	base, _, _ := strings.Cut(videoLanguage, "-")

	return base == "" || slices.Contains(codes, base)
}

// chineseScripts orders Chinese subtitles: simplified characters first.
var chineseScripts = []string{"zh-Hans", "zh-CN", "zh-SG", "zh-Hant", "zh-TW", "zh-HK"}

// pickTrack finds the subtitles for a language whose keys end in suffix: an
// exact match, or else a regional or named variant ("es-419", "zh-Hans",
// "pt-BR-orig"), in json3 or else vtt format.
func pickTrack(tracks map[string][]track, codes []string, suffix string) (track, bool) {
	var keys []string
	for key := range tracks {
		base, ok := strings.CutSuffix(key, suffix)
		if !ok {
			continue
		}
		for _, code := range codes {
			if base == code || strings.HasPrefix(base, code+"-") {
				keys = append(keys, key)
			}
		}
	}
	rank := func(key string) int {
		base := strings.TrimSuffix(key, suffix)
		if slices.Contains(codes, base) {
			return -1
		}
		if i := slices.Index(chineseScripts, base); i >= 0 {
			return i
		}

		return len(chineseScripts)
	}
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), strings.Compare(a, b))
	})

	for _, key := range keys {
		for _, ext := range []string{"json3", "vtt"} {
			for _, t := range tracks[key] {
				if t.Ext == ext && t.URL != "" {
					return t, true
				}
			}
		}
	}

	return track{}, false
}
