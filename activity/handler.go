package activity

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

// GET /api/activities?theme_id=1&target_group_id=2&search=drone
func (h *Handler) List(c *gin.Context) {
	filter := ListFilter{
		TargetGroupID: parseOptionalInt64(c.Query("target_group_id")),
		ThemeID:       parseOptionalInt64(c.Query("theme_id")),
		FormatTypeID:  parseOptionalInt64(c.Query("format_type_id")),
		OrganizerID:   parseOptionalInt64(c.Query("organizer_id")),
		Search:        c.Query("search"),
	}

	activities, err := h.repo.List(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch activities"})
		return
	}

	if activities == nil {
		activities = []Activity{}
	}

	c.JSON(http.StatusOK, activities)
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
