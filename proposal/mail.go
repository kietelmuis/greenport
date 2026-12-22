package proposal

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

const smtpTimeout = 15 * time.Second

// Config holds the mail server settings and the address that receives proposals.
type Config struct {
	Host, Port, User, Password, From, To string
	// PublicURL is where the site is reachable; without it mails have no confirm button.
	PublicURL string
	// With both reCAPTCHA keys Google checks for robots, otherwise a proof of work.
	RecaptchaSiteKey, RecaptchaSecret string
	verifyURL                         string

	implicitTLS bool
	roots       *x509.CertPool // nil means the system roots
}

// check returns the variables that are missing or unusable, and whether any of
// them is set at all.
func (config Config) check() (problems []string, configured bool) {
	port, err := strconv.Atoi(config.Port)

	for _, setting := range []struct {
		name, value string
		valid       bool
	}{
		{"GREENPORT_SMTP_HOST", config.Host, true},
		{"GREENPORT_SMTP_PORT", config.Port, err == nil && port > 0 && port < 65536},
		{"GREENPORT_SMTP_USER", config.User, true},
		{"GREENPORT_SMTP_PASSWORD", config.Password, true},
		{"GREENPORT_SMTP_FROM", config.From, validEmail(config.From)},
		{"GREENPORT_PROPOSAL_TO", config.To, validEmail(config.To)},
	} {
		configured = configured || setting.value != ""

		if setting.value == "" || !setting.valid {
			problems = append(problems, setting.name)
		}
	}

	return problems, configured
}

// send delivers a mail with a plain text and an HTML version over TLS: from the start on port 465,
// otherwise with STARTTLS. Only a server on this machine may do without.
// Callers must keep CR and LF out of replyTo and subject.
func (config Config) send(replyTo, subject, text, html string) error {
	address := net.JoinHostPort(config.Host, config.Port)
	tlsConfig := &tls.Config{ServerName: config.Host, RootCAs: config.roots}
	dialer := &net.Dialer{Timeout: smtpTimeout}

	var conn net.Conn
	var err error

	if config.implicitTLS {
		conn, err = tls.DialWithDialer(dialer, "tcp", address, tlsConfig)
	} else {
		conn, err = dialer.Dial("tcp", address)
	}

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

	if !config.implicitTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsConfig); err != nil {
				return err
			}
		} else if !isLoopback(config.Host) {
			return errors.New("mail server does not offer STARTTLS, not sending unencrypted")
		}
	}

	if err := client.Auth(smtp.PlainAuth("", config.User, config.Password, config.Host)); err != nil {
		return err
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

	// Long subjects are several encoded words; put each on its own line.
	subject = strings.ReplaceAll(mime.QEncoding.Encode("utf-8", subject), "?= =?", "?=\r\n =?")

	parts := multipart.NewWriter(writer)
	header := strings.Join([]string{
		"From: " + config.From,
		"To: " + config.To,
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
