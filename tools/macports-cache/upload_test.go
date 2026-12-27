package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testToken = "0123456789abcdef0123456789abcdef"

func run(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}

type env struct {
	*cache
	h    http.Handler
	work string // upstream's working tree
}

func commit(t *testing.T, work, portfile string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(work, "Portfile"), []byte(portfile), 0644); err != nil {
		t.Fatal(err)
	}
	run(t, work, "git", "add", ".")
	run(t, work, "git", "commit", "-qm", "x")
}

func setup(t *testing.T) *env {
	t.Helper()
	root := t.TempDir()
	work, bare, dir := filepath.Join(root, "up"), filepath.Join(root, "clone"), filepath.Join(root, "cache")
	os.Mkdir(work, 0755)
	os.Mkdir(dir, 0755)
	run(t, work, "git", "init", "-q", "-b", "master")
	commit(t, work, "version 1\n")
	commit(t, work, "version 2\n")
	// A PR branch upstream never merged must not count.
	run(t, work, "git", "checkout", "-q", "-b", "pr")
	commit(t, work, "unmerged\n")
	run(t, work, "git", "checkout", "-q", "master")
	run(t, root, "git", "clone", "-q", "--bare", "--single-branch", "--branch", "master", "--no-tags", "file://"+work, bare)

	key, _, err := ensureKey(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	sk, err := ensureSignifyKey(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	c := &cache{dir: dir, key: key, signify: sk, recipes: &recipeChecker{repo: bare}}
	return &env{c, &uploader{c: c, token: testToken}, work}
}

func archive(t *testing.T, portfile string) []byte {
	t.Helper()
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "+CONTENTS"), []byte("x"), 0644)
	args := []string{"-cjf", "../a.tbz2", "./+CONTENTS"}
	if portfile != "" {
		os.WriteFile(filepath.Join(d, "+PORTFILE"), []byte(portfile), 0644)
		args = append(args, "./+PORTFILE")
	}
	run(t, d, "tar", args...)
	b, err := os.ReadFile(filepath.Join(d, "../a.tbz2"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (e *env) put(path string, body []byte, edit func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest("PUT", "/x", bytes.NewReader(body))
	r.URL.Path = path
	r.Header.Set("Authorization", "Bearer "+testToken)
	r.Header.Set("X-Checksum-Sha256", fmt.Sprintf("%x", sha256.Sum256(body)))
	if edit != nil {
		edit(r)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w
}

func (e *env) files(t *testing.T) string {
	t.Helper()
	var out []string
	filepath.Walk(e.dir, func(p string, i os.FileInfo, err error) error {
		if rel, _ := filepath.Rel(e.dir, p); rel != "." && rel != "pubkey.pem" && rel != signifyPubName {
			out = append(out, rel)
		}
		return nil
	})
	return strings.Join(out, " ")
}

func TestUploadThenSign(t *testing.T) {
	e := setup(t)
	const p = "/foo/foo-1.0_0+a.darwin_21.x86_64.tbz2"
	for _, recipe := range []string{"version 1\n", "version 2\n"} { // old revisions count
		body := archive(t, recipe)
		if w := e.put(p, body, nil); w.Code != 201 {
			t.Fatalf("got %d %s", w.Code, w.Body)
		}
		got, _ := os.ReadFile(e.dir + p)
		if !bytes.Equal(got, body) {
			t.Fatal("stored archive differs")
		}
	}
	if i, _ := os.Stat(e.dir + p); i.Mode().Perm() != 0644 {
		t.Fatalf("mode %v", i.Mode())
	}
	e.signAll()
	if got, want := e.files(t), "foo foo"+p[4:]+" foo"+p[4:]+".rmd160 foo"+p[4:]+".sig"; got != want {
		t.Fatalf("files:\n%s\nwant\n%s", got, want)
	}
}

func TestUploadRejected(t *testing.T) {
	e := setup(t)
	good := archive(t, "version 1\n")
	const p = "/foo/foo-1.tbz2"
	hdr := func(k, v string) func(*http.Request) { return func(r *http.Request) { r.Header.Set(k, v) } }
	for name, c := range map[string]struct {
		path string
		body []byte
		edit func(*http.Request)
		want int
	}{
		"local recipe":   {p, archive(t, "local change\n"), nil, 422},
		"unmerged PR":    {p, archive(t, "unmerged\n"), nil, 422},
		"no recipe":      {p, archive(t, ""), nil, 422},
		"not an archive": {p, []byte("hello"), nil, 422},
		"bad token":      {p, good, hdr("Authorization", "Bearer nope"), 401},
		"bare token":     {p, good, hdr("Authorization", testToken), 401},
		"bad sum":        {p, good, hdr("X-Checksum-Sha256", strings.Repeat("0", 64)), 400},
		"no sum":         {p, good, hdr("X-Checksum-Sha256", ""), 400},
		"short body":     {p, good, func(r *http.Request) { r.ContentLength++ }, 400},
		"no length":      {p, good, func(r *http.Request) { r.ContentLength = -1 }, 411},
		"GET":            {p, nil, func(r *http.Request) { r.Method = "GET" }, 405},
		"DELETE":         {p, nil, func(r *http.Request) { r.Method = "DELETE" }, 405},
		"traversal":      {"/../foo-1.tbz2", good, nil, 400},
		"dot name":       {"/foo/.foo-1.tbz2", good, nil, 400},
		"root":           {"/pubkey.pem", good, nil, 400},
		"signature":      {p + ".sig", good, nil, 400},
		"other port":     {"/foo/bar-1.tbz2", good, nil, 400},
		"deep":           {"/foo/x/foo-1.tbz2", good, nil, 400},
	} {
		if w := e.put(c.path, c.body, c.edit); w.Code != c.want {
			t.Errorf("%s: got %d %s, want %d", name, w.Code, w.Body, c.want)
		}
		if f := e.files(t); f != "" {
			t.Fatalf("%s left %s", name, f)
		}
	}
}

func TestRejectedUploadKeepsExisting(t *testing.T) {
	e := setup(t)
	const p = "/foo/foo-1.tbz2"
	good := archive(t, "version 1\n")
	e.put(p, good, nil)
	if w := e.put(p, archive(t, "local\n"), nil); w.Code != 422 {
		t.Fatal(w.Code)
	}
	if got, _ := os.ReadFile(e.dir + p); !bytes.Equal(got, good) {
		t.Fatal("existing archive changed")
	}
}

func TestUploadCheck(t *testing.T) {
	e := setup(t)
	if w := e.put("/upload-check", nil, nil); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := e.put("/upload-check", nil, func(r *http.Request) { r.Header.Del("Authorization") }); w.Code != 401 {
		t.Fatal(w.Code)
	}
}

// Archives arriving over the file share are checked by the signer.
func TestSignerRefusesLocalRecipe(t *testing.T) {
	e := setup(t)
	p := filepath.Join(e.dir, "foo", "foo-1.tbz2")
	os.Mkdir(filepath.Dir(p), 0755)
	os.WriteFile(p, archive(t, "version 1\n"), 0644)
	e.signAll()
	if _, err := os.Stat(p + ".sig"); err != nil {
		t.Fatal("upstream recipe not signed")
	}
	// Replaced by a local build: the old signatures go too.
	os.WriteFile(p, archive(t, "local\n"), 0644)
	old := time.Now().Add(-time.Hour)
	os.Chtimes(p+".sig", old, old)
	os.Chtimes(p+".rmd160", old, old)
	e.signAll()
	if f := e.files(t); f != "foo foo/foo-1.tbz2" {
		t.Fatalf("files: %s", f)
	}
}

// A Portfile committed upstream after the clone was made is found by fetching.
func TestFetchesNewRecipe(t *testing.T) {
	e := setup(t)
	body := archive(t, "version 3\n")
	if w := e.put("/foo/foo-3.tbz2", body, nil); w.Code != 422 {
		t.Fatal(w.Code)
	}
	commit(t, e.work, "version 3\n")
	if w := e.put("/foo/foo-3.tbz2", body, nil); w.Code != 201 {
		t.Fatal(w.Code, w.Body)
	}
	// Upstream unreachable: known recipes still pass, unknown ones are "can't tell".
	os.RemoveAll(e.work)
	if w := e.put("/foo/foo-3.tbz2", body, nil); w.Code != 201 {
		t.Fatal(w.Code)
	}
	if w := e.put("/foo/foo-4.tbz2", archive(t, "version 4\n"), nil); w.Code != 503 {
		t.Fatal(w.Code)
	}
}
