package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// maxUpload is far above the largest archive (under 1 GB).
const maxUpload = 4 << 30

// uploadPath matches /<port>/<archive>.tbz2. Neither part can start with a
// dot, so dotfiles and ".." never match.
var uploadPath = regexp.MustCompile(`^/([A-Za-z0-9_][A-Za-z0-9._+-]*)/([A-Za-z0-9_][A-Za-z0-9._+-]*\.tbz2)$`)

// uploader accepts archives over HTTP, for machines that can't write to the
// file share (macOS 12 and later guard network volumes with a privacy prompt):
//
//	PUT /<port>/<archive>.tbz2
//	Authorization: Bearer <token>
//	X-Checksum-Sha256: <hex>
//
// PUT /upload-check answers 204 if the token is right, and stores nothing.
// The archive becomes visible only once its size, checksum and recipe have
// been checked; the signer picks it up from there.
type uploader struct {
	c     *cache
	token string
}

func loadUploadToken(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(data))
	if len(token) < 32 {
		return "", fmt.Errorf("%s: token shorter than 32 characters", path)
	}
	return token, nil
}

func (u *uploader) authorized(r *http.Request) bool {
	got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	a, b := sha256.Sum256([]byte(got)), sha256.Sum256([]byte(u.token))
	return ok && subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func (u *uploader) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.Header().Set("Allow", http.MethodPut)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !u.authorized(r) {
		http.Error(w, "bad or missing upload token", http.StatusUnauthorized)
		return
	}
	if r.URL.Path == "/upload-check" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	m := uploadPath.FindStringSubmatch(r.URL.Path)
	if m == nil || !strings.HasPrefix(m[2], m[1]+"-") {
		http.Error(w, "not an archive path (/<port>/<port>-<version>....tbz2)", http.StatusBadRequest)
		return
	}
	want, err := hex.DecodeString(r.Header.Get("X-Checksum-Sha256"))
	if err != nil || len(want) != sha256.Size {
		http.Error(w, "X-Checksum-Sha256 missing or malformed", http.StatusBadRequest)
		return
	}
	if r.ContentLength <= 0 {
		http.Error(w, "Content-Length required", http.StatusLengthRequired)
		return
	}
	if r.ContentLength > maxUpload {
		http.Error(w, "archive too large", http.StatusRequestEntityTooLarge)
		return
	}

	status, err := u.store(m[1], m[2], r.Body, r.ContentLength, want)
	if err != nil {
		log.Printf("upload %s: %d %v", m[2], status, err)
		http.Error(w, err.Error(), status)
		return
	}
	log.Printf("uploaded %s (%d bytes)", m[2], r.ContentLength)
	w.WriteHeader(status)
}

func (u *uploader) store(port, name string, body io.Reader, size int64, want []byte) (status int, err error) {
	dir := filepath.Join(u.c.dir, port)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return http.StatusInternalServerError, err
	}
	// *.part is hidden by Caddy and swept up by prune-cache.sh if we crash.
	tmp, err := os.CreateTemp(dir, name+".*.part")
	if err != nil {
		return http.StatusInternalServerError, err
	}
	defer func() {
		tmp.Close()
		if err != nil {
			os.Remove(tmp.Name())
			os.Remove(dir) // only succeeds if this upload created it (empty)
		}
	}()

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), body)
	if err != nil {
		return http.StatusBadRequest, fmt.Errorf("receive: %w", err)
	}
	if n != size {
		return http.StatusBadRequest, fmt.Errorf("got %d bytes, expected %d", n, size)
	}
	if subtle.ConstantTimeCompare(h.Sum(nil), want) != 1 {
		return http.StatusBadRequest, fmt.Errorf("checksum mismatch")
	}
	if err := tmp.Chmod(0644); err != nil {
		return http.StatusInternalServerError, err
	}
	if err := tmp.Close(); err != nil {
		return http.StatusInternalServerError, err
	}

	if u.c.recipes != nil {
		ok, err := u.c.recipes.check(tmp.Name())
		if err != nil {
			return http.StatusServiceUnavailable, fmt.Errorf("can't check the recipe: %w", err)
		}
		if !ok {
			return http.StatusUnprocessableEntity, fmt.Errorf("refused: not built from an upstream Portfile")
		}
	}

	// The signer must not see the new archive before its verdict is recorded.
	u.c.mu.Lock()
	defer u.c.mu.Unlock()
	dst := filepath.Join(dir, name)
	if err := os.Rename(tmp.Name(), dst); err != nil {
		return http.StatusInternalServerError, err
	}
	if info, err := os.Stat(dst); err == nil {
		u.c.remember(dst, info, true)
	}
	return http.StatusCreated, nil
}

func (u *uploader) serve(addr string) error {
	s := &http.Server{
		Addr:              addr,
		Handler:           u,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Minute, // whole archive
		IdleTimeout:       time.Minute,
	}
	log.Printf("macports-cache: accepting uploads on %s", addr)
	return s.ListenAndServe()
}
