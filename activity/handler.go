package activity

import (
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"

	"greenport/auth"
	"greenport/db"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
	relatedCount    = 3
)

type Handler struct {
	db *gorm.DB
}

// NewHandler creates the HTTP handlers for activities.
func NewHandler(database *gorm.DB) *Handler {
	return &Handler{db: database}
}

// List returns one page of activities matching the filters, plus the total number of matches.
func (handler *Handler) List(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.Query("limit"))
	if limit <= 0 {
		limit = defaultPageSize
	}

	offset, _ := strconv.Atoi(ctx.Query("offset"))

	items, total, err := list(handler.db.WithContext(ctx.Request.Context()), filtersFromQuery(ctx), min(limit, maxPageSize), max(offset, 0))
	respond(ctx, gin.H{"items": items, "total": total}, err)
}

// Filters returns the filter options and how many activities each one would match.
func (handler *Handler) Filters(ctx *gin.Context) {
	options, err := filterOptions(handler.db.WithContext(ctx.Request.Context()), filtersFromQuery(ctx))
	respond(ctx, options, err)
}

// Get returns a single activity.
func (handler *Handler) Get(ctx *gin.Context) {
	id, ok := idParam(ctx)
	if !ok {
		return
	}

	found, err := get(handler.db.WithContext(ctx.Request.Context()), id)
	respond(ctx, found, err)
}

// Related returns activities similar to the given one.
func (handler *Handler) Related(ctx *gin.Context) {
	id, ok := idParam(ctx)
	if !ok {
		return
	}

	found, err := get(handler.db.WithContext(ctx.Request.Context()), id)
	if err != nil {
		respond(ctx, nil, err)

		return
	}

	items, err := related(handler.db.WithContext(ctx.Request.Context()), found, relatedCount)
	respond(ctx, items, err)
}

// Update saves changes to an activity of the logged-in editor's organizer
// and returns the saved version.
func (handler *Handler) Update(ctx *gin.Context) {
	id, ok := idParam(ctx)
	if !ok {
		return
	}

	var input db.Activity
	if err := ctx.ShouldBindJSON(&input); err != nil {
		badRequest(ctx, "invalid request body")

		return
	}

	organizerID := auth.OrganizerFrom(ctx)
	input.ID, input.OrganizerID = id, &organizerID

	if message := clean(&input); message != "" {
		badRequest(ctx, message)

		return
	}

	if err := update(handler.db.WithContext(ctx.Request.Context()), input, organizerID); err != nil {
		respond(ctx, nil, err)

		return
	}

	found, err := get(handler.db.WithContext(ctx.Request.Context()), id)
	respond(ctx, found, err)
}

// clean tidies up the input and returns a message when it is invalid, or "" when it is fine.
func clean(activity *db.Activity) string {
	activity.Title = strings.TrimSpace(activity.Title)
	activity.Description = strings.TrimSpace(activity.Description)

	if activity.LanguageCode == "" {
		activity.LanguageCode = "nl"
	}

	if activity.URL != nil && *activity.URL == "" {
		activity.URL = nil
	}

	if activity.ContactEmail != nil && *activity.ContactEmail == "" {
		activity.ContactEmail = nil
	}

	switch {
	case activity.Title == "" || activity.Description == "" || activity.TargetGroupID == 0 || activity.ThemeID == 0 || activity.FormatTypeID == 0:
		return "title, description, target_group_id, theme_id and format_type_id are required"
	case activity.URL != nil && !validURL(*activity.URL):
		return "url must start with http:// or https://"
	case activity.ContactEmail != nil && !validEmail(*activity.ContactEmail):
		return "invalid contact_email"
	}

	return ""
}

// validURL reports whether s is a full http or https address.
func validURL(value string) bool {
	parsed, err := url.Parse(value)

	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

// validEmail reports whether s is a bare email address, without a display name.
func validEmail(value string) bool {
	address, err := mail.ParseAddress(value)

	return err == nil && address.Address == value
}

// respond sends body as JSON, or the HTTP error that belongs to err.
func respond(ctx *gin.Context, body any, err error) {
	switch {
	case err == nil:
		ctx.JSON(http.StatusOK, body)
	case errors.Is(err, gorm.ErrRecordNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "activity not found"})
	case errors.Is(err, errUnknownReference):
		badRequest(ctx, "unknown target_group_id, theme_id, format_type_id, sub_target_group_id or duration_bucket_id")
	default:
		_ = ctx.Error(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// badRequest rejects the request with status 400 and an explanation.
func badRequest(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusBadRequest, gin.H{"error": message})
}

// idParam reads the :id from the URL. If it is not a number, it sends the error
// response itself and returns false.
func idParam(ctx *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		badRequest(ctx, "invalid activity id")
	}

	return id, err == nil
}

// filtersFromQuery reads the filters from the URL.
// Both ?theme_id=1,2 and ?theme_id=1&theme_id=2 work.
func filtersFromQuery(ctx *gin.Context) searchFilters {
	filters := searchFilters{ids: map[string][]int64{}, search: strings.TrimSpace(ctx.Query("search"))}

	for _, column := range []string{"target_group_id", "theme_id", "format_type_id", "duration_bucket_id", "organizer_id"} {
		for _, part := range strings.Split(strings.Join(ctx.QueryArray(column), ","), ",") {
			if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
				filters.ids[column] = append(filters.ids[column], id)
			}
		}
	}

	return filters
}
