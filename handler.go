package main

import (
	"html/template"
	"net/http"

	"ascii-art-web/ascii"
)

// PageData holds data that will be sent to HTML templates.
type PageData struct {
	Text   string
	Banner string
	Result string
}

// HomeHandler displays the main page where users can enter text
// and choose an ASCII banner.
func HomeHandler(w http.ResponseWriter, r *http.Request) {

	// Load the HTML template.
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "template not found", http.StatusNotFound)
		return
	}

	// Create empty page data for the homepage.
	data := PageData{}

	// Send the template and data to the browser.
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

// AsciiHandler receives form data, generates ASCII art,
// and displays the result.
func AsciiHandler(w http.ResponseWriter, r *http.Request) {

	// Read user input from the form.
	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate required fields.
	if text == "" || banner == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Create the path to the selected banner file.
	bannerFile := "banners/" + banner + ".txt"

	// Load the selected banner style.
	bannerMap, err := ascii.LoadBanner(bannerFile)
	if err != nil {
		http.Error(w, "banner not found", http.StatusNotFound)
		return
	}

	// Generate ASCII art from the user input.
	result := ascii.GenerateArt(text, bannerMap)

	// Check if generation failed.
	if result == "" {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// Load the result template.
	tmpl, err := template.ParseFiles("templates/result.html")
	if err != nil {
		http.Error(w, "template not found", http.StatusNotFound)
		return
	}

	// Send generated ASCII art and input data to the template.
	data := PageData{
		Text:   text,
		Banner: banner,
		Result: result,
	}

	// Render the final HTML page.
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}
