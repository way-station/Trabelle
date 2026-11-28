package router_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/way-station/Trabelle/internal/router"
	"github.com/way-station/Trabelle/internal/testutil"
)

type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func TestUserHandler_Register(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := router.New(db, "test-api-key", []string{"http://localhost:3000"}, false)

	registerReq := func(body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/user/register", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	t.Run("registers a user and returns it without the password", func(t *testing.T) {
		t.Parallel()

		w := registerReq(map[string]string{
			"email":    "taro@example.com",
			"password": "password123",
			"name":     "Taro",
		})

		if w.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d, body: %s", w.Code, http.StatusCreated, w.Body.String())
		}

		var created userResponse
		if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		t.Cleanup(func() { _, _ = db.Exec("DELETE FROM users WHERE id = $1", created.ID) })

		if created.Email != "taro@example.com" {
			t.Errorf("Email = %q, want %q", created.Email, "taro@example.com")
		}
		if created.Name != "Taro" {
			t.Errorf("Name = %q, want %q", created.Name, "Taro")
		}
		if created.ID == "" {
			t.Error("ID is empty")
		}
		if created.CreatedAt == "" {
			t.Error("CreatedAt is empty")
		}
		if bytes.Contains(w.Body.Bytes(), []byte("password")) {
			t.Errorf("response body leaks password field: %s", w.Body.String())
		}
	})

	t.Run("rejects a missing field", func(t *testing.T) {
		t.Parallel()

		w := registerReq(map[string]string{
			"email":    "missing-password@example.com",
			"password": "",
			"name":     "No Password",
		})

		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("rejects an invalid request body", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest(http.MethodPost, "/api/v1/user/register", bytes.NewReader([]byte("not json")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("rejects a duplicate email", func(t *testing.T) {
		t.Parallel()

		body := map[string]string{
			"email":    "dup@example.com",
			"password": "password123",
			"name":     "First",
		}

		first := registerReq(body)
		if first.Code != http.StatusCreated {
			t.Fatalf("first registration status = %d, want %d, body: %s", first.Code, http.StatusCreated, first.Body.String())
		}
		var created userResponse
		if err := json.Unmarshal(first.Body.Bytes(), &created); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		t.Cleanup(func() { _, _ = db.Exec("DELETE FROM users WHERE id = $1", created.ID) })

		second := registerReq(body)
		if second.Code != http.StatusConflict {
			t.Errorf("second registration status = %d, want %d, body: %s", second.Code, http.StatusConflict, second.Body.String())
		}
	})
}

// userRequest sends method to /api/v1/user/{id}, authenticated as session
// when it is non-nil.
func userRequest(r http.Handler, session *testSession, method, id string, body any) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, "/api/v1/user/"+id, reader)
	if session != nil {
		req.AddCookie(session.Cookie)
	}
	return serve(r, req)
}

func TestUserHandler_GetByID(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := router.New(db, "test-api-key", []string{"http://localhost:3000"}, false)

	t.Run("returns the authenticated user", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)

		w := userRequest(r, &session, http.MethodGet, session.UserID, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
		}

		var fetched userResponse
		if err := json.Unmarshal(w.Body.Bytes(), &fetched); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if fetched.ID != session.UserID {
			t.Errorf("ID = %q, want %q", fetched.ID, session.UserID)
		}
		if fetched.Email != session.Email {
			t.Errorf("Email = %q, want %q", fetched.Email, session.Email)
		}
	})

	t.Run("returns 401 without a session", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)

		w := userRequest(r, nil, http.MethodGet, session.UserID, nil)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 403 for another user's id", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)
		other := newTestSession(t, db, r)

		w := userRequest(r, &session, http.MethodGet, other.UserID, nil)
		if w.Code != http.StatusForbidden {
			t.Errorf("status = %d, want %d", w.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 400 for an invalid id", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)

		w := userRequest(r, &session, http.MethodGet, "not-a-uuid", nil)
		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
		}
	})
}

func TestUserHandler_Update(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := router.New(db, "test-api-key", []string{"http://localhost:3000"}, false)

	t.Run("updates the name and email", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)
		newEmail := uuid.New().String() + "@example.com"

		w := userRequest(r, &session, http.MethodPatch, session.UserID, map[string]string{"name": "Updated", "email": newEmail})
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
		}

		var updated userResponse
		if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if updated.Name != "Updated" {
			t.Errorf("Name = %q, want %q", updated.Name, "Updated")
		}
		if updated.Email != newEmail {
			t.Errorf("Email = %q, want %q", updated.Email, newEmail)
		}
	})

	t.Run("rejects an invalid body", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)

		tests := []struct {
			name string
			body map[string]string
		}{
			{"empty name", map[string]string{"name": "", "email": session.Email}},
			{"empty email", map[string]string{"name": "Updated", "email": ""}},
			{"invalid email", map[string]string{"name": "Updated", "email": "not-an-email"}},
		}
		for _, tt := range tests {
			w := userRequest(r, &session, http.MethodPatch, session.UserID, tt.body)
			if w.Code != http.StatusBadRequest {
				t.Errorf("%s: status = %d, want %d", tt.name, w.Code, http.StatusBadRequest)
			}
		}
	})

	t.Run("returns 409 when the email is already taken", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)
		other := newTestSession(t, db, r)

		w := userRequest(r, &session, http.MethodPatch, session.UserID, map[string]string{"name": "Updated", "email": other.Email})
		if w.Code != http.StatusConflict {
			t.Errorf("status = %d, want %d, body: %s", w.Code, http.StatusConflict, w.Body.String())
		}
	})

	t.Run("returns 401 without a session", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)

		w := userRequest(r, nil, http.MethodPatch, session.UserID, map[string]string{"name": "Updated", "email": session.Email})
		if w.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 403 for another user's id", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)
		other := newTestSession(t, db, r)

		w := userRequest(r, &session, http.MethodPatch, other.UserID, map[string]string{"name": "Hijacked", "email": other.Email})
		if w.Code != http.StatusForbidden {
			t.Errorf("status = %d, want %d", w.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 400 for an invalid id", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)

		w := userRequest(r, &session, http.MethodPatch, "not-a-uuid", map[string]string{"name": "Updated", "email": session.Email})
		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
		}
	})
}

func TestUserHandler_Delete(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := router.New(db, "test-api-key", []string{"http://localhost:3000"}, false)

	t.Run("deletes the authenticated user and invalidates their session", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)

		w := userRequest(r, &session, http.MethodDelete, session.UserID, nil)
		if w.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d, body: %s", w.Code, http.StatusNoContent, w.Body.String())
		}

		getW := userRequest(r, &session, http.MethodGet, session.UserID, nil)
		if getW.Code != http.StatusUnauthorized {
			t.Errorf("GET after delete status = %d, want %d", getW.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 401 without a session", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)

		w := userRequest(r, nil, http.MethodDelete, session.UserID, nil)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
		}
	})

	t.Run("returns 403 for another user's id", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)
		other := newTestSession(t, db, r)

		w := userRequest(r, &session, http.MethodDelete, other.UserID, nil)
		if w.Code != http.StatusForbidden {
			t.Errorf("status = %d, want %d", w.Code, http.StatusForbidden)
		}
	})

	t.Run("returns 400 for an invalid id", func(t *testing.T) {
		t.Parallel()

		session := newTestSession(t, db, r)

		w := userRequest(r, &session, http.MethodDelete, "not-a-uuid", nil)
		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
		}
	})
}
