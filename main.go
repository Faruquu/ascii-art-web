package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

type Result struct {
	Art   string
	Error string
}

var tpl *template.Template

func main() {
	tpl, _ = template.ParseFiles("index.html")
	fmt.Println("server started on http://localhost:5000")
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiHandler)
	http.ListenAndServe(":5000", nil)

}

func homeHandler(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		http.Error(w, "Error 404 Page Not Found", http.StatusNotFound)
	} else {
		tpl.Execute(w, nil)
	}

}

var result string = "standard.txt"

var out Result

func asciiHandler(w http.ResponseWriter, r *http.Request) {

	defer func() {
		if rec := recover(); rec != nil {
			out.Error = "Internal Server Error"
			w.WriteHeader(http.StatusInternalServerError)
			out.Art = ""
			tpl.Execute(w, out)
			fmt.Println("PANIC: ", rec)
		}
	}()

	text := r.FormValue("text")
	result := r.FormValue("banner")

	art, err := wordToStr(text, result)

	if err != nil {

		if err.Error() == "404" {
			w.WriteHeader(http.StatusNotFound)
			out.Error = "Banner not Found"

		} else if err.Error() == "400" {
			w.WriteHeader(http.StatusBadRequest)
			out.Error = "Bad Request"

		}
		out.Art = ""
		tpl.Execute(w, out)
		return
	} else {
		out.Art = art
		out.Error = ""
		tpl.Execute(w, out)
	}

}

func wordToStr(s string, banner string) (string, error) {
	var b strings.Builder
	var file []byte
	if banner != "shadow" && banner != "standard" && banner != "thinkertoy" {
		return "", fmt.Errorf("404")
	}
	if len(banner) > 5 {
		file, _ = os.ReadFile(banner + ".txt")

	}

	var result []string
	if banner == "thinkertoy.txt" {
		result = strings.Split(string(file), "\r\n")
	} else {
		result = strings.Split(string(file), "\n")
	}
	var c int = 1
	part := strings.Split(s, "\r\n")
	for _, v := range part {

		for i := 0; i < 8; i++ {
			for _, char := range v {
				if char < 32 || char > 126 {
					return "", fmt.Errorf("400")
				}
				startin := int(char-32)*9 + c
				b.WriteString(result[startin])
			}
			c++

			b.WriteString("\n")
		}
		c = 1
	}

	return b.String(), nil
}
