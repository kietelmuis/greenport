package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"greenport/ent"
	"greenport/ent/organizer"
	"greenport/ent/pageeditor"
	"greenport/ent/session"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const (
	shortSession = 12 * time.Hour
	longSession  = 30 * 24 * time.Hour
	minPassword  = 8
	organizerKey = "auth.organizer"
)

// OrganizerFrom returns the organizer of the editor behind the request, as set by Require.
// Without one it is 0, which matches no organizer.
func OrganizerFrom(c *gin.Context) int64 {
	id, _ := c.Get(organizerKey)
	orgID, _ := id.(int64)
	return orgID
}

type Auth struct {
	db *ent.Client
}

func New(db *ent.Client) *Auth {
	return &Auth{db: db}
}

// Require accepts "Authorization: Bearer <token>" with the token of a live page editor session.
func (a *Auth) Require() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		orgID, err := a.editorOrganizer(c.Request.Context(), token)
		if ent.IsNotFound(err) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to check login"})
			return
		}
		c.Set(organizerKey, orgID)
		c.Next()
	}
}

// editorOrganizer returns the organizer of the editor behind a live session. Sessions of deleted organizers do not count.
func (a *Auth) editorOrganizer(ctx context.Context, token string) (int64, error) {
	editor, err := a.db.PageEditor.Query().
		Where(
			pageeditor.HasSessionsWith(session.ID(hashToken(token)), session.ExpiresAtGT(time.Now().UTC())),
			pageeditor.HasOrganizerWith(organizer.DeletedAtIsNil()),
		).
		Only(ctx)
	if err != nil {
		return 0, err
	}
	return editor.OrganizerID, nil
}

// dummyHash keeps a login for an unknown email as slow as one for a known email.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("unused"), bcrypt.DefaultCost)

// Login handles POST /api/login with {"email", "password", "remember"} and returns {"token"}.
func (a *Auth) Login(c *gin.Context) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Remember bool   `json:"remember"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	ctx := c.Request.Context()
	ed, err := a.db.PageEditor.Query().Where(pageeditor.Email(normalizeEmail(in.Email))).Only(ctx)
	if ent.IsNotFound(err) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(in.Password))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log in"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(ed.PasswordHash), []byte(in.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	ttl := shortSession
	if in.Remember {
		ttl = longSession
	}
	token, err := newToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log in"})
		return
	}
	err = a.db.Session.Create().
		SetID(hashToken(token)).
		SetEditorID(ed.ID).
		SetExpiresAt(time.Now().UTC().Add(ttl)).
		Exec(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log in"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

// CreateEditor adds a page editor for an existing, live organizer.
func CreateEditor(ctx context.Context, db *ent.Client, email, password string, organizerID int64) error {
	email = normalizeEmail(email)
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("invalid email address")
	}
	if len(password) < minPassword {
		return errors.New("password must be at least 8 characters")
	}

	found, err := db.Organizer.Query().Where(organizer.ID(organizerID), organizer.DeletedAtIsNil()).Exist(ctx)
	if err != nil {
		return err
	}
	if !found {
		return errors.New("organizer not found")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return db.PageEditor.Create().
		SetEmail(email).
		SetPasswordHash(string(hash)).
		SetOrganizerID(organizerID).
		Exec(ctx)
}

func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
