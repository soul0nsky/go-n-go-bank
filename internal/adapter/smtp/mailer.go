// Package smtp - адаптер отправки email-уведомлений (реализует port.Mailer).
// При незаданном SMTP-хосте используется NoopMailer: письма логируются как пропущенные,
// чтобы отсутствие почтового сервера не роняло бизнес-операции.
package smtp

import (
	"context"
	"crypto/tls"
	"fmt"

	mail "github.com/go-mail/mail/v2"

	"go-n-go-bank/internal/core/port"
)

type Mailer struct {
	host string
	port int
	user string
	pass string
}

func New(host string, port int, user, pass string) *Mailer {
	return &Mailer{host: host, port: port, user: user, pass: pass}
}

// Контекст прерывает долгий SMTP-диалог (DialAndSend может зависнуть).
func (m *Mailer) Send(ctx context.Context, to, subject, htmlBody string) error {
	msg := mail.NewMessage()
	msg.SetHeader("From", m.user)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", htmlBody)

	d := mail.NewDialer(m.host, m.port, m.user, m.pass)
	// Проверку сертификата не отключаем (InsecureSkipVerify=false по умолчанию).
	d.TLSConfig = &tls.Config{ServerName: m.host}

	done := make(chan error, 1)
	go func() { done <- d.DialAndSend(msg) }()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		if err != nil {
			return fmt.Errorf("smtp: отправка письма: %w", err)
		}
		return nil
	}
}

// Fallback когда SMTP не задан: логирует письма вместо отправки.
type NoopMailer struct {
	log port.Logger
}

func NewNoop(log port.Logger) *NoopMailer { return &NoopMailer{log: log} }

func (n *NoopMailer) Send(_ context.Context, to, subject, _ string) error {
	n.log.WithField("to", to).Infof("email пропущен (SMTP не настроен): %s", subject)
	return nil
}
