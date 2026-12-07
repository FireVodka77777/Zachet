package main

import (
	"log"
	"net/http"

	"notes-app/internal/config"
	"notes-app/internal/handlers"
	"notes-app/internal/mailer"
)

func main() {
	cfg := config.Load()
	m := mailer.NewSMTP(cfg)
	app := handlers.New(cfg, m)

	log.Printf("сервер запущен на http://localhost:%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, app.Routes()); err != nil {
		log.Fatal(err)
	}
}