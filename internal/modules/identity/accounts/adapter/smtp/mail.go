package smtp

import (
	"context"
	"fmt"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
	"net"
	"net/smtp"
	"time"

	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
)

// Mailer delivers learning-project mail to the local SMTP relay.
type Mailer struct{ Address, From string }

func (m Mailer) Send(ctx context.Context, email domain.Email) error {
	host, _, err := net.SplitHostPort(m.Address)
	if err != nil {
		return err
	}
	dialer := net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", m.Address)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(8 * time.Second)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Mail(m.From); err != nil {
		return err
	}
	if err := client.Rcpt(email.RecipientEmail); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n",
		m.From, email.RecipientEmail, email.Subject, email.Body)
	if err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}

var _ port.Mailer = Mailer{}
