package activity

import (
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"

	"greenport/auth"
	"greenport/ent"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

func filterFromQuery(c *gin.Context) ListFilter {
	return ListFilter{
		TargetGroupIDs:    parseIDs(c.QueryArray("target_group_id")),
		ThemeIDs:          parseIDs(c.QueryArray("theme_id")),
		FormatTypeIDs:     parseIDs(c.QueryArray("format_type_id")),
		DurationBucketIDs: parseIDs(c.QueryArray("duration_bucket_id")),
		OrganizerIDs:      parseIDs(c.QueryArray("organizer_id")),
		Search:            strings.TrimSpace(c.Query("search")),
	}
}

type listResponse struct {
	Items []Activity `json:"items"`
	Total int        `json:"total"`
}

func (h *Handler) List(c *gin.Context) {
	filter := filterFromQuery(c)

	filter.Limit = defaultPageSize

	if n := parseOptionalInt64(c.Query("limit")); n != nil && *n > 0 {
		filter.Limit = int(min(*n, maxPageSize))
	}

	if n := parseOptionalInt64(c.Query("offset")); n != nil && *n > 0 {
		filter.Offset = int(*n)
	}

	activities, total, err := h.repo.List(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch activities"})

		return
	}

	if activities == nil {
		activities = []Activity{}
	}

	c.JSON(http.StatusOK, listResponse{Items: activities, Total: total})
}

func (h *Handler) Facets(c *gin.Context) {
	facets, err := h.repo.Facets(c.Request.Context(), filterFromQuery(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch facets"})

		return
	}

	c.JSON(http.StatusOK, facets)
}

func (h *Handler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid activity id"})

		return
	}

	act, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "activity not found"})

			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch activity"})

		return
	}

	c.JSON(http.StatusOK, act)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid activity id"})

		return
	}

	var in ent.Activity
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})

		return
	}

	in.ID = id
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)

	if in.Title == "" || in.Description == "" || in.TargetGroupID == 0 || in.ThemeID == 0 || in.FormatTypeID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title, description, target_group_id, theme_id and format_type_id are required"})

		return
	}

	if in.LanguageCode == "" {
		in.LanguageCode = "nl"
	}

	if in.URL != nil && *in.URL == "" {
		in.URL = nil
	}

	if in.URL != nil && !validURL(*in.URL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url must start with http:// or https://"})

		return
	}

	if in.ContactEmail != nil && *in.ContactEmail == "" {
		in.ContactEmail = nil
	}

	if in.ContactEmail != nil && !validEmail(*in.ContactEmail) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contact_email"})

		return
	}

	organizerID := auth.OrganizerFrom(c)
	in.OrganizerID = &organizerID

	act, err := h.repo.Update(c.Request.Context(), &in, organizerID)
	if err != nil {
		if ent.IsNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "activity not found"})

			return
		}

		if errors.Is(err, ErrUnknownReference) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unknown target_group_id, theme_id, format_type_id, sub_target_group_id, duration_bucket_id or organizer_id"})

			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update activity"})

		return
	}

	c.JSON(http.StatusOK, act)
}

func validURL(s string) bool {
	u, err := url.Parse(s)

	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)

	return err == nil && a.Address == s
}

const relatedCount = 3

func (h *Handler) Related(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid activity id"})

		return
	}

	act, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "activity not found"})

			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch activity"})

		return
	}

	related, err := h.repo.Related(c.Request.Context(), act, relatedCount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch related activities"})

		return
	}

	if related == nil {
		related = []Activity{}
	}

	c.JSON(http.StatusOK, related)
}

func parseOptionalInt64(val string) *int64 {
	if val == "" {
		return nil
	}

	parsed, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return nil
	}

	return &parsed
}

func parseIDs(vals []string) []int64 {
	var out []int64

	for _, v := range vals {
		for _, part := range strings.Split(v, ",") {
			if n := parseOptionalInt64(strings.TrimSpace(part)); n != nil {
				out = append(out, *n)
			}
		}
	}

	return out
}
