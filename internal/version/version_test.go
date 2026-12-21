package version

import "testing"

func TestStringDefaultBuildIsPomiDev(t *testing.T) {
	if got := String(); got != "pomi dev" {
		t.Errorf("String() = %q, want %q", got, "pomi dev")
	}
}

func TestStringReleaseBuildHasCommitAndDate(t *testing.T) {
	oldV, oldC, oldD := Version, Commit, Date
	t.Cleanup(func() { Version, Commit, Date = oldV, oldC, oldD })
	Version, Commit, Date = "v0.1.0", "abc1234", "2026-12-21"

	want := "pomi v0.1.0 (abc1234, 2026-12-21)"
	if got := String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
