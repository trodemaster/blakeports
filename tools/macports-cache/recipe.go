package main

import (
	"archive/tar"
	"bytes"
	"compress/bzip2"
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// maxRecipe bounds the Portfile read from an archive.
const maxRecipe = 4 << 20

// recipeChecker decides whether an archive was built from an upstream
// Portfile. Every MacPorts archive carries the Portfile it was built from as
// +PORTFILE. repo is a bare clone of macports-ports holding only master, so a
// file is upstream's, in some revision, exactly when its git blob is there.
//
// GitHub's blob API can't answer this: it also finds blobs from forks and
// unmerged PR branches. Changes only to files/ or a PortGroup aren't seen.
type recipeChecker struct {
	repo       string
	fetchEvery time.Duration // at most one fetch per this long

	mu        sync.Mutex
	lastFetch time.Time
}

// blobID is the id git gives a file with this content.
func blobID(data []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(data))
	h.Write(data)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func (r *recipeChecker) git(stdin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"--git-dir", r.repo}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	cmd.Stdin = strings.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

func (r *recipeChecker) has(id string) (bool, error) {
	out, err := r.git(id+"\n", "cat-file", "--batch-check")
	if err != nil {
		return false, err
	}
	switch f := strings.Fields(out); {
	case len(f) == 3 && f[1] == "blob":
		return true, nil
	case len(f) == 2 && f[1] == "missing":
		return false, nil
	}
	return false, fmt.Errorf("git cat-file: unexpected answer %q", out)
}

// upstream reports whether portfile is in upstream's history, fetching once if
// it isn't known yet. An error means "can't tell", not "no".
func (r *recipeChecker) upstream(portfile []byte) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := blobID(portfile)
	ok, err := r.has(id)
	if ok || err != nil {
		return ok, err
	}
	if time.Since(r.lastFetch) < r.fetchEvery {
		return false, nil
	}
	if _, err := r.git("", "fetch", "--quiet", "--no-tags", "origin", "+refs/heads/master:refs/heads/master"); err != nil {
		return false, err
	}
	r.lastFetch = time.Now()
	return r.has(id)
}

var errNoRecipe = errors.New("no +PORTFILE in archive")

// readRecipe returns the Portfile stored in a .tbz2 archive.
func readRecipe(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	tr := tar.NewReader(bzip2.NewReader(f))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil, errNoRecipe
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %v", errNoRecipe, err) // damaged or not an archive
		}
		if strings.TrimPrefix(h.Name, "./") != "+PORTFILE" {
			continue
		}
		if h.Typeflag != tar.TypeReg || h.Size > maxRecipe {
			return nil, errNoRecipe
		}
		return io.ReadAll(tr)
	}
}

func (r *recipeChecker) check(path string) (bool, error) {
	portfile, err := readRecipe(path)
	if errors.Is(err, errNoRecipe) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return r.upstream(portfile)
}

// verdict is a remembered answer for one version of one file.
type verdict struct {
	mtime time.Time
	size  int64
	ok    bool
	at    time.Time
}

// refusalTTL is how long a refusal stands before the archive is checked again
// (its Portfile may have been committed upstream since).
const refusalTTL = time.Hour

// fromUpstream reports whether the archive at path may be served. With no
// checker configured everything may. Callers hold c.mu.
func (c *cache) fromUpstream(path string) (bool, error) {
	if c.recipes == nil {
		return true, nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	v, seen := c.verdicts[path]
	if seen && v.mtime.Equal(info.ModTime()) && v.size == info.Size() && (v.ok || time.Since(v.at) < refusalTTL) {
		return v.ok, nil
	}
	ok, err := c.recipes.check(path)
	if err != nil {
		return false, err
	}
	c.remember(path, info, ok)
	return ok, nil
}

func (c *cache) remember(path string, info os.FileInfo, ok bool) {
	if c.verdicts == nil {
		c.verdicts = map[string]verdict{}
	}
	c.verdicts[path] = verdict{info.ModTime(), info.Size(), ok, time.Now()}
}
