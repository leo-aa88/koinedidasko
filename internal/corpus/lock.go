// Package corpus is the one-time, offline import of the pinned source corpora
// (TDD §5). It never runs in the server: the server only reads the compiled
// content bundle. Every file is identified by URL + commit and verified by
// SHA-256 before a single token is counted.
package corpus

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Lock is content/sources.lock.json.
type Lock struct {
	MappingVersion int      `json:"mappingVersion"`
	Sources        []Source `json:"sources"`
}

// Source is one pinned upstream dataset.
type Source struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Edition         string `json:"edition"`
	Repository      string `json:"repository"`
	Revision        string `json:"revision"`
	RevisionDate    string `json:"revisionDate"`
	License         string `json:"license"`
	LicenseURL      string `json:"licenseUrl"`
	LicenseEvidence string `json:"licenseEvidence"`
	Attribution     string `json:"attribution"`
	InclusionPolicy string `json:"inclusionPolicy"`
	FieldsUsed      string `json:"fieldsUsed"`
	Modifications   string `json:"modifications"`
	Files           []File `json:"files"`
}

// File is one pinned file. Role is "counted", "excluded-variant" or
// "license"; Reason documents every exclusion.
type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
	Role   string `json:"role"`
	Book   string `json:"book,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// URL is the immutable raw URL of f at the pinned revision.
func (s Source) URL(f File) string {
	return "https://raw.githubusercontent.com/" + s.Repository[len("https://github.com/"):] + "/" + s.Revision + "/" + f.Path
}

// LoadLock reads and strictly decodes the lock file.
func LoadLock(path string) (*Lock, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var l Lock
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&l); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &l, nil
}

// Source returns the source with the given id.
func (l *Lock) Source(id string) (Source, error) {
	for _, s := range l.Sources {
		if s.ID == id {
			return s, nil
		}
	}
	return Source{}, fmt.Errorf("sources.lock.json has no source %q", id)
}

// CachePath is where f lives in the local, git-ignored corpus cache.
func CachePath(cacheDir string, s Source, f File) string {
	return filepath.Join(cacheDir, s.ID, filepath.FromSlash(f.Path))
}

// FileSHA256 hashes a file on disk.
func FileSHA256(path string) (string, int64, error) {
	fh, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer fh.Close()
	h := sha256.New()
	n, err := io.Copy(h, fh)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// Verify checks every pinned file in the cache against its checksum. It is
// the precondition of every import: a missing or altered file is an error,
// never a silently smaller corpus.
func (l *Lock) Verify(cacheDir string) error {
	for _, s := range l.Sources {
		for _, f := range s.Files {
			sum, n, err := FileSHA256(CachePath(cacheDir, s, f))
			if err != nil {
				return fmt.Errorf("%s: %s: %w (run `go run ./cmd/content fetch`)", s.ID, f.Path, err)
			}
			if sum != f.SHA256 || n != f.Bytes {
				return fmt.Errorf("%s: %s: checksum mismatch: have %s (%d bytes), lock pins %s (%d bytes)", s.ID, f.Path, sum, n, f.SHA256, f.Bytes)
			}
		}
	}
	return nil
}

// Fetch downloads every pinned file that is not already present and valid.
// With pin=true it records the checksum of files whose lock entry has none
// (used once, when a new revision is adopted) and returns the updated lock.
func (l *Lock) Fetch(cacheDir string, pin bool, logf func(string, ...any)) error {
	client := &http.Client{Timeout: 10 * time.Minute}
	for si := range l.Sources {
		s := l.Sources[si]
		for fi := range s.Files {
			f := &l.Sources[si].Files[fi]
			dst := CachePath(cacheDir, s, *f)
			if sum, n, err := FileSHA256(dst); err == nil && f.SHA256 != "" && sum == f.SHA256 && n == f.Bytes {
				continue
			}
			if sum, n, err := FileSHA256(dst); err == nil && f.SHA256 == "" && pin {
				f.SHA256, f.Bytes = sum, n // adopt an already-downloaded file
				continue
			}
			logf("fetch %s %s", s.ID, f.Path)
			if err := download(client, s.URL(*f), dst); err != nil {
				return fmt.Errorf("%s: %s: %w", s.ID, f.Path, err)
			}
			sum, n, err := FileSHA256(dst)
			if err != nil {
				return err
			}
			switch {
			case f.SHA256 == "" && pin:
				f.SHA256, f.Bytes = sum, n
			case sum != f.SHA256 || n != f.Bytes:
				return fmt.Errorf("%s: %s: downloaded file does not match the pinned checksum", s.ID, f.Path)
			}
		}
	}
	return nil
}

func download(client *http.Client, url, dst string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, resp.Body); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

// Save writes the lock back, indented, for a reviewable diff.
func (l *Lock) Save(path string) error {
	return WriteJSON(path, l)
}

// WriteJSON writes v as deterministic, indented JSON with a trailing newline.
func WriteJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
