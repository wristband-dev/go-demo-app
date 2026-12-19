package main

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	goauth "github.com/wristband-dev/go-auth"
)

func TestSessionCookieIsEncrypted(t *testing.T) {
	manager := NewSessionStore([]byte(strings.Repeat("a", 32)), []byte(strings.Repeat("b", 32)), true)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	if err := manager.StoreSession(rec, req, &goauth.Session{AccessToken: "secret-access-token"}); err != nil {
		t.Fatalf("StoreSession returned error: %v", err)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("Expected 1 cookie, got %d", len(cookies))
	}
	if cookies[0].MaxAge != 3600 {
		t.Errorf("Expected Max-Age 3600, got %d", cookies[0].MaxAge)
	}
	decoded, _ := base64.URLEncoding.DecodeString(cookies[0].Value)
	if strings.Contains(string(decoded), "secret-access-token") || strings.Contains(cookies[0].Value, "secret-access-token") {
		t.Error("Expected the access token not to be readable from the session cookie")
	}

	// The session still round-trips.
	next := httptest.NewRequest(http.MethodGet, "/", nil)
	next.AddCookie(cookies[0])
	session, err := manager.GetSession(next)
	if err != nil || session.AccessToken != "secret-access-token" {
		t.Errorf("Expected the session to round-trip, got %v, %v", session, err)
	}
}
