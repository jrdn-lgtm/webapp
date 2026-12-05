package main

import (
	"html/template"
	"net/http"
	"github.com/gorilla/mux"
)

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{})  {
	t, err := template.ParseFile("template/" + tmpl + ".html")
	if err != nil {
		http.Error(w, err,error(), http.StatusInternalServerError)
		return
	}
	t.Execute(w, data)
}

func homeHandler(w http.ResponseWriter, r *http.Request)  {
	renderTemplate(w, "index", nil)
	}

	func aboutHadler(w http.ResponseWriter, r *http.Request)  {
		renderTemplate(w, "about", nil)
	}

func helloHandler(w http.ResponseWriter, r *http.request)  {
	vars := mux.vars(r)
	name := vars["name"]
	renderTemplate(w, "hello", map[string]string{"Name": name})
}

func main()  {
	r := mux.NewRouter()
	r.HandlerFunc("/", homeHandler)
	r.HandlerFunc("/about", aboutHadler)
	r.HandlerFunc("/hello/{name}", helloHandler)

	http.ListenAndServe(":9009", r)
}
