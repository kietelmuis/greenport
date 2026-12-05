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

	"greenport/db"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	shortSession = 12 * time.Hour
	longSession  = 30 * 24 * time.Hour
	minPassword  = 8
	organizerKey = "auth.organizer"
)

func OrganizerFrom(ctx *gin.Context) int64 {
	id, _ := ctx.Get(organizerKey)
	organizerID, _ := id.(int64)

	return organizerID
}

type Auth struct {
	db *gorm.DB
}

func New(database *gorm.DB) *Auth {
	return &Auth{db: database}
}

func (authenticator *Auth) Require() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, ok := strings.CutPrefix(ctx.GetHeader("Authorization"), "Bearer ")

		if !ok || token == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})

			return
		}

		organizerID, err := authenticator.editorOrganizer(ctx.Request.Context(), token)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})

			return
		}

		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to check login"})

			return
		}

		ctx.Set(organizerKey, organizerID)
		ctx.Next()
	}
}

// editorOrganizer returns the organizer of the editor logged in with token,
// or gorm.ErrRecordNotFound if the session or organizer is gone or expired.
func (authenticator *Auth) editorOrganizer(ctx context.Context, token string) (int64, error) {
	database := authenticator.db.WithContext(ctx)

	var session db.Session
	if err := database.Where(map[string]any{"token_hash": hashToken(token)}).Take(&session).Error; err != nil {
		return 0, err
	}

	if !session.ExpiresAt.After(time.Now()) {
		return 0, gorm.ErrRecordNotFound
	}

	var editor db.PageEditor
	if err := database.Take(&editor, session.EditorID).Error; err != nil {
		return 0, err
	}

	err := database.Take(&db.Organizer{}, editor.OrganizerID).Error

	return editor.OrganizerID, err
}

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("unused"), bcrypt.DefaultCost)

func (authenticator *Auth) Login(ctx *gin.Context) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Remember bool   `json:"remember"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})

		return
	}

	requestContext := ctx.Request.Context()
	var editor db.PageEditor
	err := authenticator.db.WithContext(requestContext).Where(map[string]any{"email": normalizeEmail(input.Email)}).Take(&editor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(input.Password))
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})

		return
	}

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log in"})

		return
	}

	if bcrypt.CompareHashAndPassword([]byte(editor.PasswordHash), []byte(input.Password)) != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})

		return
	}

	duration := shortSession

	if input.Remember {
		duration = longSession
	}

	token, err := newToken()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log in"})

		return
	}

	err = authenticator.db.WithContext(requestContext).Create(&db.Session{
		TokenHash: hashToken(token),
		EditorID:  editor.ID,
		ExpiresAt: time.Now().UTC().Add(duration),
	}).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log in"})

		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

func CreateEditor(ctx context.Context, database *gorm.DB, email, password string, organizerID int64) error {
	email = normalizeEmail(email)
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("invalid email address")
	}

	if len(password) < minPassword {
		return errors.New("password must be at least 8 characters")
	}

	err := database.WithContext(ctx).Take(&db.Organizer{}, organizerID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("organizer not found")
	}

	if err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return database.WithContext(ctx).Create(&db.PageEditor{
		Email:        email,
		PasswordHash: string(hash),
		OrganizerID:  organizerID,
	}).Error
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func newToken() (string, error) {
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))

	return hex.EncodeToString(hash[:])
}
