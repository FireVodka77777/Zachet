package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port     string
	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string
	MailFrom string
	AppURL   string
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		Port:     getEnv("PORT", "8080"),
		SMTPHost: getEnv("SMTP_HOST", "smtp.yandex.ru"),
		SMTPPort: getEnv("SMTP_PORT", "465"),
		SMTPUser: getEnv("SMTP_USER", ""),
		SMTPPass: getEnv("SMTP_PASS", ""),
		MailFrom: getEnv("MAIL_FROM", ""),
		AppURL:   getEnv("APP_URL", "http://localhost:8080"),
	}

	if cfg.SMTPUser == "" || cfg.SMTPPass == "" {
		log.Println("ВНИМАНИЕ: SMTP_USER или SMTP_PASS не заданы в .env!")
	}
	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}