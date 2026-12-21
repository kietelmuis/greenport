// Package proposal lets anyone propose a new activity; the answers are mailed to
// the project owner, who can confirm it into the catalogue from that mail.
package proposal

import (
	"context"
	"crypto/rand"
	"log"
	"net/http"
	"net/mail"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"greenport/db"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	maxBody     = 64 << 10
	maxLine     = 200
	maxText     = 4000
	limitSends  = 3
	limitWindow = time.Hour
)

type field struct {
	key, label          string
	required, multiline bool
	valid               func(string) bool
}

var fields = []field{
	{key: "title", label: "Titel", required: true},
	{key: "description", label: "Beschrijving", required: true, multiline: true},
	{key: "organization", label: "Organisatie", required: true},
	{key: "website", label: "Website organisatie", valid: validURL},
	{key: "target_group", label: "Doelgroep", required: true},
	{key: "sub_target_group", label: "Sub-doelgroep"},
	{key: "theme", label: "Thema", required: true},
	{key: "format", label: "Toepassing", required: true},
	{key: "duration", label: "Duur"},
	{key: "requirements", label: "Benodigdheden", multiline: true},
	{key: "prerequisites", label: "Voorkennis", multiline: true},
	{key: "contact_person", label: "Contactpersoon", required: true},
	{key: "contact_email", label: "Contact e-mail", required: true, valid: validEmail},
	{key: "url", label: "Link naar de activiteit", valid: validURL},
}

type Handler struct {
	config  Config
	enabled bool
	db      *gorm.DB
	mu      sync.Mutex
	sent    map[string][]time.Time
	secret  []byte               // signs challenges; new at every start
	used    map[string]time.Time // solved challenges, until they expire
}

// NewHandler creates the HTTP handlers for proposals. The form stays disabled
// until every mail setting is usable.
func NewHandler(config Config, database *gorm.DB) *Handler {
	problems, configured := config.check()
	if configured && len(problems) > 0 {
		log.Printf("proposal form disabled, missing or invalid: %s", strings.Join(problems, ", "))
	}

	config.implicitTLS = config.Port == "465"

	config.PublicURL = strings.TrimRight(config.PublicURL, "/")
	if !validURL(config.PublicURL) {
		if len(problems) == 0 {
			log.Print("GREENPORT_PUBLIC_URL is missing or invalid: proposal mails have no confirm button")
		}

		config.PublicURL = ""
	}

	config.verifyURL = recaptchaURL
	if (config.RecaptchaSiteKey == "") != (config.RecaptchaSecret == "") {
		log.Print("reCAPTCHA needs both GREENPORT_RECAPTCHA_SITE_KEY and GREENPORT_RECAPTCHA_SECRET, using the built-in check")
		config.RecaptchaSiteKey, config.RecaptchaSecret = "", ""
	}

	return &Handler{config: config, enabled: len(problems) == 0, db: database, sent: map[string][]time.Time{},
		secret: []byte(rand.Text()), used: map[string]time.Time{}}
}

// Status tells the frontend whether the form is available.
func (handler *Handler) Status(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"enabled": handler.enabled, "recaptcha": handler.config.RecaptchaSiteKey})
}

// Submit validates a proposal and mails it.
func (handler *Handler) Submit(ctx *gin.Context) {
	if !handler.enabled {
		reject(ctx, http.StatusServiceUnavailable, "het voorstelformulier is niet beschikbaar")

		return
	}

	// Other sites cannot send JSON from a visitor's browser without permission.
	if ctx.ContentType() != "application/json" {
		reject(ctx, http.StatusUnsupportedMediaType, "ongeldige aanvraag")

		return
	}

	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxBody)

	var input map[string]string
	if err := ctx.ShouldBindJSON(&input); err != nil {
		reject(ctx, http.StatusBadRequest, "ongeldige aanvraag")

		return
	}

	// Only bots fill in the hidden field; pretend it worked.
	if input["leave_empty"] != "" {
		ctx.JSON(http.StatusOK, gin.H{"ok": true})

		return
	}

	values, message := validate(input)
	if message != "" {
		reject(ctx, http.StatusBadRequest, message)

		return
	}

	human, err := handler.human(ctx.Request.Context(), input)
	if err != nil {
		_ = ctx.Error(err)
		reject(ctx, http.StatusBadGateway, "het versturen is mislukt, probeer het later opnieuw")

		return
	}

	if !human {
		reject(ctx, http.StatusForbidden, "de robotcontrole is mislukt, probeer het opnieuw")

		return
	}

	if !handler.allow(ctx.ClientIP()) {
		reject(ctx, http.StatusTooManyRequests, "te veel voorstellen, probeer het later opnieuw")

		return
	}

	if err := handler.deliver(values); err != nil {
		_ = ctx.Error(err)
		reject(ctx, http.StatusBadGateway, "het versturen is mislukt, probeer het later opnieuw")

		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

// human runs whichever robot check is configured.
func (handler *Handler) human(ctx context.Context, input map[string]string) (bool, error) {
	if handler.config.RecaptchaSecret != "" {
		return handler.config.human(ctx, input["recaptcha"])
	}

	return handler.solved(input["challenge"], input["nonce"]), nil
}

// deliver mails a proposal, keeping a copy to confirm when the site has an address.
func (handler *Handler) deliver(values map[string]string) error {
	var token string
	links := map[string]string{}

	if handler.config.PublicURL != "" {
		var err error
		if token, err = handler.keep(values); err != nil {
			return err
		}

		links["confirm_link"] = handler.config.PublicURL + "/#/voorstel/" + token
		links["form_link"] = handler.config.PublicURL + "/#/activiteit-voorstellen"
	}

	text, html, err := render(values, links)
	if err == nil {
		err = handler.config.send(values["contact_email"], "Nieuwe activiteit voorgesteld: "+values["title"], text, html)
	}

	if err != nil && token != "" {
		// Nobody got the link, so the copy is of no use.
		handler.db.Delete(&db.Proposal{TokenHash: hashToken(token)})
	}

	return err
}

// validate trims and checks the input and returns the clean values, or a message when it is invalid.
func validate(input map[string]string) (map[string]string, string) {
	values := map[string]string{}

	for _, item := range fields {
		value := strings.TrimSpace(input[item.key])
		limit := maxLine

		if item.multiline {
			limit = maxText
			value = strings.ReplaceAll(value, "\r\n", "\n")
		}

		switch {
		case value == "" && item.required:
			return nil, item.label + " is verplicht"
		case utf8.RuneCountInString(value) > limit:
			return nil, item.label + " is te lang"
		case !item.multiline && strings.ContainsFunc(value, unicode.IsControl):
			return nil, item.label + " bevat ongeldige tekens"
		case value != "" && item.valid != nil && !item.valid(value):
			return nil, item.label + " is ongeldig"
		}

		values[item.key] = value
	}

	return values, ""
}

// allow records a send attempt for ip, unless it already used up its attempts.
func (handler *Handler) allow(ip string) bool {
	// An IPv6 visitor usually has a whole /64 to pick addresses from.
	if address, err := netip.ParseAddr(ip); err == nil && address.Is6() && !address.Is4In6() {
		prefix, _ := address.Prefix(64)
		ip = prefix.String()
	}

	handler.mu.Lock()
	defer handler.mu.Unlock()

	now := time.Now()

	for key, times := range handler.sent {
		times = slices.DeleteFunc(times, func(at time.Time) bool { return now.Sub(at) >= limitWindow })
		if len(times) == 0 {
			delete(handler.sent, key)
		} else {
			handler.sent[key] = times
		}
	}

	if len(handler.sent[ip]) >= limitSends {
		return false
	}

	handler.sent[ip] = append(handler.sent[ip], now)

	return true
}

func reject(ctx *gin.Context, status int, message string) {
	ctx.JSON(status, gin.H{"error": message})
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
