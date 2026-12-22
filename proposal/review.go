package proposal

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"greenport/db"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const confirmWindow = 90 * 24 * time.Hour

var errUnknownChoice = errors.New("unknown choice")

// keep stores a proposal until it is confirmed and returns the secret for its link.
func (handler *Handler) keep(values map[string]string) (string, error) {
	answers, err := json.Marshal(values)
	if err != nil {
		return "", err
	}

	if err := handler.db.Where("expires_at < ?", time.Now().UTC()).Delete(&db.Proposal{}).Error; err != nil {
		return "", err
	}

	token := rand.Text()

	return token, handler.db.Create(&db.Proposal{
		TokenHash: hashToken(token),
		Answers:   string(answers),
		ExpiresAt: time.Now().UTC().Add(confirmWindow),
	}).Error
}

// List returns the waiting proposals, newest first. Their ID is the hash of the
// mail token, so the list reveals no link.
func (handler *Handler) List(ctx *gin.Context) {
	var stored []db.Proposal

	err := handler.db.WithContext(ctx.Request.Context()).
		Where("expires_at > ?", time.Now().UTC()).Order("expires_at DESC").Find(&stored).Error
	if err != nil {
		rejectLink(ctx, err)

		return
	}

	proposals := []gin.H{}

	for _, item := range stored {
		var values map[string]string
		if err := json.Unmarshal([]byte(item.Answers), &values); err != nil {
			rejectLink(ctx, err)

			return
		}

		proposals = append(proposals, gin.H{
			"id":           item.TokenHash,
			"title":        values["title"],
			"organization": values["organization"],
			"submitted":    item.ExpiresAt.Add(-confirmWindow),
		})
	}

	ctx.JSON(http.StatusOK, proposals)
}

// Review shows the holder of a confirmation link, or someone logged in, what they are about to publish.
func (handler *Handler) Review(ctx *gin.Context) {
	_, values, err := find(handler.db.WithContext(ctx.Request.Context()), proposalID(ctx))
	if err != nil {
		rejectLink(ctx, err)

		return
	}

	ctx.JSON(http.StatusOK, values)
}

// Confirm adds a proposal to the catalogue. It works once. This is a POST, so
// mail scanners that open the link publish nothing.
func (handler *Handler) Confirm(ctx *gin.Context) {
	var id int64
	key := proposalID(ctx)

	err := handler.db.WithContext(ctx.Request.Context()).Transaction(func(tx *gorm.DB) error {
		stored, values, err := find(tx, key)
		if err != nil {
			return err
		}

		if id, err = publish(tx, values); err != nil {
			return err
		}

		// Nothing left to keep, and the answers hold personal data.
		return tx.Delete(&stored).Error
	})
	if err != nil {
		rejectLink(ctx, err)

		return
	}

	ctx.JSON(http.StatusOK, gin.H{"id": id})
}

// proposalID says which proposal is meant: the one in the path, which only
// logged in routes have, or else the one that the secret in the body belongs to.
func proposalID(ctx *gin.Context) string {
	if id := ctx.Param("id"); id != "" {
		return id
	}

	var input struct {
		Token string `json:"token"`
	}

	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxBody)
	if ctx.ContentType() != "application/json" || ctx.ShouldBindJSON(&input) != nil {
		return ""
	}

	return hashToken(input.Token)
}

// Reject throws a proposal away without publishing it.
func (handler *Handler) Reject(ctx *gin.Context) {
	result := handler.db.WithContext(ctx.Request.Context()).
		Delete(&db.Proposal{TokenHash: proposalID(ctx)})

	err := result.Error
	if err == nil && result.RowsAffected == 0 {
		err = gorm.ErrRecordNotFound
	}

	if err != nil {
		rejectLink(ctx, err)

		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

// find loads an unexpired proposal.
func find(query *gorm.DB, id string) (db.Proposal, map[string]string, error) {
	var stored db.Proposal
	var values map[string]string

	err := query.Where("token_hash = ? AND expires_at > ?", id, time.Now().UTC()).Take(&stored).Error
	if err != nil {
		return stored, nil, err
	}

	return stored, values, json.Unmarshal([]byte(stored.Answers), &values)
}

// publish creates the activity, and its organizer if that is new.
func publish(tx *gorm.DB, values map[string]string) (int64, error) {
	var lookupError error

	// lookup returns the ID of the row with this name; nil for an empty answer.
	lookup := func(model any, column, value string) *int64 {
		if value == "" || lookupError != nil {
			return nil
		}

		var id int64
		result := tx.Model(model).Select("id").Where(map[string]any{column: value}).Limit(1).Scan(&id)

		switch {
		case result.Error != nil:
			lookupError = result.Error
		case result.RowsAffected == 0:
			lookupError = errUnknownChoice
		}

		return &id
	}

	targetGroup := lookup(&db.TargetGroup{}, "name", values["target_group"])
	subTargetGroup := lookup(&db.SubTargetGroup{}, "name", values["sub_target_group"])
	theme := lookup(&db.Theme{}, "name", values["theme"])
	format := lookup(&db.FormatType{}, "name", values["format"])
	duration := lookup(&db.DurationBucket{}, "label", values["duration"])

	if lookupError != nil {
		return 0, lookupError
	}

	if targetGroup == nil || theme == nil || format == nil {
		return 0, errUnknownChoice
	}

	organizer := db.Organizer{Name: values["organization"]}
	err := tx.Unscoped().Where(map[string]any{"name": organizer.Name}).
		Attrs(db.Organizer{Website: optional(values["website"])}).
		FirstOrCreate(&organizer).Error
	if err != nil {
		return 0, err
	}

	code, err := cardCode(tx, values)
	if err != nil {
		return 0, err
	}

	activity := db.Activity{
		CardCode:         code,
		Title:            values["title"],
		Description:      values["description"],
		Requirements:     optional(values["requirements"]),
		Prerequisites:    optional(values["prerequisites"]),
		URL:              optional(values["url"]),
		ContactPerson:    optional(values["contact_person"]),
		ContactEmail:     optional(values["contact_email"]),
		OrganizerID:      &organizer.ID,
		TargetGroupID:    *targetGroup,
		SubTargetGroupID: subTargetGroup,
		ThemeID:          *theme,
		FormatTypeID:     *format,
		DurationBucketID: duration,
	}

	return activity.ID, tx.Create(&activity).Error
}

// cardCode follows the pattern of the imported cards, numbered when already taken.
func cardCode(tx *gorm.DB, values map[string]string) (string, error) {
	base := values["title"] + " - " + values["target_group"] + " - " + values["theme"]
	if values["duration"] != "" {
		base += " - " + values["duration"]
	}

	code := base

	for number := 2; ; number++ {
		var count int64
		if err := tx.Unscoped().Model(&db.Activity{}).Where(map[string]any{"card_code": code}).Count(&count).Error; err != nil {
			return "", err
		}

		if count == 0 {
			return code, nil
		}

		code = base + " (" + strconv.Itoa(number) + ")"
	}
}

func rejectLink(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		reject(ctx, http.StatusNotFound, "deze link is verlopen of al gebruikt")
	case errors.Is(err, errUnknownChoice):
		reject(ctx, http.StatusUnprocessableEntity, "een gekozen waarde bestaat niet meer in de catalogus")
	default:
		_ = ctx.Error(err)
		reject(ctx, http.StatusInternalServerError, "het is niet gelukt, probeer het later opnieuw")
	}
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))

	return hex.EncodeToString(hash[:])
}
