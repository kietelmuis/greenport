package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
	"golang.org/x/crypto/bcrypt"
)

const (
	shortSession = 12 * time.Hour
	longSession  = 30 * 24 * time.Hour
	minPassword  = 8
	organizerKey = "auth.organizer"
)

// PageEditor can change the activities of one organizer.
type PageEditor struct {
	bun.BaseModel `bun:"table:page_editors,alias:pe"`

	ID           int64     `bun:"id,pk,autoincrement"`
	Email        string    `bun:"email,notnull,unique"`
	PasswordHash string    `bun:"password_hash,notnull"`
	OrganizerID  int64     `bun:"organizer_id,notnull"`
	CreatedAt    time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

// Session is a login. Only the hash of the token is stored.
type Session struct {
	bun.BaseModel `bun:"table:sessions,alias:s"`

	TokenHash string    `bun:"token_hash,pk"`
	EditorID  int64     `bun:"editor_id,notnull"`
	ExpiresAt time.Time `bun:"expires_at,notnull"`
}

// OrganizerFrom returns the organizer of the editor behind the request, as set by Require.
// Without one it is 0, which matches no organizer.
func OrganizerFrom(c *gin.Context) int64 {
	id, _ := c.Get(organizerKey)
	orgID, _ := id.(int64)
	return orgID
}

type Auth struct {
	db *bun.DB
}

func New(db *bun.DB) *Auth {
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
		if errors.Is(err, sql.ErrNoRows) {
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
	var orgID int64
	err := a.db.NewSelect().
		TableExpr("sessions AS s").
		ColumnExpr("pe.organizer_id").
		Join("JOIN page_editors AS pe ON pe.id = s.editor_id").
		Join("JOIN organizers AS o ON o.id = pe.organizer_id AND o.deleted_at IS NULL").
		Where("s.token_hash = ?", hashToken(token)).
		Where("s.expires_at > ?", time.Now().UTC()).
		Limit(1).
		Scan(ctx, &orgID)
	return orgID, err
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
	var ed PageEditor
	err := a.db.NewSelect().Model(&ed).Where("email = ?", normalizeEmail(in.Email)).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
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
	_, err = a.db.NewInsert().Model(&Session{
		TokenHash: hashToken(token),
		EditorID:  ed.ID,
		ExpiresAt: time.Now().UTC().Add(ttl),
	}).Exec(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log in"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

// CreateEditor adds a page editor for an existing, live organizer.
func CreateEditor(ctx context.Context, db *bun.DB, email, password string, organizerID int64) error {
	email = normalizeEmail(email)
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("invalid email address")
	}
	if len(password) < minPassword {
		return errors.New("password must be at least 8 characters")
	}

	n, err := db.NewSelect().TableExpr("organizers").Where("id = ?", organizerID).Where("deleted_at IS NULL").Count(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("organizer not found")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.NewInsert().Model(&PageEditor{
		Email:        email,
		PasswordHash: string(hash),
		OrganizerID:  organizerID,
	}).Exec(ctx)
	return err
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
