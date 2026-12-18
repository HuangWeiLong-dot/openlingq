package speech

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ErrGated means Hugging Face refused a file: the checkpoint's terms have not
// been accepted with the token's account, or no token was given.
var ErrGated = errors.New("hugging face refused the download")

// Download fetches a language's checkpoint and voice from the Hub into
// folder, one file at a time, skipping files already there. Each file is
// written beside its final name and renamed once whole, so a file that exists
// is complete. token is a Hugging Face access token, needed for gated
// checkpoints. report is told each file as it starts.
func Download(ctx context.Context, hub string, model Model, folder, token string, report func(file string, size int64)) error {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	for _, file := range Files {
		to := filepath.Join(folder, file)
		if info, err := os.Stat(to); err == nil && info.Size() > 0 {
			continue
		}
		if err := fetch(ctx, strings.TrimRight(hub, "/")+"/"+model.Source(file), to, token, func(size int64) { report(file, size) }); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}

	about, err := json.MarshalIndent(map[string]string{
		"model":    model.Repo,
		"revision": model.Revision,
		"license":  model.License,
		"voice":    model.Voice.Name + " (" + VoicesRepo + "/voices/" + model.Voice.ID + ".safetensors)",
	}, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(folder, "phonon.json"), append(about, '\n'), 0o644)
}

func fetch(ctx context.Context, from, to, token string, started func(size int64)) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, from, nil)
	if err != nil {
		return err
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	switch {
	case response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden:
		return ErrGated
	case response.StatusCode != http.StatusOK:
		return fmt.Errorf("%s answered %s", from, response.Status)
	}
	started(response.ContentLength)

	part := to + ".part"
	out, err := os.Create(part)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, response.Body); err != nil {
		out.Close()
		os.Remove(part)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(part)
		return err
	}

	return os.Rename(part, to)
}
