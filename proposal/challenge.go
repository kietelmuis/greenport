package proposal

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"math/bits"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// A proof of work: cheap for one visitor, a nuisance for a spam script. It
// needs no outside service or keys.
const (
	challengeBits   = 15 // leading zero bits; about 33,000 tries
	challengeWindow = 10 * time.Minute
)

// Challenge hands out a puzzle that a submission has to solve.
func (handler *Handler) Challenge(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	ctx.JSON(http.StatusOK, gin.H{"challenge": handler.newChallenge(time.Now().Add(challengeWindow)), "bits": challengeBits})
}

// newChallenge is signed, so nothing is stored until it is used.
func (handler *Handler) newChallenge(expires time.Time) string {
	payload := strconv.FormatInt(expires.Unix(), 10) + "." + rand.Text()

	return payload + "." + handler.sign(payload)
}

func (handler *Handler) sign(payload string) string {
	mac := hmac.New(sha256.New, handler.secret)
	mac.Write([]byte(payload))

	return hex.EncodeToString(mac.Sum(nil))
}

// solved reports whether nonce solves one of our unexpired challenges, and
// uses that challenge up.
func (handler *Handler) solved(challenge, nonce string) bool {
	cut := strings.LastIndexByte(challenge, '.')
	if cut < 0 || !hmac.Equal([]byte(challenge[cut+1:]), []byte(handler.sign(challenge[:cut]))) {
		return false
	}

	seconds, _, _ := strings.Cut(challenge, ".")
	unix, err := strconv.ParseInt(seconds, 10, 64)
	now := time.Now()

	if err != nil || now.Unix() >= unix || zeroBits(challenge, nonce) < challengeBits {
		return false
	}

	handler.mu.Lock()
	defer handler.mu.Unlock()

	for key, expires := range handler.used {
		if !now.Before(expires) {
			delete(handler.used, key)
		}
	}

	if _, taken := handler.used[challenge]; taken {
		return false
	}

	handler.used[challenge] = time.Unix(unix, 0)

	return true
}

func zeroBits(challenge, nonce string) int {
	hash := sha256.Sum256([]byte(challenge + ":" + nonce))

	total := 0
	for _, value := range hash {
		total += bits.LeadingZeros8(value)
		if value != 0 {
			break
		}
	}

	return total
}
