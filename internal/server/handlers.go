package server

import (
	"ascii-art-web-stylize/internal/ascii"
	"errors"
	"html/template"
	"log"
	"net/http"
)

const staticDir = "static"

type App struct {
	indexTmpl *template.Template
	errorTmpl *template.Template
}

func NewApp() (*App, error) {
	indexTmpl, err := template.ParseFiles(templateDir + "/index.html")
	if err != nil {
		return nil, err
	}

	errorTmpl, err := template.ParseFiles(templateDir + "/err.html")
	if err != nil {
		return nil, err
	}

	return &App{
		indexTmpl: indexTmpl,
		errorTmpl: errorTmpl,
	}, nil
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir(staticDir))

	mux.Handle("/static/", http.StripPrefix("/static/", fs))
	mux.HandleFunc("/", a.HomeHandler)
	mux.HandleFunc("/ascii-art", a.AsciiHandler)

	return mux
}

func (a *App) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		a.WriteErrorPage(w, http.StatusNotFound, "Page not found")
		return
	}
	if r.Method != http.MethodGet {
		a.WriteErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	a.renderIndex(w, http.StatusOK, ascii.NewPageData())
}

func (a *App) AsciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.WriteErrorPage(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if err := r.ParseForm(); err != nil {
		a.renderIndex(w, http.StatusBadRequest, ascii.PageData{
			Banner: ascii.DefaultBanner,
			Error:  "The submitted form could not be read. Please try again.",
		})
		return
	}

	text := ascii.NormalizeInput(r.FormValue("text"))
	banner := r.FormValue("banner")
	data := ascii.NewPageData()
	data.Text = text
	data.Banner = banner

	if text == "" {
		data.Error = "Please enter some text before generating ASCII art."
		a.renderIndex(w, http.StatusBadRequest, data)
		return
	}

	if !ascii.IsValidBanner(banner) {
		data.Banner = ascii.DefaultBanner
		data.Error = "Please choose one of the supported banner styles."
		a.renderIndex(w, http.StatusBadRequest, data)
		return
	}

	result, err := ascii.CreateASCII(text, banner)
	if err != nil {
		switch {
		case errors.Is(err, ascii.ErrUnsupportedInput):
			data.Error = "Only printable ASCII characters are supported."
			a.renderIndex(w, http.StatusBadRequest, data)
			return
		default:
			log.Printf("CreateASCII error: %v", err)
			a.WriteErrorPage(w, http.StatusInternalServerError, "Something went wrong while generating the artwork.")
			return
		}
	}

	data.Result = result
	data.Success = "ASCII art generated successfully."

	a.renderIndex(w, http.StatusOK, data)
}

func (a *App) renderIndex(w http.ResponseWriter, status int, data ascii.PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if err := a.indexTmpl.Execute(w, data); err != nil {
		log.Printf("execute index error: %v", err)
		http.Error(w, "Template rendering error", http.StatusInternalServerError)
	}
}
