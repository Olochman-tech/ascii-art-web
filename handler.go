package main

import (
	"bytes"
	"html/template"
	"net/http"
	"strings"

	"ascii-art-web/renderer"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	renderPage(w, http.StatusOK, PageData{Banner: "standard"})
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		renderPage(w, http.StatusBadRequest, PageData{Banner: "standard", Error: "The submitted form could not be read."})
		return
	}
	text := r.FormValue("text")
	banner := r.FormValue("banner")
	if strings.TrimSpace(text) == "" {
		renderPage(w, http.StatusBadRequest, PageData{Text: text, Banner: banner, Error: "Please enter some text."})
		return
	}
	if !validBanner(banner) {
		renderPage(w, http.StatusBadRequest, PageData{Text: text, Banner: "standard", Error: "Please select a valid banner."})
		return
	}
	result, err := renderer.Render(text, banner)
	if err != nil {
		renderPage(w, http.StatusBadRequest, PageData{Text: text, Banner: banner, Error: err.Error()})
		return
	}
	renderPage(w, http.StatusOK, PageData{Text: text, Banner: banner, Result: result})
}

func validBanner(banner string) bool {
	switch banner {
	case "standard", "shadow", "thinkertoy":
		return true
	default:
		return false
	}
}

func renderPage(w http.ResponseWriter, status int, data PageData) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error: template could not be loaded.", http.StatusInternalServerError)
		return
	}
	var page bytes.Buffer
	if err := tmpl.Execute(&page, data); err != nil {
		http.Error(w, "Internal Server Error: template could not be rendered.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(page.Bytes())
}
