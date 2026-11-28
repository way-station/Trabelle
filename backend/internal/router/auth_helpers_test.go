package router_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/way-station/Trabelle/internal/middleware"
)

// testSession is a user logged in through the real register → login →
// verify flow, together with the session cookie the API issued for them.
type testSession struct {
	UserID string
	Email  string
	Cookie *http.Cookie
}

// newTestSession registers a fresh user and logs them in, returning their
// session cookie. The OTP is read straight from the database so this works
// regardless of whether the router exposes it (isDev).
func newTestSession(t *testing.T, db *sql.DB, r http.Handler) testSession {
	t.Helper()

	email := uuid.New().String() + "@example.com"
	const password = "password123"

	registerRaw, _ := json.Marshal(map[string]string{"email": email, "password": password, "name": "Test User"})
	registerW := serve(r, httptest.NewRequest(http.MethodPost, "/api/v1/user/register", bytes.NewReader(registerRaw)))
	if registerW.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d, body: %s", registerW.Code, http.StatusCreated, registerW.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(registerW.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode register response: %v", err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM users WHERE id = $1", created.ID) })

	startRaw, _ := json.Marshal(map[string]string{"email": email, "password": password})
	startW := serve(r, httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader(startRaw)))
	if startW.Code != http.StatusOK {
		t.Fatalf("login start status = %d, want %d, body: %s", startW.Code, http.StatusOK, startW.Body.String())
	}

	var code string
	if err := db.QueryRow(
		"SELECT code FROM login_otps WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1", created.ID,
	).Scan(&code); err != nil {
		t.Fatalf("failed to read otp code: %v", err)
	}

	verifyRaw, _ := json.Marshal(map[string]string{"email": email, "code": code})
	verifyW := serve(r, httptest.NewRequest(http.MethodPost, "/api/v1/login/verify", bytes.NewReader(verifyRaw)))
	if verifyW.Code != http.StatusOK {
		t.Fatalf("login verify status = %d, want %d, body: %s", verifyW.Code, http.StatusOK, verifyW.Body.String())
	}

	for _, cookie := range verifyW.Result().Cookies() {
		if cookie.Name == middleware.SessionCookieName {
			return testSession{UserID: created.ID, Email: email, Cookie: cookie}
		}
	}
	t.Fatal("login verify did not set a session cookie")
	return testSession{}
}

// asUser wraps r so every request carries session's cookie, letting
// existing request helpers exercise authenticated routes unchanged.
func asUser(r http.Handler, session testSession) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		req.AddCookie(session.Cookie)
		r.ServeHTTP(w, req)
	})
}

func serve(r http.Handler, req *http.Request) *httptest.ResponseRecorder {
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
