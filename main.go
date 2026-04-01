package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

type Page struct {
	Title string
	Body  []byte
}

// func (p *Page) save() error {
// 	filename := p.Title + ".txt"
// 	err := os.WriteFile(filename, p.Body, 0600)
// 	return err
// }

func loadPage(title string) (*Page, error) {
	filename := title + ".txt"
	body, err := os.ReadFile(filename)

	if err != nil {
		return nil, err
	}

	return &Page{Title: title, Body: body}, nil
}

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi there, I love %s!", r.URL.Path[1:])
}

// func viewHandler(w http.ResponseWriter, r *http.Request){

// 	fmt.Println("Method:", r.Method)
// 	fmt.Println("URL:", r.URL)
// 	fmt.Println("Path:", r.URL.Path)
// 	fmt.Println("-------------------------")

// 	title := r.URL.Path[len("/view/"):]
// 	pg, _ := loadPage(title)
// 	fmt.Fprintf(w, "<h1>%s</h1><div>%s</div>", pg.Title, pg.Body)
// }

func renderTemplate(w http.responseWriter, p *Page, tmpl string) {
	t, _ := template.ParseFiles(p.title)
	t.Execute(w, p)
}

func editHadler(w http.ResponseWriter, r *http.Request) {

	title := r.URL.Path[len("/edit/"):]
	pg, err := loadpage(title)

	// If Page doesn't exist, then create a new empty page struct
	if err != nil {
		p = &Page{Title: title}
	}

	// Including this into new function
	// t, _ = template.ParseFiles(pg)
	// t.Execute(w, pg)

	renderTemplate(w, pg, "edit")

}

func viewHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/view/"):]
	pg, err := loadpage(title)

	if err != nil {
		http.Redirect(w, r, "/view/"+title, http.StatusFound)
		return
	}

	// t, _ := template.ParseFiles(pg)
	// t.Execute(w, pg)

	renderTemplate(w, pg, "view")
}

func saveHandler(w http.ResponseWriter, r *http.Request) {

	title := r.URL.Path[len("/save/"):]
	body := r.FormValue("body")
	pg := &Page{Title: title, Body: body}
	pg.save()

	http.Redirect(w, r, "/view/"+title, http.StatusFound)

}

// To Match Subpaths, You Must Use Trailing Slash
// http.HandleFunc("/hillshigh/", handler)
// Not This
// http.HandleFunc("/hillshigh", handler) -> Matches only /hillshigh and not /hillshigh/wjfbejfouef
// because trailing / is not added after hillsigh in first parameter as HandleFunc

func main() {
	// p1 := &Page{Title: "Holy Hell", Body: []byte("This is the body for the page1")}
	// p1.save()
	// p2, _ := loadPage(p1.Title)

	// fmt.Println(string(p2.Body))

	http.HandleFunc("/view/", viewHandler)
	http.HandleFunc("/edit/", edithandler)
	// http.HandleFunc("/save/", savehandler)

	fmt.Println("Server Started Successfully on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

	// http.HandleFunc("/hillshigh/", handler)
	// log.Fatal(http.ListenAndServe(":8080", nil))

}
