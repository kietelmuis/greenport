package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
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
	MinPassword  = 8
)

// Auth guards the editing routes for the one shared account whose email and
// bcrypt password hash come from the configuration.
type Auth struct {
	db           *gorm.DB
	email        string
	passwordHash []byte
}

func New(database *gorm.DB, email, passwordHash string) (*Auth, error) {
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, errors.New("GREENPORT_EMAIL is not a valid email address")
	}

	if _, err := bcrypt.Cost([]byte(passwordHash)); err != nil {
		return nil, errors.New("GREENPORT_PASSWORD_HASH is not a bcrypt hash (see README)")
	}

	return &Auth{db: database, email: normalizeEmail(email), passwordHash: []byte(passwordHash)}, nil
}

func (authenticator *Auth) Require() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, ok := strings.CutPrefix(ctx.GetHeader("Authorization"), "Bearer ")

		if !ok || token == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})

			return
		}

		var session db.Session
		err := authenticator.db.WithContext(ctx.Request.Context()).
			Where(map[string]any{"token_hash": hashToken(token)}).Take(&session).Error
		if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && !session.ExpiresAt.After(time.Now()) {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})

			return
		}

		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to check login"})

			return
		}

		ctx.Next()
	}
}

// Login starts a new session. Other sessions stay valid.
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

	// Both checks always run, so a wrong email takes as long as a wrong password.
	emailOK := subtle.ConstantTimeCompare([]byte(normalizeEmail(input.Email)), []byte(authenticator.email)) == 1
	passwordOK := bcrypt.CompareHashAndPassword(authenticator.passwordHash, []byte(input.Password)) == nil

	if !emailOK || !passwordOK {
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

	err = authenticator.db.WithContext(ctx.Request.Context()).Create(&db.Session{
		TokenHash: hashToken(token),
		ExpiresAt: time.Now().UTC().Add(duration),
	}).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log in"})

		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

func (authenticator *Auth) Logout(ctx *gin.Context) {
	token := strings.TrimPrefix(ctx.GetHeader("Authorization"), "Bearer ")

	err := authenticator.db.WithContext(ctx.Request.Context()).
		Where(map[string]any{"token_hash": hashToken(token)}).Delete(&db.Session{}).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to log out"})

		return
	}

	ctx.Status(http.StatusNoContent)
}

// HashPassword returns the bcrypt hash to put in GREENPORT_PASSWORD_HASH.
func HashPassword(password string) (string, error) {
	if len(password) < MinPassword {
		return "", errors.New("password must be at least 8 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return string(hash), err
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
