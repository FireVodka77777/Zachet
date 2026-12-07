package handlers

import "net/http"

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	a.tmpl.ExecuteTemplate(w, "index.html", map[string]any{"Title": "Главная"})
}

func (a *App) loginPage(w http.ResponseWriter, r *http.Request) {
	a.tmpl.ExecuteTemplate(w, "login.html", map[string]any{"Title": "Вход"})
}

func (a *App) registerPage(w http.ResponseWriter, r *http.Request) {
	a.tmpl.ExecuteTemplate(w, "register.html", map[string]any{"Title": "Регистрация"})
}

func (a *App) contactPage(w http.ResponseWriter, r *http.Request) {
	a.tmpl.ExecuteTemplate(w, "contact.html", map[string]any{"Title": "Связаться"})
}