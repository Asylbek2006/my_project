package server

import (
	"ascii-art-web-stylize/internal/ascii"
	"log"
	"net/http"
)

const templateDir = "templates"

func (a *App) WriteErrorPage(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	data := ascii.ErrorPageData{
		Status:  status,
		Message: msg,
	}

	if err := a.errorTmpl.Execute(w, data); err != nil {
		log.Printf("execute err error: %v", err)
		http.Error(w, msg, status)
	}
}
