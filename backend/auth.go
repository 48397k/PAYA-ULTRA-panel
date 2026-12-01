
package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Auth struct {
	Username string
	Hash     []byte

	mu       sync.Mutex
	Sessions map[string]time.Time
}

func NewAuth(username, password string) (*Auth, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, err
	}

	return &Auth{
		Username: username,
		Hash:     hash,
		Sessions: make(map[string]time.Time),
	}, nil
}

func randomToken() (string, error) {
	buffer := make([]byte, 32)

	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}

	return hex.EncodeToString(buffer), nil
}

func (a *Auth) Login(w http.ResponseWriter, r *http.Request) bool {
	username := r.FormValue("username")
	password := r.FormValue("password")

	if username != a.Username {
		return false
	}

	if bcrypt.CompareHashAndPassword(
		a.Hash,
		[]byte(password),
	) != nil {
		return false
	}

	token, err := randomToken()
	if err != nil {
		return false
	}

	a.mu.Lock()
	a.Sessions[token] = time.Now().Add(12 * time.Hour)
	a.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "paya_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   43200,
	})

	return true
}

func (a *Auth) Authorized(r *http.Request) bool {
	cookie, err := r.Cookie("paya_session")
	if err != nil {
		return false
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	expiry, ok := a.Sessions[cookie.Value]

	if !ok || time.Now().After(expiry) {
		delete(a.Sessions, cookie.Value)
		return false
	}

	return true
}

func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("paya_session")

	if err == nil {
		a.mu.Lock()
		delete(a.Sessions, cookie.Value)
		a.mu.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "paya_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		MaxAge:   -1,
	})
}
