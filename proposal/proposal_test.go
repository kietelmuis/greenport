package proposal

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"maps"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"greenport/db"

	"github.com/gin-gonic/gin"
)

func proposalInput(changes map[string]string) map[string]string {
	input := map[string]string{
		"title":          "Bodemles",
		"description":    "Een les over bodem.",
		"organization":   "Proeftuin",
		"target_group":   "MBO",
		"theme":          "bodem",
		"format":         "les",
		"contact_person": "Sam",
		"contact_email":  "sam@example.test",
	}
	maps.Copy(input, changes)

	return input
}

func TestValidate(t *testing.T) {
	for name, test := range map[string]struct {
		changes map[string]string
		message string
	}{
		"valid":             {nil, ""},
		"missing":           {map[string]string{"title": "  "}, "Titel is verplicht"},
		"too long":          {map[string]string{"description": strings.Repeat("é", maxText+1)}, "Beschrijving is te lang"},
		"header in title":   {map[string]string{"title": "a\r\nBcc: x@example.test"}, "Titel bevat ongeldige tekens"},
		"header in email":   {map[string]string{"contact_email": "a@example.test\nBcc: x@example.test"}, "Contact e-mail bevat ongeldige tekens"},
		"display name":      {map[string]string{"contact_email": "Sam <sam@example.test>"}, "Contact e-mail is ongeldig"},
		"not a web address": {map[string]string{"url": "javascript:alert(1)"}, "Link naar de activiteit is ongeldig"},
	} {
		if _, message := validate(proposalInput(test.changes)); message != test.message {
			t.Errorf("%s: got %q, want %q", name, message, test.message)
		}
	}
}

func TestDisabledUnlessComplete(t *testing.T) {
	complete := Config{Host: "mail.example.test", Port: "465", User: "u", Password: "p", From: "a@example.test", To: "b@example.test"}

	if handler := NewHandler(complete, nil); !handler.enabled || !handler.config.implicitTLS {
		t.Error("complete config on port 465 should be enabled with implicit TLS")
	}

	incomplete := complete
	incomplete.Password, incomplete.To = "", "nobody"

	if NewHandler(incomplete, nil).enabled {
		t.Error("incomplete config should be disabled")
	}

	problems, _ := incomplete.check()
	if !slices.Equal(problems, []string{"GREENPORT_SMTP_PASSWORD", "GREENPORT_PROPOSAL_TO"}) {
		t.Errorf("problems = %v", problems)
	}
}

type fakeSMTP struct {
	port  string
	mu    sync.Mutex
	lines []string
}

func (server *fakeSMTP) received() string {
	server.mu.Lock()
	defer server.mu.Unlock()

	return strings.Join(server.lines, "\n")
}

// startSMTP runs a minimal mail server on loopback. mode is "plain", "starttls" or "tls".
func startSMTP(t *testing.T, mode string) (*fakeSMTP, *x509.CertPool) {
	t.Helper()

	// Borrow the test certificate that httptest ships with.
	web := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(web.Close)

	certificates := &tls.Config{Certificates: web.TLS.Certificates}
	roots := x509.NewCertPool()
	roots.AddCert(web.Certificate())

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	server := &fakeSMTP{}
	_, server.port, _ = net.SplitHostPort(listener.Addr().String())

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			if mode == "tls" {
				conn = tls.Server(conn, certificates)
			}

			server.serve(conn, certificates, mode == "starttls")
		}
	}()

	return server, roots
}

func (server *fakeSMTP) serve(conn net.Conn, certificates *tls.Config, startTLS bool) {
	defer func() { conn.Close() }()

	reader := bufio.NewReader(conn)
	reply := func(text string) { _, _ = io.WriteString(conn, text+"\r\n") }
	inData := false

	reply("220 test")

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		line = strings.TrimRight(line, "\r\n")
		server.mu.Lock()
		server.lines = append(server.lines, line)
		server.mu.Unlock()

		switch {
		case inData:
			if line == "." {
				inData = false
				reply("250 ok")
			}
		case strings.HasPrefix(line, "EHLO") && startTLS:
			reply("250-test\r\n250 STARTTLS")
		case line == "STARTTLS":
			reply("220 go")
			conn = tls.Server(conn, certificates)
			reader = bufio.NewReader(conn)
			startTLS = false
		case strings.HasPrefix(line, "AUTH"):
			reply("235 ok")
		case line == "DATA":
			inData = true
			reply("354 go")
		case line == "QUIT":
			reply("221 bye")

			return
		default:
			reply("250 ok")
		}
	}
}

func testConfig(port string, roots *x509.CertPool) Config {
	return Config{Host: "127.0.0.1", Port: port, User: "u", Password: "secret", From: "a@example.test", To: "b@example.test", roots: roots}
}

func TestRenderEscapes(t *testing.T) {
	_, html, err := render(proposalInput(map[string]string{
		"description": "<script>x</script>\nregel twee",
		"url":         "https://example.test/a\"onmouseover=\"x",
	}), nil)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(html, "<script>") || strings.Contains(html, `"onmouseover="`) || !strings.Contains(html, "<br>") {
		t.Errorf("not escaped:\n%s", html)
	}
}

func TestSend(t *testing.T) {
	title := strings.Repeat("Bloemenkwekerij één ", 9)
	text := strings.Repeat("x", 2000) + "\n.\nklaar é"

	for _, mode := range []string{"plain", "starttls", "tls"} {
		server, roots := startSMTP(t, mode)
		config := testConfig(server.port, roots)
		config.implicitTLS = mode == "tls"

		if err := config.send("sam@example.test", title, text, "<p>é</p>"); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}

		received := server.received()
		_, data, _ := strings.Cut(received, "\nDATA\n")
		data, _, _ = strings.Cut(data, "\n.\n")

		for _, line := range strings.Split(data, "\n") {
			if len(line) > 998 {
				t.Fatalf("%s: line of %d bytes", mode, len(line))
			}
		}

		message, err := mail.ReadMessage(strings.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}

		subject, _ := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
		_, params, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}

		// NextPart undoes quoted-printable.
		parts := multipart.NewReader(message.Body, params["boundary"])
		read := func() []byte {
			part, err := parts.NextPart()
			if err != nil {
				t.Fatalf("%s: %v", mode, err)
			}
			content, _ := io.ReadAll(part)

			return content
		}
		body, html := read(), read()

		if string(html) != "<p>é</p>" {
			t.Errorf("%s: html %q", mode, html)
		}

		// The fake server does not undo dot stuffing, hence "..".
		if subject != title || strings.TrimSpace(string(body)) != strings.Replace(text, "\n.\n", "\n..\n", 1) {
			t.Errorf("%s: subject %q or body changed", mode, subject)
		}
	}
}

func TestNoClearTextOffThisMachine(t *testing.T) {
	server, roots := startSMTP(t, "plain")
	config := testConfig(server.port, roots)
	config.Host = "0.0.0.0" // reaches the test server but is not a loopback address

	if err := config.send("sam@example.test", "s", "b", "b"); err == nil {
		t.Fatal("sent without TLS")
	}

	if received := server.received(); strings.Contains(received, "AUTH") || strings.Contains(received, "MAIL") {
		t.Errorf("leaked before giving up:\n%s", received)
	}
}

func solve(handler *Handler) (string, string) {
	challenge := handler.newChallenge(time.Now().Add(time.Minute))

	for number := 0; ; number++ {
		if nonce := strconv.Itoa(number); zeroBits(challenge, nonce) >= challengeBits {
			return challenge, nonce
		}
	}
}

func TestChallenge(t *testing.T) {
	handler := NewHandler(Config{}, nil)
	challenge, nonce := solve(handler)

	other := NewHandler(Config{}, nil)
	if other.solved(challenge, nonce) || handler.solved(challenge+"0", nonce) || handler.solved("", "") {
		t.Error("accepted a challenge we did not sign")
	}

	if !handler.solved(challenge, nonce) || handler.solved(challenge, nonce) {
		t.Error("a solution should work exactly once")
	}

	expired := handler.newChallenge(time.Now().Add(-time.Second))
	for number := 0; ; number++ {
		if answer := strconv.Itoa(number); zeroBits(expired, answer) >= challengeBits {
			if handler.solved(expired, answer) {
				t.Error("accepted an expired challenge")
			}

			break
		}
	}
}

func TestRecaptcha(t *testing.T) {
	google := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		answer := map[string]string{
			"person": `{"success":true,"score":0.9,"action":"voorstel"}`,
			"bot":    `{"success":true,"score":0.1,"action":"voorstel"}`,
			"other":  `{"success":true,"score":0.9,"action":"login"}`,
		}[request.PostFormValue("response")]
		if request.PostFormValue("secret") != "right" {
			answer = `{"success":false,"error-codes":["invalid-input-secret"]}`
		} else if answer == "" {
			answer = `{"success":false,"error-codes":["invalid-input-response"]}`
		}
		_, _ = io.WriteString(writer, answer)
	}))
	defer google.Close()

	config := Config{RecaptchaSecret: "right", verifyURL: google.URL}
	for token, want := range map[string]bool{"person": true, "bot": false, "other": false, "": false} {
		if human, err := config.human(t.Context(), token); human != want || err != nil {
			t.Errorf("%q: %v %v", token, human, err)
		}
	}

	config.RecaptchaSecret = "wrong"
	if human, err := config.human(t.Context(), "person"); human || err == nil {
		t.Error("a wrong secret should be reported")
	}
}

func TestSubmitRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	server, roots := startSMTP(t, "plain")
	handler := NewHandler(testConfig(server.port, nil), db.Connect("file:"+filepath.Join(t.TempDir(), "test.db")+"?_time_format=sqlite"))
	handler.config.roots = roots

	router := gin.New()
	router.POST("/", handler.Submit)

	submit := func(address string, input map[string]string) int {
		input = maps.Clone(input)
		input["challenge"], input["nonce"] = solve(handler)
		body, _ := json.Marshal(input)
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
		request.Header.Set("Content-Type", "application/json")
		request.RemoteAddr = address
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)

		return response.Code
	}

	for range 5 {
		if code := submit("192.0.2.1:1", proposalInput(map[string]string{"title": ""})); code != http.StatusBadRequest {
			t.Fatalf("invalid input: %d", code)
		}

		if code := submit("192.0.2.1:1", proposalInput(map[string]string{"leave_empty": "bot"})); code != http.StatusOK {
			t.Fatalf("honeypot: %d", code)
		}
	}

	codes := make(chan int, 10)
	var group sync.WaitGroup

	for range cap(codes) {
		group.Go(func() { codes <- submit("192.0.2.1:1", proposalInput(nil)) })
	}

	group.Wait()
	close(codes)

	count := map[int]int{}
	for code := range codes {
		count[code]++
	}

	if count[http.StatusOK] != limitSends || count[http.StatusTooManyRequests] != 10-limitSends {
		t.Errorf("codes = %v", count)
	}

	if code := submit("192.0.2.2:1", proposalInput(nil)); code != http.StatusOK {
		t.Errorf("other visitor: %d", code)
	}

	for i, host := range []string{"1", "2", "3", "4"} {
		want := http.StatusOK
		if i == limitSends {
			want = http.StatusTooManyRequests
		}

		if code := submit("[2001:db8::"+host+"]:1", proposalInput(nil)); code != want {
			t.Errorf("same /64, send %d: %d", i+1, code)
		}
	}
}
