package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
)

type Page struct {
	Title string
	Body  []byte
}

type FrontPageData struct {
	Page   *Page
	Titles []string
}

var templates = template.Must(template.ParseFiles("tmpl/edit.html", "tmpl/view.html", "tmpl/front.html"))

var validPath = regexp.MustCompile("^/(edit|save|view|delete)/([a-zA-Z0-9]+)$")

const VIRTUAL_FRONT_PAGE = "FrontPage"

func (p *Page) save() error {
	filename := "data/" + p.Title + ".txt"
	return os.WriteFile(filename, p.Body, 0600)
}

func loadPage(title string) (*Page, error) {
	// If page is front page dont attempt to load file
	if title == VIRTUAL_FRONT_PAGE {
		return nil, os.ErrNotExist
	}

	filename := "data/" + title + ".txt"
	body, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}

func makeHandler(fn func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m := validPath.FindStringSubmatch(r.URL.Path)
		if m == nil {
			http.NotFound(w, r)
			return
		}
		fn(w, r, m[2])
	}
}

func renderTemplate(w http.ResponseWriter, tmpl string, data any) {
	err := templates.ExecuteTemplate(w, tmpl+".html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func viewHandler(w http.ResponseWriter, r *http.Request, title string) {
	p, err := loadPage(title)
	if err != nil {
		if title == VIRTUAL_FRONT_PAGE {
			p = &Page{Title: "KaanPedia", Body: []byte("Welcome to the wiki!")}
		} else {
			// For all other missing pages, redirect to the editor to create them.
			http.Redirect(w, r, "/edit/"+title, http.StatusFound)
			return
		}
	}

	// Determine which html template to render
	if title == VIRTUAL_FRONT_PAGE {
		titles, err := getPageTitles()
		if err != nil {
			log.Println("Error listing pages:", err)
			titles = []string{}
		}

		data := FrontPageData{
			Page:   p,
			Titles: titles,
		}
		renderTemplate(w, "front", data)
	} else {
		renderTemplate(w, "view", p)
	}
}

func editHandler(w http.ResponseWriter, r *http.Request, title string) {
	if title == VIRTUAL_FRONT_PAGE {
		http.Error(w, "Cannot edit the front page.", http.StatusForbidden)
		return
	}
	p, err := loadPage(title)
	if err != nil {
		p = &Page{Title: title}
	}
	renderTemplate(w, "edit", p)
}

func saveHandler(w http.ResponseWriter, r *http.Request, title string) {
	body := r.FormValue("body")
	new_title := r.FormValue("title")

	if new_title == VIRTUAL_FRONT_PAGE {
		http.Error(w, "Cannot rename to "+VIRTUAL_FRONT_PAGE, http.StatusBadRequest)
		return
	}

	p := &Page{Title: new_title, Body: []byte(body)}
	err := p.save()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if new_title != title {
		oldFilename := "data/" + title + ".txt"
		if err := os.Remove(oldFilename); err != nil {
			log.Printf("Warning: failed to remove old file %s: %v", oldFilename, err)
		}
	}
	http.Redirect(w, r, "/view/"+new_title, http.StatusFound)
}

func deleteHandler(w http.ResponseWriter, r *http.Request, title string) {
	// 1. Prevent deleting the virtual FrontPage
	if title == VIRTUAL_FRONT_PAGE {
		http.Error(w, "Cannot delete "+VIRTUAL_FRONT_PAGE, http.StatusBadRequest)
		return
	}

	// 2. Build the filename
	filename := "data/" + title + ".txt"

	// 3. Attempt to remove the file
	err := os.Remove(filename)
	if err != nil {
		// Log the error, but we'll redirect anyway
		log.Printf("Warning: failed to delete file %s: %v", filename, err)
	}

	// 4. Redirect to the front page as requested
	http.Redirect(w, r, "/", http.StatusFound)
}
func rootHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/view/FrontPage", http.StatusFound)
}

func getPageTitles() ([]string, error) {
	files, err := os.ReadDir("data/")
	if err != nil {
		return nil, err
	}

	const txt = ".txt"
	var titles []string

	for _, entry := range files {
		name := entry.Name()
		if strings.HasSuffix(name, txt) {
			cleanTitle := strings.TrimSuffix(name, txt)
			titles = append(titles, cleanTitle)
		}
	}
	return titles, nil
}

func main() {
	http.HandleFunc("/view/", makeHandler(viewHandler))
	http.HandleFunc("/edit/", makeHandler(editHandler))
	http.HandleFunc("/save/", makeHandler(saveHandler))
	http.HandleFunc("/delete/", makeHandler(deleteHandler))
	http.HandleFunc("/", rootHandler)

	http.Handle("/img/", http.StripPrefix("/img/", http.FileServer(http.Dir("img"))))

	log.Fatal(http.ListenAndServe(":80", nil))
}
