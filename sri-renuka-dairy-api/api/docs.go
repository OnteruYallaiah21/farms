package api

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/go-chi/chi/v5"

	projectdocs "sri-renuka-dairy-api/docs"
)

//go:embed openapi docsui
var docsFS embed.FS

func RegisterDocs(r chi.Router) {
	r.Get("/docs", redirect("/docs/"))
	r.Get("/docs/", serveEmbedded("docsui/index.html", "text/html; charset=utf-8"))
	r.Get("/docs/openapi.yaml", serveEmbedded("openapi/openapi.yaml", "application/yaml"))
	r.Get("/docs/paths/{file}", serveOpenAPIFile("openapi/paths"))
	r.Get("/docs/schemas/{file}", serveOpenAPIFile("openapi/schemas"))
	r.Get("/docs/{file}", serveDocsAsset)

	r.Get("/openapi.yaml", redirect("/docs/openapi.yaml"))
	r.Get("/openapi.json", redirect("/docs/openapi.yaml"))
	r.Get("/openapi/openapi.yaml", redirect("/docs/openapi.yaml"))
	r.Get("/openapi/paths/{file}", redirectOpenAPIFile("/docs/paths/"))
	r.Get("/openapi/schemas/{file}", redirectOpenAPIFile("/docs/schemas/"))
}

func redirect(location string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, location, http.StatusFound)
	}
}

func redirectOpenAPIFile(prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "file")
		if !safeYAMLName(name) {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, prefix+name, http.StatusFound)
	}
}

func serveOpenAPIFile(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "file")
		if !safeYAMLName(name) {
			http.NotFound(w, r)
			return
		}
		serveEmbedded(path.Join(dir, name), "application/yaml")(w, r)
	}
}

func serveDocsAsset(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "file")
	if contentType, ok := docsUIAssets[name]; ok {
		serveEmbedded("docsui/"+name, contentType)(w, r)
		return
	}
	if safeMarkdownName(name) {
		serveProjectDoc(name, "text/markdown; charset=utf-8")(w, r)
		return
	}
	http.NotFound(w, r)
}

func serveEmbedded(name, contentType string) http.HandlerFunc {
	return serveFS(docsFS, name, contentType)
}

func serveProjectDoc(name, contentType string) http.HandlerFunc {
	return serveFS(projectdocs.FS, name, contentType)
}

func serveFS(fsys fs.FS, name, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

func safeYAMLName(name string) bool {
	if name == "" || strings.Contains(name, "..") || strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return false
	}
	return strings.HasSuffix(name, ".yaml")
}

func safeMarkdownName(name string) bool {
	if name == "" || strings.Contains(name, "..") || strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return false
	}
	return strings.HasSuffix(name, ".md")
}

var docsUIAssets = map[string]string{
	"index.html":             "text/html; charset=utf-8",
	"swagger-initializer.js": "text/javascript; charset=utf-8",
	"swagger-ui.css":         "text/css; charset=utf-8",
	"swagger-ui-bundle.js":   "text/javascript; charset=utf-8",
	"favicon-32x32.png":      "image/png",
}
