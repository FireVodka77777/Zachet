package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"

	"notes-app/internal/config"
	"notes-app/internal/mailer"
)

type App struct {
	cfg    *config.Config
	mailer mailer.Mailer
	tmpl   *template.Template
}

func New(cfg *config.Config, m mailer.Mailer) *App {
	tmpl := template.Must(template.ParseGlob(filepath.Join("internal", "templates", "*.html")))
	return &App{cfg: cfg, mailer: m, tmpl: tmpl}
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(filepath.Join("web", "static")))))

	mux.HandleFunc("/", a.index)
	mux.HandleFunc("/login", a.loginPage)
	mux.HandleFunc("/register", a.registerPage)
	mux.HandleFunc("/contact", a.contactPage)
	mux.HandleFunc("/contact/send", a.contactSend)

	return mux
}