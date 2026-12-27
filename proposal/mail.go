package proposal

import (
	"crypto/tls"
	"errors"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"net/textproto"
	"os"
	"strings"
	"time"
)

const smtpTimeout = 15 * time.Second

// send delivers a mail with a plain text and an HTML version over TLS: from the start on port 465,
// otherwise with STARTTLS. Only a server on this machine may do without.
// Callers must keep CR and LF out of replyTo and subject.
func send(replyTo, subject, text, html string) error {
	host, port := os.Getenv("GREENPORT_SMTP_HOST"), os.Getenv("GREENPORT_SMTP_PORT")
	from, to := os.Getenv("GREENPORT_SMTP_FROM"), os.Getenv("GREENPORT_PROPOSAL_TO")
	implicitTLS := port == "465"

	address := net.JoinHostPort(host, port)
	tlsConfig := &tls.Config{ServerName: host}
	dialer := &net.Dialer{Timeout: smtpTimeout}

	var conn net.Conn
	var err error

	if implicitTLS {
		conn, err = tls.DialWithDialer(dialer, "tcp", address, tlsConfig)
	} else {
		conn, err = dialer.Dial("tcp", address)
	}

	if err != nil {
		return err
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(2 * smtpTimeout))

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()

	if !implicitTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsConfig); err != nil {
				return err
			}
		} else if !isLoopback(host) {
			return errors.New("mail server does not offer STARTTLS, not sending unencrypted")
		}
	}

	if err := client.Auth(smtp.PlainAuth("", os.Getenv("GREENPORT_SMTP_USER"), os.Getenv("GREENPORT_SMTP_PASSWORD"), host)); err != nil {
		return err
	}

	if err := client.Mail(from); err != nil {
		return err
	}

	if err := client.Rcpt(to); err != nil {
		return err
	}

	writer, err := client.Data()
	if err != nil {
		return err
	}

	// Long subjects are several encoded words; put each on its own line.
	subject = strings.ReplaceAll(mime.QEncoding.Encode("utf-8", subject), "?= =?", "?=\r\n =?")

	parts := multipart.NewWriter(writer)
	header := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Reply-To: " + replyTo,
		"Subject: " + subject,
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: multipart/alternative; boundary=" + parts.Boundary(),
		"", "",
	}, "\r\n")

	if _, err := writer.Write([]byte(header)); err != nil {
		return err
	}

	// Mail clients show the last version they understand.
	if err := errors.Join(
		writePart(parts, "text/plain", text),
		writePart(parts, "text/html", html),
		parts.Close(),
		writer.Close(),
	); err != nil {
		return err
	}

	// The server has accepted the mail; a failing goodbye must not make the
	// visitor send it again.
	_ = client.Quit()

	return nil
}

// writePart adds body as quoted-printable, which keeps lines within what mail servers accept.
func writePart(parts *multipart.Writer, contentType, body string) error {
	part, err := parts.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {contentType + "; charset=utf-8"},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return err
	}

	encoder := quotedprintable.NewWriter(part)
	_, err = encoder.Write([]byte(body))

	return errors.Join(err, encoder.Close())
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)

	return host == "localhost" || ip != nil && ip.IsLoopback()
}
