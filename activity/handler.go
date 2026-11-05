package activity

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

// filterFromQuery reads the shared filter params used by List and Facets.
func filterFromQuery(c *gin.Context) ListFilter {
	return ListFilter{
		TargetGroupID:    parseOptionalInt64(c.Query("target_group_id")),
		ThemeID:          parseOptionalInt64(c.Query("theme_id")),
		FormatTypeID:     parseOptionalInt64(c.Query("format_type_id")),
		DurationBucketID: parseOptionalInt64(c.Query("duration_bucket_id")),
		OrganizerID:      parseOptionalInt64(c.Query("organizer_id")),
		Search:           strings.TrimSpace(c.Query("search")),
	}
}

type listResponse struct {
	Items []Activity `json:"items"`
	Total int        `json:"total"`
}

// GET /api/activities?theme_id=1&target_group_id=2&search=drone&limit=20&offset=0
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

// GET /api/activities/facets?theme_id=1&search=drone
// Every filter value with its match count given the other active filters.
func (h *Handler) Facets(c *gin.Context) {
	facets, err := h.repo.Facets(c.Request.Context(), filterFromQuery(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch facets"})
		return
	}
	c.JSON(http.StatusOK, facets)
}

// GET /api/activities/:id
func (h *Handler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid activity id"})
		return
	}

	act, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "activity not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch activity"})
		return
	}

	c.JSON(http.StatusOK, act)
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
