package speech

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Manifest is a Core ML bundle's bundle.json, as far as the server reads it:
// every file of the bundle with its size and SHA-256. The apps download the
// files it lists, and check each one.
type Manifest struct {
	Built int64          `json:"built"`
	Files []ManifestFile `json:"files"`
}

type ManifestFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// ReadManifest reads the bundle.json of the bundle in dir.
func ReadManifest(dir string) (Manifest, error) {
	var manifest Manifest
	data, err := os.ReadFile(filepath.Join(dir, "bundle.json"))
	if err != nil {
		return manifest, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, fmt.Errorf("bundle.json: %w", err)
	}
	for _, file := range manifest.Files {
		if !localPath(file.Path) {
			return manifest, fmt.Errorf("bundle.json lists %q, outside the bundle", file.Path)
		}
	}

	return manifest, nil
}

// Lists reports whether the bundle serves the file at path: bundle.json, or
// a file it lists.
func (m Manifest) Lists(file string) bool {
	if file == "bundle.json" {
		return true
	}
	for _, f := range m.Files {
		if f.Path == file {
			return true
		}
	}

	return false
}

// IsBundle reports whether dir holds a whole Core ML bundle: a bundle.json,
// and every file it lists at its size.
func IsBundle(dir string) bool {
	manifest, err := ReadManifest(dir)
	if err != nil || len(manifest.Files) == 0 {
		return false
	}
	for _, file := range manifest.Files {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(file.Path)))
		if err != nil || info.Size() != file.Size {
			return false
		}
	}

	return true
}

// ErrChecksum means a downloaded file isn't the one expected.
var ErrChecksum = errors.New("the file doesn't match its SHA-256")

// DownloadCoreML fetches a published Core ML bundle from releases into the
// language's folder, unpacked in its coreml subfolder, unless that export is
// there already. The zip must match its SHA-256 and every file the bundle's
// manifest lists. The bundle replaces the old one only once it is whole.
func DownloadCoreML(ctx context.Context, releases string, export Export, folder string, report func(size int64)) error {
	target := filepath.Join(folder, CoreMLFolder)
	stamp := filepath.Join(folder, CoreMLFolder+".sha256")
	if done, err := os.ReadFile(stamp); err == nil && strings.TrimSpace(string(done)) == export.SHA256 && IsBundle(target) {
		return nil
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}

	archive := filepath.Join(folder, CoreMLFolder+".zip")
	if err := fetch(ctx, strings.TrimRight(releases, "/")+"/"+export.Asset, archive, "", report); err != nil {
		return err
	}
	defer os.Remove(archive)
	if sum, err := fileSHA256(archive); err != nil {
		return err
	} else if sum != export.SHA256 {
		return fmt.Errorf("%s: %w", export.Asset, ErrChecksum)
	}

	partial := target + ".partial"
	if err := os.RemoveAll(partial); err != nil {
		return err
	}
	if err := Unpack(archive, partial); err != nil {
		os.RemoveAll(partial)
		return err
	}
	if err := VerifyBundle(partial); err != nil {
		os.RemoveAll(partial)
		return err
	}
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if err := os.Rename(partial, target); err != nil {
		return err
	}

	return os.WriteFile(stamp, []byte(export.SHA256+"\n"), 0o644)
}

// VerifyBundle checks every file of the bundle in dir against its size and
// SHA-256.
func VerifyBundle(dir string) error {
	manifest, err := ReadManifest(dir)
	if err != nil {
		return err
	}
	if len(manifest.Files) == 0 {
		return errors.New("bundle.json lists no files")
	}
	for _, file := range manifest.Files {
		name := filepath.Join(dir, filepath.FromSlash(file.Path))
		info, err := os.Stat(name)
		if err != nil {
			return fmt.Errorf("%s: %w", file.Path, err)
		}
		sum, err := fileSHA256(name)
		if err != nil {
			return err
		}
		if info.Size() != file.Size || sum != file.SHA256 {
			return fmt.Errorf("%s: %w", file.Path, ErrChecksum)
		}
	}

	return nil
}

// Unpack writes the files of a zip into dir. A zip whose files all sit in one
// top folder (phonon-31m-en/bundle.json) loses that folder, so bundle.json
// lands in dir itself. Paths that would leave dir are refused.
func Unpack(archive, dir string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()

	prefix := commonFolder(reader.File)
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		name := strings.TrimPrefix(file.Name, prefix)
		if !localPath(name) {
			return fmt.Errorf("the zip holds %q, outside its folder", file.Name)
		}
		to := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := unpackFile(file, to); err != nil {
			return err
		}
	}

	return nil
}

func unpackFile(file *zip.File, to string) error {
	in, err := file.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}

	return out.Close()
}

// commonFolder is the one top folder every file of a zip is in ("name/"),
// or "".
func commonFolder(files []*zip.File) string {
	prefix := ""
	for _, file := range files {
		top, _, ok := strings.Cut(file.Name, "/")
		if !ok {
			return ""
		}
		if prefix == "" {
			prefix = top + "/"
		} else if prefix != top+"/" {
			return ""
		}
	}

	return prefix
}

// localPath reports whether a slash-separated path stays inside its folder.
func localPath(name string) bool {
	return name != "" && !strings.HasPrefix(name, "/") && !strings.Contains(name, "\\") &&
		path.Clean(name) == name && name != ".." && !strings.HasPrefix(name, "../")
}

func fileSHA256(name string) (string, error) {
	file, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}
