package importers

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"

	"go.laravel.com/httpclient"

	"app/reading"
	"app/services"
)

const (
	scrapeCreatorsURL = "https://api.scrapecreators.com/v1/youtube/video/transcript"
	youtubeOEmbedURL  = "https://www.youtube.com/oembed"
)

// fetchFromScrapeCreators reads a video's subtitles through ScrapeCreators,
// for when YouTube won't let this server read it.
func fetchFromScrapeCreators(ctx context.Context, id, language string) (Video, error) {
	watch := "https://www.youtube.com/watch?v=" + id
	res, err := httpclient.EnsureSuccessful().
		Header("x-api-key", services.From(ctx).ScrapeCreatorsKey).
		AcceptJSON().
		Get(ctx, scrapeCreatorsURL+"?"+url.Values{"url": {watch}, "language": {youtubeCodes(language)[0]}}.Encode())
	if err != nil {
		return Video{}, fmt.Errorf("reading the video through ScrapeCreators: %w", err)
	}

	body, err := res.JSON[struct {
		Transcript []struct {
			Text    string `json:"text"`
			StartMs string `json:"startMs"`
			EndMs   string `json:"endMs"`
		} `json:"transcript"`
	}]()
	if err != nil {
		return Video{}, fmt.Errorf("reading ScrapeCreators' answer: %w", err)
	}

	var cues []reading.Cue
	for _, line := range body.Transcript {
		start, _ := strconv.ParseInt(line.StartMs, 10, 64)
		end, _ := strconv.ParseInt(line.EndMs, 10, 64)
		if line.Text != "" {
			cues = append(cues, reading.Cue{StartMs: start, EndMs: end, Text: line.Text})
		}
	}
	if len(cues) == 0 {
		return Video{}, ErrNoSubtitles
	}
	// Its lines don't always come in order.
	slices.SortStableFunc(cues, func(a, b reading.Cue) int { return cmp.Compare(a.StartMs, b.StartMs) })

	return Video{ID: id, Title: youtubeTitle(ctx, watch), Cues: reading.MergeCues(cues, 20000)}, nil
}

// youtubeTitle asks YouTube's oEmbed endpoint, which has no bot check, for a
// video's title. Without one the lesson keeps its placeholder title.
func youtubeTitle(ctx context.Context, watch string) string {
	res, err := httpclient.EnsureSuccessful().AcceptJSON().
		Get(ctx, youtubeOEmbedURL+"?"+url.Values{"url": {watch}, "format": {"json"}}.Encode())
	if err != nil {
		return ""
	}
	body, err := res.JSON[struct {
		Title string `json:"title"`
	}]()
	if err != nil {
		return ""
	}

	return body.Title
}
