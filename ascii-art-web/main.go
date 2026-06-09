package main

import (
	"ascii-art-web/helperFunction"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
)

// PageData passes data into our HTML templates
type PageData struct {
	Result string
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)

	log.Println("Server started on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Enforce exactly "/" for the root route (handles 404s for undefined routes)
	if r.URL.Path != "/" {
		errorHandler(w, http.StatusNotFound, "404 Not Found")
		return
	}
	// Only allow GET requests here
	if r.Method != http.MethodGet {
		errorHandler(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

	renderTemplate(w, "index.html", PageData{})
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		errorHandler(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

	if err := r.ParseForm(); err != nil {
		errorHandler(w, http.StatusBadRequest, "400 Bad Request")
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate inputs
	if text == "" || banner == "" {
		errorHandler(w, http.StatusBadRequest, "400 Bad Request: Missing text or banner")
		return
	}

	// Validate against non-ASCII characters (only allow ASCII 32-126 + newlines)
	for _, char := range text {
		if (char < 32 || char > 126) && char != '\n' && char != '\r' {
			errorHandler(w, http.StatusBadRequest, "400 Bad Request: Invalid ASCII character")
			return
		}
	}

	// Prepare text (Handle Windows and Unix newlines)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	linesToPrint := strings.Split(text, "\n")

	// Check if banner file exists and read it
	fileName := banner + ".txt"
	bannerData, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			errorHandler(w, http.StatusNotFound, "404 Not Found: Banner file missing")
		} else {
			errorHandler(w, http.StatusInternalServerError, "500 Internal Server Error")
		}
		return
	}

	// Prepare banner slices
	content := strings.ReplaceAll(string(bannerData), "\r\n", "\n")
	bannerLines := strings.Split(content, "\n")

	// Generate Art
	result := helperFunction.AsciiArt(linesToPrint, bannerLines)

	// Render the index template with the result data
	renderTemplate(w, "index.html", PageData{Result: result})
}

// Helper to render templates
func renderTemplate(w http.ResponseWriter, tmplName string, data PageData) {
	tmpl, err := template.ParseFiles("templates/" + tmplName)
	if err != nil {
		errorHandler(w, http.StatusInternalServerError, "500 Internal Server Error: Template missing")
		return
	}
	
	w.WriteHeader(http.StatusOK) // 200 OK
	if err := tmpl.Execute(w, data); err != nil {
		errorHandler(w, http.StatusInternalServerError, "500 Internal Server Error")
	}
}

// Helper to handle and render errors
func errorHandler(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	tmpl, err := template.ParseFiles("templates/error.html")
	if err == nil {
		tmpl.Execute(w, struct{ Message string }{Message: message})
	} else {
		// Fallback if error.html is missing
		w.Write([]byte(message))
	}
}

//this is main.go
