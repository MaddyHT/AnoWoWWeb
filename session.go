package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type sessionData struct {
	Email string `json:"email"`
	Exp   int64  `json:"exp"`
}

const sessionCookie = "wow_session"

func signValue(payload string) string {
	mac := hmac.New(sha256.New, []byte(cfg.SessionSecret))
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func setSession(w http.ResponseWriter, email string) {
	raw, _ := json.Marshal(sessionData{Email: email, Exp: time.Now().Add(12 * time.Hour).Unix()})
	payload := base64.RawURLEncoding.EncodeToString(raw)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    payload + "." + signValue(payload),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   12 * 3600,
	})
}

func getSession(r *http.Request) (string, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", false
	}
	parts := strings.SplitN(c.Value, ".", 2)
	if len(parts) != 2 || signValue(parts[0]) != parts[1] {
		return "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	var sd sessionData
	if err := json.Unmarshal(raw, &sd); err != nil || time.Now().Unix() > sd.Exp {
		return "", false
	}
	return sd.Email, true
}

func clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
}
