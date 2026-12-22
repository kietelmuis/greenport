package proposal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"greenport/db"

	"github.com/gin-gonic/gin"
)

func TestConfirmOnce(t *testing.T) {
	gin.SetMode(gin.TestMode)

	database := db.Connect("file:" + filepath.Join(t.TempDir(), "test.db") + "?_time_format=sqlite")
	database.Create(&db.TargetGroup{Name: "MBO"})
	database.Create(&db.Theme{Name: "bodem"})
	database.Create(&db.FormatType{Name: "les"})

	handler := NewHandler(Config{}, database)
	router := gin.New()
	router.POST("/review", handler.Review)
	router.POST("/confirm", handler.Confirm)
	router.POST("/reject", handler.Reject)
	router.GET("/pending", handler.List)
	router.POST("/pending/:id/reject", handler.Reject)

	call := func(path, token string) int {
		body, _ := json.Marshal(map[string]string{"token": token})
		request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(body)))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)

		return response.Code
	}

	count := func(model any) (total int64) {
		database.Model(model).Count(&total)

		return total
	}

	for _, want := range []string{"Bodemles - MBO - bodem", "Bodemles - MBO - bodem (2)"} {
		token, err := handler.keep(proposalInput(nil))
		if err != nil {
			t.Fatal(err)
		}

		if code := call("/review", token); code != http.StatusOK || count(&db.Activity{}) > 1 {
			t.Fatalf("review: %d", code)
		}

		if code := call("/confirm", token); code != http.StatusOK {
			t.Fatalf("confirm: %d", code)
		}

		if code := call("/confirm", token); code != http.StatusNotFound {
			t.Fatalf("second confirm: %d", code)
		}

		var activity db.Activity
		if err := database.Where("card_code = ?", want).Take(&activity).Error; err != nil {
			t.Fatalf("%s: %v", want, err)
		}
	}

	if count(&db.Activity{}) != 2 || count(&db.Organizer{}) != 1 || count(&db.Proposal{}) != 0 {
		t.Error("expected two activities, one organizer and no proposals left")
	}

	rejected, _ := handler.keep(proposalInput(nil))
	for _, want := range []int{http.StatusOK, http.StatusNotFound} {
		if code := call("/reject", rejected); code != want {
			t.Fatalf("reject: %d, want %d", code, want)
		}
	}

	if code := call("/confirm", rejected); code != http.StatusNotFound || count(&db.Activity{}) != 2 {
		t.Fatalf("confirm after reject: %d", code)
	}

	token, _ := handler.keep(proposalInput(map[string]string{"theme": "gone", "organization": "Nieuw"}))
	if code := call("/confirm", token); code != http.StatusUnprocessableEntity || count(&db.Organizer{}) != 1 {
		t.Errorf("unknown theme: %d", code)
	}

	listed, _ := handler.keep(proposalInput(nil))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/pending", nil))

	// the newest is first; the list must not give away the mail link
	var pending []struct{ ID, Title string }
	_ = json.Unmarshal(response.Body.Bytes(), &pending)
	if len(pending) == 0 || pending[0].ID != hashToken(listed) || strings.Contains(response.Body.String(), listed) {
		t.Fatalf("list: %s", response.Body)
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/pending/"+pending[0].ID+"/reject", nil))
	if response.Code != http.StatusOK || call("/review", listed) != http.StatusNotFound {
		t.Errorf("reject by id: %d", response.Code)
	}
}
