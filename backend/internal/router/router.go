package router

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/google/uuid"
	plandomain "github.com/way-station/Trabelle/internal/domain/plan"
	"github.com/way-station/Trabelle/internal/handler"
	"github.com/way-station/Trabelle/internal/infrastructure/external"
	"github.com/way-station/Trabelle/internal/infrastructure/notification"
	"github.com/way-station/Trabelle/internal/infrastructure/persistence"
	"github.com/way-station/Trabelle/internal/middleware"
	countryguideuc "github.com/way-station/Trabelle/internal/usecase/countryguide"
	noteuc "github.com/way-station/Trabelle/internal/usecase/note"
	pinuc "github.com/way-station/Trabelle/internal/usecase/pin"
	planuc "github.com/way-station/Trabelle/internal/usecase/plan"
	planmemberuc "github.com/way-station/Trabelle/internal/usecase/planmember"
	spotuc "github.com/way-station/Trabelle/internal/usecase/spot"
	useruc "github.com/way-station/Trabelle/internal/usecase/user"
)

func New(db *sql.DB, tomTomAPIKey string, allowedOrigins []string, isDev bool) *chi.Mux {
	pinRepo := persistence.NewPinRepository(db)
	noteRepo := persistence.NewNoteRepository(db)

	spotUseCase := spotuc.New(external.NewTomTomClient(tomTomAPIKey), persistence.NewSpotRepository(db))

	pinUseCase := pinuc.New(pinRepo, spotUseCase)
	noteUseCase := noteuc.New(noteRepo, pinRepo)
	planUseCase := planuc.New(persistence.NewPlanRepository(db))
	planMemberUseCase := planmemberuc.New(persistence.NewPlanMemberRepository(db))
	userUseCase := useruc.New(
		persistence.NewUserRepository(db),
		persistence.NewSessionRepository(db),
		persistence.NewLoginOTPRepository(db),
		notification.NewLogEmailSender(),
	)

	planHandler := handler.NewPlanHandler(planUseCase, pinUseCase, noteUseCase)
	pinHandler := handler.NewPinHandler(pinUseCase)
	noteHandler := handler.NewNoteHandler(noteUseCase)
	spotHandler := handler.NewSpotHandler(spotUseCase)
	authHandler := handler.NewAuthHandler(userUseCase, isDev)
	countryGuideHandler := handler.NewCountryGuideHandler(countryguideuc.New(persistence.NewCountryGuideRepository(db)))
	planMemberHandler := handler.NewPlanMemberHandler(planMemberUseCase)

	authenticate := middleware.Authenticate(userUseCase)
	requireSelf := middleware.RequireSelf("id")
	requirePlanMember := middleware.RequirePlanMember(planMemberUseCase, middleware.PlanIDFromURLParam("plan_id"))
	requirePlanMemberByShareToken := middleware.RequirePlanMember(planMemberUseCase, planIDFromShareToken(planUseCase))

	mux := chi.NewRouter()
	mux.Use(chimiddleware.Logger)
	mux.Use(chimiddleware.Recoverer)
	mux.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	mux.Route("/api/v1", func(r chi.Router) {
		// Public: no session required.
		r.Get("/health", handler.Health)
		r.Get("/spots/search", spotHandler.Search)
		r.Get("/country-guides", countryGuideHandler.List)
		r.Get("/country-guides/{code}", countryGuideHandler.GetByCode)
		r.Post("/user/register", authHandler.Register)
		r.Post("/login", authHandler.LoginStart)
		r.Post("/login/verify", authHandler.LoginVerify)
		r.Post("/logout", authHandler.Logout)

		// Authenticated: a valid session cookie is required.
		r.Group(func(r chi.Router) {
			r.Use(authenticate)

			r.Get("/user/me", authHandler.Me)

			// Self only: {id} must be the authenticated user.
			r.With(requireSelf).Get("/user/{id}", authHandler.GetByID)
			r.With(requireSelf).Patch("/user/{id}", authHandler.Update)
			r.With(requireSelf).Delete("/user/{id}", authHandler.Delete)
			r.With(requireSelf).Get("/user/{id}/plans", planHandler.ListForUser)

			// Any authenticated user: creating a plan, and reading one via
			// its share link.
			r.Post("/plans", planHandler.Create)
			r.Get("/plans/{share_token}", planHandler.GetByShareToken)

			// Plan members only.
			r.With(requirePlanMemberByShareToken).Post("/plans/{share_token}/publish", planHandler.Publish)

			r.Group(func(r chi.Router) {
				r.Use(requirePlanMember)

				r.Get("/plans/{plan_id}/pins", pinHandler.List)
				r.Post("/plans/{plan_id}/pins", pinHandler.Create)
				r.Patch("/plans/{plan_id}/pins/{pin_id}", pinHandler.Update)
				r.Delete("/plans/{plan_id}/pins/{pin_id}", pinHandler.Delete)

				r.Post("/plans/{plan_id}/pins/{pin_id}/notes", noteHandler.Create)
				r.Patch("/plans/{plan_id}/pins/{pin_id}/notes/{note_id}", noteHandler.Update)
				r.Delete("/plans/{plan_id}/pins/{pin_id}/notes/{note_id}", noteHandler.Delete)

				r.Post("/plans/{plan_id}/members", planMemberHandler.Add)
				r.Get("/plans/{plan_id}/members", planMemberHandler.List)
				r.Delete("/plans/{plan_id}/members/{user_id}", planMemberHandler.Remove)
			})
		})
	})

	return mux
}

// planIDFromShareToken resolves the plan targeted by a /plans/{share_token}
// route, so membership can be checked for share-token addressed actions.
func planIDFromShareToken(planUseCase *planuc.UseCase) middleware.PlanIDResolver {
	return func(req *http.Request) (uuid.UUID, error) {
		plan, err := planUseCase.GetPlanByShareToken(req.Context(), chi.URLParam(req, "share_token"))
		if errors.Is(err, plandomain.ErrNotFound) {
			return uuid.Nil, middleware.ErrPlanNotFound
		}
		if err != nil {
			return uuid.Nil, err
		}
		return plan.ID, nil
	}
}
