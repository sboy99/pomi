package sound

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestLibrary(t *testing.T) (lib *Library, override, cache string) {
	t.Helper()
	root := t.TempDir()
	override = filepath.Join(root, "override")
	cache = filepath.Join(root, "cache", "sounds")
	return NewLibrary(override, cache), override, cache
}

func TestEmbeddedAssetsArePresent(t *testing.T) {
	for _, s := range []Sound{Chime, Ping, Countdown, Paw} {
		data, err := assets.ReadFile(assetsDir + s.FileName())
		if err != nil || len(data) == 0 {
			t.Errorf("asset %s: len=%d err=%v", s, len(data), err)
		}
	}
}

func TestLibraryPathWritesEmbeddedWavToCache(t *testing.T) {
	lib, _, cache := newTestLibrary(t)

	path, err := lib.Path(Ping)
	if err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(cache, "ping.wav"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	embedded, _ := assets.ReadFile(assetsDir + "ping.wav")
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(embedded) {
		t.Errorf("cached file differs from embedded (err=%v)", err)
	}
	info, _ := os.Stat(cache)
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Errorf("cache dir mode = %o, want 700", perm)
	}
}

func TestLibraryPathPrefersRegularFileOverride(t *testing.T) {
	lib, override, _ := newTestLibrary(t)
	if err := os.MkdirAll(override, 0o700); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(override, "ping.wav")
	if err := os.WriteFile(custom, []byte("custom"), 0o600); err != nil {
		t.Fatal(err)
	}

	path, err := lib.Path(Ping)

	if err != nil || path != custom {
		t.Errorf("Path() = (%q, %v), want (%q, nil)", path, err, custom)
	}
}

func TestLibraryPathIgnoresDirectoryOverride(t *testing.T) {
	lib, override, cache := newTestLibrary(t)
	if err := os.MkdirAll(filepath.Join(override, "ping.wav"), 0o700); err != nil {
		t.Fatal(err)
	}

	path, err := lib.Path(Ping)

	if want := filepath.Join(cache, "ping.wav"); err != nil || path != want {
		t.Errorf("Path() = (%q, %v), want (%q, nil)", path, err, want)
	}
}

func TestLibraryPathRepairsTruncatedCache(t *testing.T) {
	lib, _, cache := newTestLibrary(t)
	if err := os.MkdirAll(cache, 0o700); err != nil {
		t.Fatal(err)
	}
	cached := filepath.Join(cache, "paw.wav")
	if err := os.WriteFile(cached, []byte("trunc"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := lib.Path(Paw); err != nil {
		t.Fatal(err)
	}

	embedded, _ := assets.ReadFile(assetsDir + "paw.wav")
	got, _ := os.ReadFile(cached)
	if string(got) != string(embedded) {
		t.Errorf("cache not repaired: len=%d, want %d", len(got), len(embedded))
	}
}

func TestLibraryPathReusesValidCache(t *testing.T) {
	lib, _, _ := newTestLibrary(t)
	path, err := lib.Path(Paw)
	if err != nil {
		t.Fatal(err)
	}
	old := os.FileMode(0o400)
	if err := os.Chmod(path, old); err != nil {
		t.Fatal(err)
	}

	if _, err := lib.Path(Paw); err != nil {
		t.Fatalf("second Path() on valid cache: %v", err)
	}

	info, _ := os.Stat(path)
	if info.Mode().Perm() != old {
		t.Errorf("valid cache file was rewritten")
	}
}

func TestLibraryPathRejectsInvalidSound(t *testing.T) {
	lib, _, _ := newTestLibrary(t)

	if path, err := lib.Path("../evil"); err == nil {
		t.Errorf("Path() = %q, want error", path)
	}
}

func TestDefaultLibraryResolvesDirectories(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))

	lib, err := DefaultLibrary()

	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".config", "pomi", "sounds"); lib.overrideDir != want {
		t.Errorf("overrideDir = %q, want %q", lib.overrideDir, want)
	}
	if lib.cacheDir == "" {
		t.Error("cacheDir empty")
	}
}

func TestLibraryPathReplacesSymlinkCacheEntryWithoutWritingThrough(t *testing.T) {
	cacheDir := t.TempDir()
	target := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(target, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(cacheDir, Ping.FileName())); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	path, err := NewLibrary(t.TempDir(), cacheDir).Path(Ping)
	if err != nil {
		t.Fatal(err)
	}

	if got, _ := os.ReadFile(target); string(got) != "keep" {
		t.Errorf("symlink target modified: %q", got)
	}
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		t.Errorf("cache entry not a regular file: %v, %v", info, err)
	}
}
