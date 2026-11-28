package router

import (
	"database/sql"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/way-station/Trabelle/internal/handler"
	"github.com/way-station/Trabelle/internal/infrastructure/external"
	"github.com/way-station/Trabelle/internal/infrastructure/notification"
	"github.com/way-station/Trabelle/internal/infrastructure/persistence"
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
	noteUseCase := noteuc.New(noteRepo)

	planHandler := handler.NewPlanHandler(planuc.New(persistence.NewPlanRepository(db)), pinUseCase, noteUseCase)
	pinHandler := handler.NewPinHandler(pinUseCase)
	noteHandler := handler.NewNoteHandler(noteUseCase)
	spotHandler := handler.NewSpotHandler(spotUseCase)
	authHandler := handler.NewAuthHandler(useruc.New(
		persistence.NewUserRepository(db),
		persistence.NewSessionRepository(db),
		persistence.NewLoginOTPRepository(db),
		notification.NewLogEmailSender(),
	), isDev)
	countryGuideHandler := handler.NewCountryGuideHandler(countryguideuc.New(persistence.NewCountryGuideRepository(db)))
	planMemberHandler := handler.NewPlanMemberHandler(planmemberuc.New(persistence.NewPlanMemberRepository(db)))

	mux := chi.NewRouter()
	mux.Use(middleware.Logger)
	mux.Use(middleware.Recoverer)
	mux.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	mux.Get("/health", handler.Health)

	mux.Get("/spots/search", spotHandler.Search)

	mux.Post("/plans", planHandler.Create)
	mux.Get("/plans/{share_token}", planHandler.GetByShareToken)

	mux.Get("/plans/{plan_id}/pins", pinHandler.List)
	mux.Post("/plans/{plan_id}/pins", pinHandler.Create)
	mux.Patch("/plans/{plan_id}/pins/{pin_id}", pinHandler.Update)
	mux.Delete("/plans/{plan_id}/pins/{pin_id}", pinHandler.Delete)

	mux.Post("/plans/{plan_id}/pins/{pin_id}/notes", noteHandler.Create)
	mux.Patch("/plans/{plan_id}/pins/{pin_id}/notes/{note_id}", noteHandler.Update)
	mux.Delete("/plans/{plan_id}/pins/{pin_id}/notes/{note_id}", noteHandler.Delete)

	mux.Route("/api/v1", func(r chi.Router) {
		r.Post("/user/register", authHandler.Register)
		r.Get("/user/{id}", authHandler.GetByID)
		r.Patch("/user/{id}", authHandler.Update)
		r.Delete("/user/{id}", authHandler.Delete)

		r.Post("/login", authHandler.LoginStart)
		r.Post("/login/verify", authHandler.LoginVerify)
		r.Post("/logout", authHandler.Logout)
		r.Get("/user/me", authHandler.Me)
		r.Get("/user/{id}/plans", planHandler.ListForUser)

		r.Post("/plans/{share_token}/publish", planHandler.Publish)

		r.Get("/country-guides", countryGuideHandler.List)
		r.Get("/country-guides/{code}", countryGuideHandler.GetByCode)

		r.Post("/plans/{plan_id}/members", planMemberHandler.Add)
		r.Get("/plans/{plan_id}/members", planMemberHandler.List)
		r.Delete("/plans/{plan_id}/members/{user_id}", planMemberHandler.Remove)
	})

	return mux
}
