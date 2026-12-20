package sound

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	cacheDirMode  os.FileMode = 0o700
	cacheFileMode os.FileMode = 0o600
)

// Library turns a Sound into a file path a system player can open.
type Library struct {
	overrideDir string
	cacheDir    string
}

// NewLibrary returns a Library that prefers WAVs in overrideDir and otherwise
// serves the bundled sounds from cacheDir.
func NewLibrary(overrideDir, cacheDir string) *Library {
	return &Library{overrideDir: overrideDir, cacheDir: cacheDir}
}

// DefaultLibrary returns a Library using ~/.config/pomi/sounds for overrides
// and <user cache dir>/pomi/sounds for the cache.
func DefaultLibrary() (*Library, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home dir: %w", err)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("resolve cache dir: %w", err)
	}
	return NewLibrary(
		filepath.Join(home, ".config", "pomi", "sounds"),
		filepath.Join(cache, "pomi", "sounds"),
	), nil
}

// Path returns the file to play for s: a regular-file override if one exists,
// otherwise the cached bundled sound, which is written or repaired on demand.
func (l *Library) Path(s Sound) (string, error) {
	if !s.IsValid() {
		return "", fmt.Errorf("invalid sound %q", string(s))
	}
	override := filepath.Join(l.overrideDir, s.FileName())
	if info, err := os.Stat(override); err == nil && info.Mode().IsRegular() {
		return override, nil
	}
	return l.ensureCached(s)
}

func (l *Library) ensureCached(s Sound) (string, error) {
	data, err := assets.ReadFile(assetsDir + s.FileName())
	if err != nil {
		return "", fmt.Errorf("read embedded %s: %w", s, err)
	}
	path := filepath.Join(l.cacheDir, s.FileName())
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Size() == int64(len(data)) {
		return path, nil
	}
	if err := os.MkdirAll(l.cacheDir, cacheDirMode); err != nil {
		return "", fmt.Errorf("create cache dir: %w", err)
	}
	if err := os.WriteFile(path, data, cacheFileMode); err != nil {
		return "", fmt.Errorf("write cached %s: %w", s, err)
	}
	return path, nil
}
