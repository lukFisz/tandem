package cli

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// headDiff is captureDiff against HEAD, which never fails.
func headDiff(t *testing.T, root, rel string) string {
	t.Helper()
	d, base, err := captureDiff(root, rel, "")
	if err != nil || base != "" {
		t.Fatalf("captureDiff(%s, HEAD) = base %q, err %v", rel, base, err)
	}
	return d
}

func TestCaptureDiff(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q")
	writeFile(t, dir, "a.txt", "one\ntwo\nthree\n")
	writeFile(t, dir, "clean.txt", "same\n")
	writeFile(t, dir, ".gitignore", "ignored.txt\n")
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-q", "-m", "init")

	if d := headDiff(t, dir, "a.txt"); d != "" {
		t.Fatalf("clean tracked file diff = %q", d)
	}
	writeFile(t, dir, "a.txt", "one\nTWO\nthree\nfour\n")
	d := headDiff(t, dir, "a.txt")
	for _, want := range []string{"@@ -1,3 +1,4 @@", " one\n", "-two\n", "+TWO\n", " three\n", "+four\n"} {
		if !strings.Contains(d, want) {
			t.Fatalf("diff lacks %q:\n%s", want, d)
		}
	}
	if d := headDiff(t, dir, "clean.txt"); d != "" {
		t.Fatalf("clean diff = %q", d)
	}

	writeFile(t, dir, "new.txt", "x\ny\n")
	d = headDiff(t, dir, "new.txt")
	if !strings.Contains(d, "@@ -0,0 +1,2 @@") || !strings.Contains(d, "+x\n+y\n") {
		t.Fatalf("untracked diff:\n%s", d)
	}
	gitRun(t, dir, "add", "new.txt")
	if d2 := headDiff(t, dir, "new.txt"); !strings.Contains(d2, "+x\n+y\n") {
		t.Fatalf("staged new file diff:\n%s", d2)
	}

	writeFile(t, dir, "ignored.txt", "z\n")
	if d := headDiff(t, dir, "ignored.txt"); d != "" {
		t.Fatalf("ignored file diff = %q", d)
	}
}

func TestCaptureDiffNoDiffCases(t *testing.T) {
	notRepo := t.TempDir()
	writeFile(t, notRepo, "f.txt", "a\n")
	if d := headDiff(t, notRepo, "f.txt"); d != "" {
		t.Fatalf("non-repo diff = %q", d)
	}
	noHead := t.TempDir()
	gitRun(t, noHead, "init", "-q")
	writeFile(t, noHead, "f.txt", "a\n")
	if d := headDiff(t, noHead, "f.txt"); d != "" {
		t.Fatalf("no-HEAD diff = %q", d)
	}
	t.Setenv("PATH", "")
	if d := headDiff(t, noHead, "f.txt"); d != "" {
		t.Fatalf("no-git diff = %q", d)
	}
}

func TestFileBlockCarriesDiff(t *testing.T) {
	startDaemon(t)
	cwd, _ := os.Getwd()
	gitRun(t, cwd, "init", "-q")
	writeFile(t, cwd, "m.txt", "a\nb\n")
	writeFile(t, cwd, "plain.txt", "p\n")
	gitRun(t, cwd, "add", ".")
	gitRun(t, cwd, "commit", "-q", "-m", "init")
	writeFile(t, cwd, "m.txt", "a\nB\n")
	writeFile(t, cwd, "u.txt", "n\n")
	newSession(t)
	must(t, "", "stage", "add", "S")
	must(t, "", "thread", "add", "T")
	must(t, "", "block", "add", "file", "--path", "m.txt")
	must(t, "", "block", "add", "file", "--path", "plain.txt")
	must(t, "", "block", "add", "file", "--path", "u.txt")

	var st struct {
		Blocks map[string]struct {
			DiffSha string `json:"diffSha"`
		}
	}
	if err := json.Unmarshal([]byte(must(t, "", "--json", "session", "show")), &st); err != nil {
		t.Fatal(err)
	}
	if st.Blocks["b_1"].DiffSha == "" || st.Blocks["b_2"].DiffSha != "" || st.Blocks["b_3"].DiffSha == "" {
		t.Fatalf("diff shas = %+v", st.Blocks)
	}
}

// branchRepo builds develop (base.txt v1, then v2 after the branch point) and a feature branch,
// checked out, that edits f.txt and adds b.txt in a commit, then leaves an uncommitted edit.
func branchRepo(t *testing.T, dir string) {
	t.Helper()
	gitRun(t, dir, "init", "-q", "-b", "develop")
	writeFile(t, dir, "f.txt", "one\ntwo\n")
	writeFile(t, dir, "base.txt", "v1\n")
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-q", "-m", "init")
	gitRun(t, dir, "checkout", "-q", "-b", "feature")
	writeFile(t, dir, "f.txt", "one\nTWO\n")
	writeFile(t, dir, "b.txt", "new\n")
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-q", "-m", "feature work")
	gitRun(t, dir, "checkout", "-q", "develop")
	writeFile(t, dir, "base.txt", "v2\n")
	gitRun(t, dir, "commit", "-q", "-am", "develop moves on")
	gitRun(t, dir, "checkout", "-q", "feature")
	writeFile(t, dir, "f.txt", "one\nTWO\nthree\n")
}

func TestCaptureDiffAgainstBranch(t *testing.T) {
	dir := t.TempDir()
	branchRepo(t, dir)

	if d := headDiff(t, dir, "f.txt"); strings.Contains(d, "-two\n") || !strings.Contains(d, "+three\n") {
		t.Fatalf("HEAD diff should hold only the uncommitted edit:\n%s", d)
	}
	d, base, err := captureDiff(dir, "f.txt", "develop")
	if err != nil || base != "develop" {
		t.Fatalf("base %q, err %v", base, err)
	}
	for _, want := range []string{"-two\n", "+TWO\n", "+three\n"} {
		if !strings.Contains(d, want) {
			t.Fatalf("branch diff lacks %q:\n%s", want, d)
		}
	}
	// Committed on the branch only: new relative to develop.
	if d, _, _ := captureDiff(dir, "b.txt", "develop"); !strings.Contains(d, "+new\n") {
		t.Fatalf("branch-added file diff:\n%s", d)
	}
	// Develop's own later commits are not the branch's changes: diffed from the merge-base.
	if d, _, _ := captureDiff(dir, "base.txt", "develop"); d != "" {
		t.Fatalf("file changed only on develop shows a diff:\n%s", d)
	}
	for _, head := range []string{"HEAD", " HEAD ", "@"} {
		if _, base, err := captureDiff(dir, "f.txt", head); err != nil || base != "" {
			t.Fatalf("%q: base %q, err %v", head, base, err)
		}
	}
	for _, bad := range []string{"nope", "--output=x"} {
		var ce *cliError
		if _, _, err := captureDiff(dir, "f.txt", bad); !errors.As(err, &ce) || ce.Code != "unknown_git_ref" {
			t.Fatalf("%q: err = %v", bad, err)
		}
	}
	var ce *cliError
	if _, _, err := captureDiff(t.TempDir(), "f.txt", "develop"); !errors.As(err, &ce) || ce.Code != "not_a_git_repo" {
		t.Fatalf("non-repo err = %v", err)
	}
}

func TestSessionDiffBase(t *testing.T) {
	startDaemon(t)
	cwd, _ := os.Getwd()
	branchRepo(t, cwd)

	if _, errOut, code := run(t, "", "session", "new", "Bad", "--base", "nope"); code == 0 || !strings.Contains(errOut, "unknown_git_ref") {
		t.Fatalf("session new --base nope: exit %d\n%s", code, errOut)
	}
	must(t, "", "session", "new", "Review feature", "--base", "develop")
	must(t, "", "stage", "add", "S")
	must(t, "", "thread", "add", "T")
	must(t, "", "block", "add", "file", "--path", "f.txt")                   // b_1: session base
	must(t, "", "block", "add", "file", "--path", "f.txt", "--base", "HEAD") // b_2: override to HEAD
	must(t, "", "block", "add", "file", "--path", "base.txt")                // b_3: clean vs merge-base
	must(t, `{"options":[{"title":"A","blocks":[{"type":"file","path":"f.txt"}]},`+
		`{"title":"B","blocks":[{"type":"file","path":"f.txt","diffBase":"HEAD"}]}]}`,
		"block", "add", "variants", "--input", "-") // b_4
	if _, errOut, code := run(t, "", "block", "add", "file", "--path", "f.txt", "--base", "nope"); code == 0 || !strings.Contains(errOut, "unknown_git_ref") {
		t.Fatalf("block add --base nope: exit %d\n%s", code, errOut)
	}

	type content struct {
		DiffSha  string `json:"diffSha"`
		DiffBase string `json:"diffBase"`
	}
	var st struct {
		Session struct {
			DiffBase string `json:"diffBase"`
		} `json:"session"`
		Blocks map[string]struct {
			content
			Variants struct {
				Options []struct {
					Blocks []content `json:"blocks"`
				} `json:"options"`
			} `json:"variants"`
		}
	}
	if err := json.Unmarshal([]byte(must(t, "", "--json", "session", "show")), &st); err != nil {
		t.Fatal(err)
	}
	if st.Session.DiffBase != "develop" {
		t.Fatalf("session diffBase = %q", st.Session.DiffBase)
	}
	b := st.Blocks
	if b["b_1"].DiffBase != "develop" || b["b_1"].DiffSha == "" || b["b_2"].DiffBase != "" || b["b_2"].DiffSha == "" ||
		b["b_2"].DiffSha == b["b_1"].DiffSha || b["b_3"].DiffSha != "" {
		t.Fatalf("blocks = %+v", b)
	}
	opts := b["b_4"].Variants.Options
	if len(opts) != 2 || opts[0].Blocks[0].DiffBase != "develop" || opts[1].Blocks[0].DiffBase != "" {
		t.Fatalf("variant blocks = %+v", opts)
	}
}
