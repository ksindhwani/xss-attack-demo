package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	"github.com/ksindhwani/xss/backend/internal/config"
	appdb "github.com/ksindhwani/xss/backend/internal/db"
	"github.com/ksindhwani/xss/backend/internal/handlers"
	"github.com/ksindhwani/xss/backend/internal/middleware"
	"github.com/ksindhwani/xss/backend/internal/vulnlab"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := appdb.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	if err := appdb.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	if err := appdb.Seed(ctx, pool, cfg); err != nil {
		log.Fatalf("seed: %v", err)
	}

	flags := vulnlab.NewStore(pool)
	if err := flags.Load(ctx); err != nil {
		log.Fatalf("load vuln flags: %v", err)
	}

	authH := &handlers.AuthHandler{Pool: pool, JWTSecret: cfg.JWTSecret}
	hotelH := &handlers.HotelHandler{Pool: pool}
	reviewH := &handlers.ReviewHandler{Pool: pool}
	adminH := &handlers.AdminHandler{Pool: pool, Flags: flags}
	flagH := &handlers.VulnFlagHandler{Flags: flags}
	searchH := &handlers.SearchHandler{Pool: pool}
	cspH := &handlers.CSPDemoHandler{Flags: flags}

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}))
	r.Use(middleware.SecurityHeaders(flags))

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/register", authH.Register)
		r.Post("/auth/login", authH.Login)

		r.Get("/hotels", hotelH.List)
		r.Get("/hotels/{id}", hotelH.Get)
		r.Get("/hotels/{id}/reviews", reviewH.ListForHotel)

		r.Get("/search", searchH.Search)
		r.Get("/vuln-flags", flagH.List)

		r.Get("/csp-demo/page", cspH.Page)
		r.Get("/csp-demo/jsonp", cspH.JSONP)

		r.Get("/users/{id}/public", func(w http.ResponseWriter, req *http.Request) {
			authH.GetUserPublic(w, req, chi.URLParam(req, "id"))
		})

		r.Post("/reviews/{id}/report", reviewH.Report)

		// Authenticated routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth(cfg.JWTSecret))

			r.Get("/auth/me", authH.Me)
			r.Put("/auth/profile", authH.UpdateProfile)

			r.Post("/hotels/{id}/reviews", reviewH.Create)
			r.Get("/reviews/mine", reviewH.Mine)
			r.Delete("/reviews/{id}", reviewH.Delete)

			// Admin-only routes
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAdmin)

				r.Get("/admin/reviews", adminH.AllReviews)
				r.Delete("/admin/reviews/{id}", adminH.DeleteReview)
				r.Get("/admin/export", adminH.ExportHTML)

				r.Put("/admin/vuln-flags/{key}", flagH.Set)
			})
		})
	})

	log.Printf("backend listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
