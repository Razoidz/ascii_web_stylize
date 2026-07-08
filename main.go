package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

type PageData struct {
	Result string
	Input  string
	Banner string
}

var templates *template.Template

func main() {
	var err error
	templates, err = template.ParseGlob("templates/*.html")
	if err != nil {
		fmt.Println("Error loading templates:", err)
		os.Exit(1)
	}

	// to find static 
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)

	fmt.Println("Server running at http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
		os.Exit(1)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		renderError(w, http.StatusNotFound, "Page Not Found")
		return
	}
	err := templates.ExecuteTemplate(w, "index.html", PageData{Banner: "standard"})
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Internal Server Error")
	}
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, http.StatusBadRequest, "Bad Request")
		return
	}

	// Handle browser line 
	input := strings.ReplaceAll(r.FormValue("text"), "\r\n", "\n")
	banner := r.FormValue("banner")

	validBanners := map[string]bool{"standard": true, "shadow": true, "thinkertoy": true}
	if !validBanners[banner] {
		renderError(w, http.StatusBadRequest, "Bad Request: invalid banner")
		return
	}

	if input == "" {
		templates.ExecuteTemplate(w, "index.html", PageData{Banner: banner})
		return
	}

	//  folder to find the file
	result, err := generateAsciiArt(input, "banners/"+banner+".txt")
	if err != nil {
		if os.IsNotExist(err) {
			renderError(w, http.StatusNotFound, "Not Found: banner file not found")
		} else {
			renderError(w, http.StatusInternalServerError, "Internal Server Error")
		}
		return
	}

	templates.ExecuteTemplate(w, "index.html", PageData{
		Result: result,
		Input:  input,
		Banner: banner,
	})
}

func generateAsciiArt(input, bannerFile string) (string, error) {
	fileContent, err := os.ReadFile(bannerFile)
	if err != nil {
		return "", err
	}

	lines := strings.Split(strings.ReplaceAll(string(fileContent), "\r\n", "\n"), "\n")
	words := strings.Split(input, "\n")
	result := ""

	for i, word := range words {
		if word == "" {
			if i != len(words)-1 {
				result += "\n"
			}
			continue
		}
		for row := 0; row < 8; row++ {
			for _, ch := range word {
				if ch < ' ' || ch > '~' {
					continue
				}
				index := row + (int(ch-' ') * 9) + 1
				if index >= len(lines) {
					return "", fmt.Errorf("banner file format error")
				}
				result += lines[index]
			}
			result += "\n"
		}
	}
	return result, nil
}

func renderError(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	err := templates.ExecuteTemplate(w, "error.html", map[string]interface{}{
		"Code":    code,
		"Message": message,
	})
	if err != nil {
		http.Error(w, message, code)
	}
}