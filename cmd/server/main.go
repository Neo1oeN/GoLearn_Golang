package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
)

type PageData struct {
	Title string
	Image string
}

var templates map[string]*template.Template

func init() {
	templates = make(map[string]*template.Template)
	
	layout := "templates/layout.html"
	
	pages := []string{"index.html", "lesson.html", "game.html"}
	for _, page := range pages {
		t, err := template.ParseFiles(layout, "templates/"+page)
		if err != nil {
			log.Fatalf("Error parsing template %s: %v", page, err)
		}
		templates[page] = t
	}
}

func main() {
	// Serve static files
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/lesson/", lessonHandler)
	http.HandleFunc("/game/", gameHandler)

	fmt.Println("Server starting at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func renderTemplate(w http.ResponseWriter, tmpl string, data PageData) {
	t, ok := templates[tmpl+".html"]
	if !ok {
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}
	err := t.ExecuteTemplate(w, "layout.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	renderTemplate(w, "index", PageData{Title: "Learn Go with Fun"})
}

func lessonHandler(w http.ResponseWriter, r *http.Request) {
	lesson := r.URL.Path[len("/lesson/"):]
	if lesson == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	title := strings.Title(lesson)
	image := "lesson-" + lesson + ".svg"
	renderTemplate(w, "lesson", PageData{Title: title, Image: image})
}

func gameHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "game", PageData{Title: "Interactive Game"})
}
