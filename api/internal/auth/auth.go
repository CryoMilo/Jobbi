// Package auth handles passwords, session tokens and the session middleware.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"jobbi/api/internal/store"
)

const (
	CookieName = "jobbi_session"
	SessionTTL = 30 * 24 * time.Hour
	ctxUserID  = "userID"
)

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	return string(b), err
}

func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// NewToken returns a random session token and the SHA-256 hex hash that gets stored.
func NewToken() (token, tokenHash string) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token)
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func SetCookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: CookieName, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: os.Getenv("JOBBI_COOKIE_SECURE") == "1",
	})
}

// Require rejects requests without a valid session and stores the user ID.
func Require(st *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(CookieName)
		if err == nil {
			uid, err := st.SessionUser(c.Request.Context(), HashToken(token), time.Now().UTC())
			if err == nil {
				c.Set(ctxUserID, uid)
				c.Next()
				return
			}
			if !errors.Is(err, store.ErrNotFound) {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "internal", "message": "Something went wrong."}})
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "unauthorized", "message": "Please log in."}})
	}
}

// UserID returns the authenticated user's ID set by Require.
func UserID(c *gin.Context) int64 { return c.GetInt64(ctxUserID) }
