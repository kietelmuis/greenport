package proposal

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	recaptchaURL    = "https://www.google.com/recaptcha/api/siteverify"
	recaptchaAction = "voorstel" // the page sends the same name
	// Google scores from 0 (bot) to 1 (person) and suggests this threshold.
	recaptchaScore = 0.5
)

var recaptchaClient = &http.Client{Timeout: 10 * time.Second}

// human asks Google whether the reCAPTCHA v3 token came from a person. An error
// means it could not be asked, or that our own keys are wrong.
func (config Config) human(ctx context.Context, token string) (bool, error) {
	form := url.Values{"secret": {config.RecaptchaSecret}, "response": {token}}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, config.verifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return false, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := recaptchaClient.Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()

	var result struct {
		Success bool     `json:"success"`
		Score   float64  `json:"score"`
		Action  string   `json:"action"`
		Errors  []string `json:"error-codes"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return false, fmt.Errorf("recaptcha: %s: %w", response.Status, err)
	}

	for _, code := range result.Errors {
		if strings.HasSuffix(code, "input-secret") {
			return false, fmt.Errorf("recaptcha: %s, check GREENPORT_RECAPTCHA_SECRET", code)
		}
	}

	human := result.Success && result.Action == recaptchaAction && result.Score >= recaptchaScore
	if !human {
		log.Printf("recaptcha refused: success %t, score %.1f, action %q, errors %v", result.Success, result.Score, result.Action, result.Errors)
	}

	return human, nil
}
