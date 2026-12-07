package handlers

import (
	"html/template"
	"log"
	"net/http"
)

func (a *App) contactSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/contact", http.StatusSeeOther)
		return
	}

	to := r.FormValue("email")
	message := r.FormValue("message")

	if to == "" || message == "" {
		a.tmpl.ExecuteTemplate(w, "contact.html", map[string]any{
        "Title": "Связаться",
        "ContentTemplate": "contact_content",
        "Error": "...",
        })
		return
	}

	body := "<h2>Сообщение с сайта</h2><p>" + template.HTMLEscapeString(message) + "</p>"

	if err := a.mailer.Send(to, "Сообщение с сайта заметок", body); err != nil {
		log.Printf("mail error: %v", err)
		a.tmpl.ExecuteTemplate(w, "contact.html", map[string]any{
			"Title": "Связаться",
			"Error": "Ошибка отправки: " + err.Error(),
		})
		return
	}

	a.tmpl.ExecuteTemplate(w, "contact.html", map[string]any{
		"Title":   "Связаться",
		"Success": "Письмо отправлено на " + to,
	})
}