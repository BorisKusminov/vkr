package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type NewData struct {
	Article string
	Message string
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("templates/glavnaya.html")
	if err != nil {
		fmt.Println(err)
	}
	tmpl.Execute(w, nil)
}

func raspisanieHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "templates/raspisanie.html")
}

func posilkiHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "templates/posilki.html")
}

func voprosiHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "templates/voprosi.html")
}
func bookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "templates/book.html")
	}
	if r.Method == http.MethodPost {
		//обработать пост
	}
}

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/", IndexHandler)
	mux.HandleFunc("/raspisanie", raspisanieHandler)
	mux.HandleFunc("/posilki", posilkiHandler)
	mux.HandleFunc("/voprosi", voprosiHandler)
	mux.HandleFunc("/book", bookHandler)

	fmt.Println("Server is listening...")
	http.ListenAndServe("127.0.0.1:8080", mux)
}
