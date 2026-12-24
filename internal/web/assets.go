package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

// The only JavaScript in the repository lives under static/: the vendored,
// pinned HTMX and Leaflet builds (static/vendor, checksums in
// docs/architecture.md) and one small hand-written glue file, app.js, that
// starts Leaflet maps (see ADR 0008).
//
//go:embed static
var staticFS embed.FS

// Assets serves embedded static files. Each file is reachable under a
// content-hashed name ("app.3f2a9c1b.css"), served with a one-year immutable
// cache header, and under its plain name with a short cache (needed for the
// images Leaflet's stylesheet references relatively).
type Assets struct {
	files  fs.FS
	hashed map[string]string // logical path -> hashed path
	plain  map[string]string // hashed path -> logical path
	// gz holds the gzip form of each text file (CSS, JavaScript, SVG),
	// compressed once at startup: Leaflet shrinks from 147 to 42 KB, which
	// matters on a phone's 4G connection.
	gz map[string][]byte
}

// compressible are the extensions worth gzipping (fonts and images are
// compressed already).
var compressible = map[string]bool{".css": true, ".js": true, ".svg": true, ".json": true, ".txt": true}

// Types the platform's MIME table may lack (a distroless image has none).
var extraTypes = map[string]string{".woff2": "font/woff2", ".svg": "image/svg+xml", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8"}

func gzipBytes(data []byte) []byte {
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression) // a valid level never errors
	_, _ = zw.Write(data)
	_ = zw.Close()
	return buf.Bytes()
}

// NewAssets hashes every embedded static file.
func NewAssets() (*Assets, error) {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, fmt.Errorf("web: static fs: %w", err)
	}
	a := &Assets{files: sub, hashed: map[string]string{}, plain: map[string]string{}, gz: map[string][]byte{}}
	err = fs.WalkDir(sub, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(sub, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		ext := path.Ext(p)
		hashedPath := strings.TrimSuffix(p, ext) + "." + hex.EncodeToString(sum[:6]) + ext
		a.hashed[p] = hashedPath
		a.plain[hashedPath] = p
		if compressible[ext] {
			if z := gzipBytes(data); len(z) < len(data) {
				a.gz[p] = z
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("web: hash static files: %w", err)
	}
	return a, nil
}

// Path returns the public, content-hashed URL of a static file. An unknown
// name panics: it is a programming error caught by the template tests.
func (a *Assets) Path(name string) string {
	h, ok := a.hashed[name]
	if !ok {
		panic("web: unknown static asset " + name)
	}
	return "/static/" + h
}

// ServeHTTP serves /static/<path>.
func (a *Assets) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/static/")
	// s-maxage is for a CDN in front (Vercel drops its copy on each deploy):
	// it answers for the file, and the server is not woken for it.
	cache := "public, max-age=3600, s-maxage=86400"
	if logical, ok := a.plain[name]; ok {
		name = logical
		cache = "public, max-age=31536000, s-maxage=31536000, immutable"
	} else if _, ok := a.hashed[name]; !ok {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(a.files, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ctype := extraTypes[path.Ext(name)]
	if ctype == "" {
		ctype = mime.TypeByExtension(path.Ext(name))
	}
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Cache-Control", cache)
	if z, ok := a.gz[name]; ok {
		h.Add("Vary", "Accept-Encoding")
		if acceptsGzip(r) {
			h.Set("Content-Encoding", "gzip")
			data = z
		}
	}
	_, _ = w.Write(data) //nolint:gosec // G705: bytes of an embedded static file looked up by exact name, served with nosniff
}

// acceptsGzip reports whether the client takes gzip (and has not refused it
// with q=0).
func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		enc, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(enc), "gzip") || strings.TrimSpace(enc) == "*" {
			q := strings.ReplaceAll(params, " ", "")
			return q != "q=0" && q != "q=0.0" && q != "q=0.00" && q != "q=0.000"
		}
	}
	return false
}
