package deploy

// Auto-sync byte parity on a vl DELETION (2026-12-06, issue #133).
//
// Every scheduled run from 2026-11-28 refused with "byte parity failed — a
// non-carve-out file changed by vl v2026.11.25.1 differs" (later v2026.12.05.1),
// listing 17 files as "(staged=:<path>\nnone vl=<sha>:<path>\nnone)". All 17
// are files vl DELETED between the last synced tag (v2026.11.17.1) and the new
// one: absent from the staged tree AND absent from the vl tag, i.e. parity was
// exact. The compare still failed because a bare `git rev-parse X` prints the
// unresolved X on stdout before it exits non-zero, so the "missing" sentinel
// carried the (different) spelled-out argument on each side. `-q --verify`
// prints nothing on a miss, so both sides read "none".

import (
	"os/exec"
	"strings"
	"testing"
)

func TestAutoSyncParityUsesQuietVerify(t *testing.T) {
	s := repoFile(t, "deploy/vl-auto-sync.sh")
	for _, bad := range []string{
		`git rev-parse ":$f"`,
		`git rev-parse "$NEW_SHA_RESOLVED:$f"`,
		`git rev-parse "HEAD:$f"`,
	} {
		if strings.Contains(s, bad) {
			t.Errorf("vl-auto-sync.sh uses %q — a bare rev-parse echoes the path on a miss, so a vl deletion never reads as parity; use `git rev-parse -q --verify`", bad)
		}
	}
	for _, want := range []string{
		`git rev-parse -q --verify ":$f" 2>/dev/null || echo none`,
		`git rev-parse -q --verify "$NEW_SHA_RESOLVED:$f" 2>/dev/null || echo none`,
		`git rev-parse -q --verify "HEAD:$f" 2>/dev/null || echo none`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("vl-auto-sync.sh is missing %q", want)
		}
	}
}

// The git behaviour the fix rests on, asked of git itself rather than assumed.
func TestGitRevParseQuietVerifyPrintsNothingOnAMiss(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	bare, err := exec.Command("git", "-C", dir, "rev-parse", ":gone.go").Output()
	if err == nil {
		t.Fatal("bare rev-parse of a missing index path unexpectedly succeeded")
	}
	if strings.TrimSpace(string(bare)) == "" {
		t.Log("note: this git no longer echoes the argument on a miss (the trap is gone, the fix still holds)")
	}
	quiet, err := exec.Command("git", "-C", dir, "rev-parse", "-q", "--verify", ":gone.go").Output()
	if err == nil {
		t.Fatal("rev-parse -q --verify of a missing index path unexpectedly succeeded")
	}
	if got := strings.TrimSpace(string(quiet)); got != "" {
		t.Fatalf("rev-parse -q --verify printed %q on a miss; the parity sentinel would differ per side", got)
	}
}
