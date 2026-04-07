package ui

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed static/*
var embeddedFiles embed.FS

type Handler struct {
	indexHTML  []byte
	fileServer http.Handler
}

func NewHandler() *Handler {
	indexHTML, err := embeddedFiles.ReadFile("static/index.html")
	if err != nil {
		panic(err)
	}
	sub, err := fs.Sub(embeddedFiles, "static")
	if err != nil {
		panic(err)
	}
	return &Handler{indexHTML: indexHTML, fileServer: http.FileServer(http.FS(sub))}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/", "":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(h.indexHTML)
		return
	case "/app.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case "/app.js":
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	}
	if strings.HasPrefix(r.URL.Path, "/app.css") || strings.HasPrefix(r.URL.Path, "/app.js") {
		h.fileServer.ServeHTTP(w, r)
		return
	}
	http.NotFound(w, r)
}
