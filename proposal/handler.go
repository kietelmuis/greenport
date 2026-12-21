package proposal

import (
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const (
	maxBody       = 32 << 10
	maxLine       = 200
	maxText       = 4000
	limitPerHour  = 3
	limitInterval = time.Hour
)

type field struct {
	key, label string
	required   bool
	multiline  bool
	kind       string
}

var fields = []field{
	{key: "title", label: "Titel", required: true},
	{key: "description", label: "Beschrijving", required: true, multiline: true},
	{key: "organization", label: "Organisatie", required: true},
	{key: "website", label: "Website organisatie", kind: "url"},
	{key: "target_group", label: "Doelgroep", required: true},
	{key: "sub_target_group", label: "Sub-doelgroep"},
	{key: "theme", label: "Thema", required: true},
	{key: "format", label: "Toepassing", required: true},
	{key: "duration", label: "Duur"},
	{key: "requirements", label: "Benodigdheden", multiline: true},
	{key: "prerequisites", label: "Voorkennis", multiline: true},
	{key: "contact_person", label: "Contactpersoon", required: true},
	{key: "contact_email", label: "Contact e-mail", required: true, kind: "email"},
	{key: "url", label: "Link naar de activiteit", kind: "url"},
}

// Handler receives proposals for new activities and mails them to the project owner.
type Handler struct {
	config Config
	mu     sync.Mutex
	visits map[string][]time.Time
}

// NewHandler creates the HTTP handlers for proposals.
func NewHandler(config Config) *Handler {
	return &Handler{config: config, visits: map[string][]time.Time{}}
}

// Status tells the frontend whether the form is available.
func (handler *Handler) Status(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"enabled": handler.config.Enabled()})
}

// Submit validates a proposal and mails it. Nothing is stored.
func (handler *Handler) Submit(ctx *gin.Context) {
	if !handler.config.Enabled() {
		ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": "het voorstelformulier is niet beschikbaar"})

		return
	}

	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxBody)

	var input map[string]string
	if err := ctx.ShouldBindJSON(&input); err != nil {
		badRequest(ctx, "ongeldige aanvraag")

		return
	}

	// Bots fill in the hidden field; pretend it worked.
	if input["nickname"] != "" {
		ctx.JSON(http.StatusOK, gin.H{"ok": true})

		return
	}

	if !handler.allow(ctx.ClientIP()) {
		ctx.JSON(http.StatusTooManyRequests, gin.H{"error": "te veel voorstellen, probeer het later opnieuw"})

		return
	}

	values, message := validate(input)
	if message != "" {
		badRequest(ctx, message)

		return
	}

	var body strings.Builder
	for _, item := range fields {
		if values[item.key] != "" {
			fmt.Fprintf(&body, "%s:\n%s\n\n", item.label, values[item.key])
		}
	}

	subject := "Nieuwe activiteit voorgesteld: " + values["title"]
	if err := handler.config.send(values["contact_email"], subject, body.String()); err != nil {
		_ = ctx.Error(err)
		ctx.JSON(http.StatusBadGateway, gin.H{"error": "het versturen is mislukt, probeer het later opnieuw"})

		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

// validate trims and checks the input and returns the clean values, or a message when it is invalid.
func validate(input map[string]string) (map[string]string, string) {
	values := map[string]string{}

	for _, item := range fields {
		value := strings.TrimSpace(input[item.key])
		limit := maxLine

		if item.multiline {
			limit = maxText
		}

		switch {
		case value == "" && item.required:
			return nil, item.label + " is verplicht"
		case utf8.RuneCountInString(value) > limit:
			return nil, item.label + " is te lang"
		case !item.multiline && strings.ContainsAny(value, "\r\n"):
			return nil, item.label + " is ongeldig"
		case value != "" && item.kind == "email" && !validEmail(value):
			return nil, item.label + " is geen geldig e-mailadres"
		case value != "" && item.kind == "url" && !validURL(value):
			return nil, item.label + " moet beginnen met http:// of https://"
		}

		values[item.key] = value
	}

	return values, ""
}

// allow counts a submission for ip and reports whether it is within the limit.
func (handler *Handler) allow(ip string) bool {
	handler.mu.Lock()
	defer handler.mu.Unlock()

	now := time.Now()
	recent := handler.visits[ip][:0]

	for _, at := range handler.visits[ip] {
		if now.Sub(at) < limitInterval {
			recent = append(recent, at)
		}
	}

	if len(recent) >= limitPerHour {
		handler.visits[ip] = recent

		return false
	}

	if len(recent) == 0 && len(handler.visits) > 1000 {
		for key, times := range handler.visits {
			if len(times) == 0 || now.Sub(times[len(times)-1]) >= limitInterval {
				delete(handler.visits, key)
			}
		}
	}

	handler.visits[ip] = append(recent, now)

	return true
}

func badRequest(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusBadRequest, gin.H{"error": message})
}

// validURL reports whether value is a full http or https address.
func validURL(value string) bool {
	parsed, err := url.Parse(value)

	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

// validEmail reports whether value is a bare email address, without a display name.
func validEmail(value string) bool {
	address, err := mail.ParseAddress(value)

	return err == nil && address.Address == value
}
