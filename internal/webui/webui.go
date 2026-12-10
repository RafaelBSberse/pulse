// Package webui embeds the built Vue app and serves it with SPA fallback.
package webui

import (
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var embedded embed.FS

func init() {
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

// Handler serves the embedded app.
func Handler() http.Handler {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err)
	}
	return FS(sub)
}

// FS serves any file system as a single-page app. Unknown paths get index.html.
func FS(root fs.FS) http.Handler {
	files := http.FileServer(http.FS(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fs.Stat(root, "index.html"); err != nil {
			http.Error(w, "Pulso: the web app is not built into this binary. Run `make build` (or `make web` first).", http.StatusServiceUnavailable)
			return
		}
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" {
			p = "index.html"
		}
		info, err := fs.Stat(root, p)
		if err != nil || info.IsDir() {
			// real files (assets) must 404; client routes fall back to the app shell
			if path.Ext(p) != "" && strings.HasPrefix(p, "assets/") {
				http.NotFound(w, r)
				return
			}
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			w.Header().Set("Cache-Control", "no-cache")
			files.ServeHTTP(w, r2)
			return
		}
		switch {
		case strings.HasPrefix(p, "assets/"): // content-hashed by Vite
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		default: // index.html, sw.js, manifest, icons: always revalidate
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}
