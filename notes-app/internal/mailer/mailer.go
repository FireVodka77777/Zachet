package mailer

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net/smtp"
	"strings"

	"notes-app/internal/config"
)

type Mailer interface {
	Send(to, subject, htmlBody string) error
}

type SMTP struct {
	cfg *config.Config
}

func NewSMTP(cfg *config.Config) *SMTP {
	return &SMTP{cfg: cfg}
}

func (m *SMTP) Send(to, subject, htmlBody string) error {
	if m.cfg.SMTPUser == "" || m.cfg.SMTPPass == "" {
		return fmt.Errorf("SMTP не настроен в .env")
	}

	from := m.cfg.MailFrom
	if from == "" {
		from = m.cfg.SMTPUser
	}

	msg := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: =?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(subject)) + "?=",
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=\"UTF-8\"",
		"",
		htmlBody,
	}, "\r\n")

	addr := m.cfg.SMTPHost + ":" + m.cfg.SMTPPort
	auth := smtp.PlainAuth("", m.cfg.SMTPUser, m.cfg.SMTPPass, m.cfg.SMTPHost)

	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: m.cfg.SMTPHost})
	if err != nil {
		return fmt.Errorf("ошибка TLS: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, m.cfg.SMTPHost)
	if err != nil {
		return fmt.Errorf("ошибка SMTP клиента: %w", err)
	}
	defer client.Quit()

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("ошибка авторизации: %w", err)
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("ошибка отправителя: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("ошибка получателя: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("ошибка данных: %w", err)
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		return fmt.Errorf("ошибка записи: %w", err)
	}
	return w.Close()
}