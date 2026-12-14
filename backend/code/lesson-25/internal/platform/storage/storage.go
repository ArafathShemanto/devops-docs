// Package storage keeps uploaded files. The app only knows the Store
// interface, so the files can move from a folder on this computer to S3
// (or any object store) by adding one type, without touching the modules.
package storage

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"shopapi/internal/httpx"
)

// Store keeps files by key, a path like "products/5/9f2c....png".
type Store interface {
	Put(ctx context.Context, key string, r io.Reader) error
	URL(key string) string // where a browser can fetch the file
	Delete(ctx context.Context, key string) error
}

// Local keeps files in a folder: key "products/5/9f2c....png" is the file
// uploads\products\5\9f2c....png, served at GET /uploads/products/5/9f2c....png.
type Local struct {
	Dir     string // UPLOAD_DIR, like uploads
	BaseURL string // UPLOAD_URL, like http://localhost:8095/uploads
}

func (l Local) path(key string) string {
	return filepath.Join(l.Dir, filepath.FromSlash(key))
}

func (l Local) Put(ctx context.Context, key string, r io.Reader) error {
	p := l.path(key)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	// O_EXCL: never write over a file that is already there.
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		os.Remove(p)
		return err
	}
	return f.Close()
}

func (l Local) URL(key string) string {
	return l.BaseURL + "/" + key
}

func (l Local) Delete(ctx context.Context, key string) error {
	err := os.Remove(l.path(key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil // already gone: that is what we wanted
	}
	return err
}

// Register serves the files read-only at GET /uploads/ (Local is a
// server.Module).
func (l Local) Register(mux *http.ServeMux) {
	files := http.StripPrefix("/uploads/", http.FileServer(http.Dir(l.Dir)))
	mux.HandleFunc("GET /uploads/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") { // no folder lists
			httpx.Error(w, http.StatusNotFound, "not found")
			return
		}
		// nosniff: the browser must take our Content-Type as it is and
		// never guess from the bytes. A file that looks like HTML or
		// JavaScript then can't run as a page on our site.
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
}
