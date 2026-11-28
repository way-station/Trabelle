// Package middleware provides HTTP middleware for the Presentation layer:
// resolving the session cookie into an authenticated user, and enforcing
// the authorization rules that depend on who that user is.
//
// Every middleware has the standard func(http.Handler) http.Handler shape,
// so it composes with chi's Use / With / Group.
package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	useruc "github.com/way-station/Trabelle/internal/usecase/user"
)

// SessionCookieName is the cookie that carries the session token issued by
// POST /api/v1/login/verify.
const SessionCookieName = "session_token"

// SessionResolver resolves a session token into the user it belongs to.
// It is satisfied by the user use case.
type SessionResolver interface {
	CurrentUser(ctx context.Context, sessionToken string) (*useruc.UserDto, error)
}

// PlanMembershipChecker reports whether a user belongs to a plan.
// It is satisfied by the plan member use case.
type PlanMembershipChecker interface {
	IsMember(ctx context.Context, planID, userID uuid.UUID) (bool, error)
}

// PlanIDResolver extracts the ID of the plan a request targets. It returns
// an error wrapping ErrPlanNotFound when the plan does not exist and
// ErrInvalidPlanID when the request does not carry a usable identifier.
type PlanIDResolver func(req *http.Request) (uuid.UUID, error)

var (
	ErrInvalidPlanID = errors.New("invalid plan_id")
	ErrPlanNotFound  = errors.New("plan not found")
)

type contextKey struct{}

// UserIDFromContext returns the authenticated user's ID stored by
// Authenticate.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(contextKey{}).(uuid.UUID)
	return userID, ok
}

// WithUserID returns a copy of ctx carrying userID as the authenticated
// user.
func WithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, contextKey{}, userID)
}

// Authenticate rejects requests without a valid session cookie (401) and
// stores the authenticated user's ID in the request context otherwise.
func Authenticate(resolver SessionResolver) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			cookie, err := req.Cookie(SessionCookieName)
			if err != nil || cookie.Value == "" {
				writeError(rw, http.StatusUnauthorized, "not authenticated")
				return
			}

			user, err := resolver.CurrentUser(req.Context(), cookie.Value)
			if errors.Is(err, useruc.ErrSessionNotFound) {
				writeError(rw, http.StatusUnauthorized, "not authenticated")
				return
			}
			if err != nil {
				writeError(rw, http.StatusInternalServerError, "internal server error")
				return
			}

			next.ServeHTTP(rw, req.WithContext(WithUserID(req.Context(), user.ID)))
		})
	}
}

// RequireSelf only lets the authenticated user through when the URL
// parameter param holds their own user ID (403 otherwise). It must run
// after Authenticate.
func RequireSelf(param string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			userID, ok := UserIDFromContext(req.Context())
			if !ok {
				writeError(rw, http.StatusUnauthorized, "not authenticated")
				return
			}

			targetID, err := uuid.Parse(chi.URLParam(req, param))
			if err != nil {
				writeError(rw, http.StatusBadRequest, "invalid "+param)
				return
			}
			if targetID != userID {
				writeError(rw, http.StatusForbidden, "forbidden")
				return
			}

			next.ServeHTTP(rw, req)
		})
	}
}

// RequirePlanMember only lets the authenticated user through when they are
// a member of the plan resolved by resolvePlanID (403 otherwise). It must
// run after Authenticate.
func RequirePlanMember(checker PlanMembershipChecker, resolvePlanID PlanIDResolver) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			userID, ok := UserIDFromContext(req.Context())
			if !ok {
				writeError(rw, http.StatusUnauthorized, "not authenticated")
				return
			}

			planID, err := resolvePlanID(req)
			switch {
			case errors.Is(err, ErrInvalidPlanID):
				writeError(rw, http.StatusBadRequest, "invalid plan_id")
				return
			case errors.Is(err, ErrPlanNotFound):
				writeError(rw, http.StatusNotFound, "plan not found")
				return
			case err != nil:
				writeError(rw, http.StatusInternalServerError, "internal server error")
				return
			}

			isMember, err := checker.IsMember(req.Context(), planID, userID)
			if err != nil {
				writeError(rw, http.StatusInternalServerError, "internal server error")
				return
			}
			if !isMember {
				writeError(rw, http.StatusForbidden, "forbidden")
				return
			}

			next.ServeHTTP(rw, req)
		})
	}
}

// PlanIDFromURLParam resolves the plan ID directly from the URL parameter
// param (e.g. "plan_id").
func PlanIDFromURLParam(param string) PlanIDResolver {
	return func(req *http.Request) (uuid.UUID, error) {
		planID, err := uuid.Parse(chi.URLParam(req, param))
		if err != nil {
			return uuid.Nil, ErrInvalidPlanID
		}
		return planID, nil
	}
}

type errorResponse struct {
	Message string `json:"message"`
}

func writeError(rw http.ResponseWriter, status int, msg string) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(status)
	json.NewEncoder(rw).Encode(errorResponse{Message: msg}) //nolint:errcheck
}
