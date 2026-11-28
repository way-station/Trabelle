package router_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/way-station/Trabelle/internal/router"
	"github.com/way-station/Trabelle/internal/testutil"
)

type authzPlan struct {
	ID         string `json:"id"`
	ShareToken string `json:"share_token"`
}

func createAuthzPlan(t *testing.T, r http.Handler, session testSession) authzPlan {
	t.Helper()
	raw, _ := json.Marshal(map[string]string{"title": "Authorization Test Plan"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/plans", bytes.NewReader(raw))
	req.AddCookie(session.Cookie)
	w := serve(r, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/plans status = %d, want %d, body: %s", w.Code, http.StatusCreated, w.Body.String())
	}
	var plan authzPlan
	if err := json.Unmarshal(w.Body.Bytes(), &plan); err != nil {
		t.Fatalf("failed to decode plan: %v", err)
	}
	return plan
}

func createAuthzPin(t *testing.T, r http.Handler, session testSession, planID string) string {
	t.Helper()
	raw, _ := json.Marshal(map[string]any{
		"name": "Pin", "latitude": 35.0, "longitude": 139.0, "category": "other", "colour": "#000000",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/plans/"+planID+"/pins", bytes.NewReader(raw))
	req.AddCookie(session.Cookie)
	w := serve(r, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST pins status = %d, want %d, body: %s", w.Code, http.StatusCreated, w.Body.String())
	}
	var pin struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &pin); err != nil {
		t.Fatalf("failed to decode pin: %v", err)
	}
	return pin.ID
}

func request(r http.Handler, session *testSession, method, path string, body any) *httptest.ResponseRecorder {
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	if session != nil {
		req.AddCookie(session.Cookie)
	}
	return serve(r, req)
}

func TestAuthorization_PublicEndpoints(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := router.New(db, "test-api-key", []string{"http://localhost:3000"}, false)

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{"health", http.MethodGet, "/api/v1/health", http.StatusOK},
		{"country guides", http.MethodGet, "/api/v1/country-guides", http.StatusOK},
		// A missing query is rejected by the handler, proving the request got
		// past authentication.
		{"spot search", http.MethodGet, "/api/v1/spots/search", http.StatusBadRequest},
		{"register", http.MethodPost, "/api/v1/user/register", http.StatusBadRequest},
		{"login", http.MethodPost, "/api/v1/login", http.StatusBadRequest},
		{"login verify", http.MethodPost, "/api/v1/login/verify", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := request(r, nil, tt.method, tt.path, nil)
			if w.Code != tt.want {
				t.Errorf("%s %s status = %d, want %d, body: %s", tt.method, tt.path, w.Code, tt.want, w.Body.String())
			}
		})
	}
}

func TestAuthorization_RequiresSession(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := router.New(db, "test-api-key", []string{"http://localhost:3000"}, false)

	owner := newTestSession(t, db, r)
	plan := createAuthzPlan(t, r, owner)
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM plans WHERE id = $1", plan.ID) })

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"me", http.MethodGet, "/api/v1/user/me"},
		{"create plan", http.MethodPost, "/api/v1/plans"},
		{"get plan by share token", http.MethodGet, "/api/v1/plans/" + plan.ShareToken},
		{"publish plan", http.MethodPost, "/api/v1/plans/" + plan.ShareToken + "/publish"},
		{"list pins", http.MethodGet, "/api/v1/plans/" + plan.ID + "/pins"},
		{"list members", http.MethodGet, "/api/v1/plans/" + plan.ID + "/members"},
		{"list user plans", http.MethodGet, "/api/v1/user/" + owner.UserID + "/plans"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := request(r, nil, tt.method, tt.path, nil)
			if w.Code != http.StatusUnauthorized {
				t.Errorf("%s %s status = %d, want %d", tt.method, tt.path, w.Code, http.StatusUnauthorized)
			}
		})
	}

	t.Run("rejects an unknown session token", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/user/me", nil)
		req.AddCookie(&http.Cookie{Name: "session_token", Value: "not-a-real-token"})
		w := serve(r, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
		}
	})
}

func TestAuthorization_PlanMembership(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := router.New(db, "test-api-key", []string{"http://localhost:3000"}, false)

	owner := newTestSession(t, db, r)
	outsider := newTestSession(t, db, r)

	plan := createAuthzPlan(t, r, owner)
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM plans WHERE id = $1", plan.ID) })
	pinID := createAuthzPin(t, r, owner, plan.ID)

	t.Run("the creator is a member and can edit the plan", func(t *testing.T) {
		t.Parallel()

		w := request(r, &owner, http.MethodGet, "/api/v1/plans/"+plan.ID+"/pins", nil)
		if w.Code != http.StatusOK {
			t.Errorf("status = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
		}
	})

	t.Run("any authenticated user can read the plan via its share token", func(t *testing.T) {
		t.Parallel()

		w := request(r, &outsider, http.MethodGet, "/api/v1/plans/"+plan.ShareToken, nil)
		if w.Code != http.StatusOK {
			t.Errorf("status = %d, want %d, body: %s", w.Code, http.StatusOK, w.Body.String())
		}
	})

	nonMemberCases := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{"publish", http.MethodPost, "/api/v1/plans/" + plan.ShareToken + "/publish", nil},
		{"list pins", http.MethodGet, "/api/v1/plans/" + plan.ID + "/pins", nil},
		{"create pin", http.MethodPost, "/api/v1/plans/" + plan.ID + "/pins", map[string]any{
			"name": "Pin", "latitude": 1.0, "longitude": 1.0, "category": "other", "colour": "#000000",
		}},
		{"update pin", http.MethodPatch, "/api/v1/plans/" + plan.ID + "/pins/" + pinID, map[string]string{"colour": "#FFFFFF"}},
		{"delete pin", http.MethodDelete, "/api/v1/plans/" + plan.ID + "/pins/" + pinID, nil},
		{"create note", http.MethodPost, "/api/v1/plans/" + plan.ID + "/pins/" + pinID + "/notes", map[string]string{"content": "hi"}},
		{"list members", http.MethodGet, "/api/v1/plans/" + plan.ID + "/members", nil},
		{"add member", http.MethodPost, "/api/v1/plans/" + plan.ID + "/members", map[string]string{"user_id": outsider.UserID}},
		{"remove member", http.MethodDelete, "/api/v1/plans/" + plan.ID + "/members/" + owner.UserID, nil},
	}
	for _, tt := range nonMemberCases {
		t.Run("non-member cannot "+tt.name, func(t *testing.T) {
			t.Parallel()

			w := request(r, &outsider, tt.method, tt.path, tt.body)
			if w.Code != http.StatusForbidden {
				t.Errorf("%s %s status = %d, want %d, body: %s", tt.method, tt.path, w.Code, http.StatusForbidden, w.Body.String())
			}
		})
	}

	t.Run("publish returns 404 for an unknown share token", func(t *testing.T) {
		t.Parallel()

		w := request(r, &owner, http.MethodPost, "/api/v1/plans/does-not-exist/publish", nil)
		if w.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
		}
	})
}

// TestAuthorization_NotesAreScopedToThePlan guards against reaching another
// plan's notes by pairing a plan the caller belongs to with a pin from a
// plan they do not belong to.
func TestAuthorization_NotesAreScopedToThePlan(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	r := router.New(db, "test-api-key", []string{"http://localhost:3000"}, false)

	attacker := newTestSession(t, db, r)
	victim := newTestSession(t, db, r)

	attackerPlan := createAuthzPlan(t, r, attacker)
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM plans WHERE id = $1", attackerPlan.ID) })
	victimPlan := createAuthzPlan(t, r, victim)
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM plans WHERE id = $1", victimPlan.ID) })

	victimPinID := createAuthzPin(t, r, victim, victimPlan.ID)
	noteW := request(r, &victim, http.MethodPost, "/api/v1/plans/"+victimPlan.ID+"/pins/"+victimPinID+"/notes", map[string]string{"content": "secret"})
	if noteW.Code != http.StatusCreated {
		t.Fatalf("create note status = %d, want %d, body: %s", noteW.Code, http.StatusCreated, noteW.Body.String())
	}
	var note struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(noteW.Body.Bytes(), &note); err != nil {
		t.Fatalf("failed to decode note: %v", err)
	}

	base := "/api/v1/plans/" + attackerPlan.ID + "/pins/" + victimPinID + "/notes"
	tests := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{"create", http.MethodPost, base, map[string]string{"content": "injected"}},
		{"update", http.MethodPatch, base + "/" + note.ID, map[string]string{"content": "tampered"}},
		{"delete", http.MethodDelete, base + "/" + note.ID, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := request(r, &attacker, tt.method, tt.path, tt.body)
			if w.Code != http.StatusNotFound {
				t.Errorf("%s %s status = %d, want %d, body: %s", tt.method, tt.path, w.Code, http.StatusNotFound, w.Body.String())
			}
		})
	}
}
