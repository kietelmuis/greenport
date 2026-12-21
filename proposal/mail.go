package proposal

import (
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"
)

const smtpTimeout = 15 * time.Second

// Config holds the mail server settings and the address that receives proposals.
type Config struct {
	Host, Port, User, Password, From, To string
}

// Enabled reports whether everything needed to send a proposal is set.
func (config Config) Enabled() bool {
	return config.Host != "" && config.Port != "" && validEmail(config.From) && validEmail(config.To)
}

// send delivers a plain text mail through the configured server, using
// STARTTLS when the server offers it. Callers must keep CR and LF out of the
// header values.
func (config Config) send(replyTo, subject, body string) error {
	address := net.JoinHostPort(config.Host, config.Port)

	conn, err := net.DialTimeout("tcp", address, smtpTimeout)
	if err != nil {
		return err
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(2 * smtpTimeout))

	client, err := smtp.NewClient(conn, config.Host)
	if err != nil {
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: config.Host}); err != nil {
			return err
		}
	}

	if config.User != "" {
		if err := client.Auth(smtp.PlainAuth("", config.User, config.Password, config.Host)); err != nil {
			return err
		}
	}

	if err := client.Mail(config.From); err != nil {
		return err
	}

	if err := client.Rcpt(config.To); err != nil {
		return err
	}

	writer, err := client.Data()
	if err != nil {
		return err
	}

	message := strings.Join([]string{
		"From: " + config.From,
		"To: " + config.To,
		"Reply-To: " + replyTo,
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"Content-Transfer-Encoding: 8bit",
		"",
		strings.ReplaceAll(body, "\n", "\r\n"),
	}, "\r\n")

	if _, err := fmt.Fprint(writer, message); err != nil {
		return errors.Join(err, writer.Close())
	}

	if err := writer.Close(); err != nil {
		return err
	}

	return client.Quit()
}
