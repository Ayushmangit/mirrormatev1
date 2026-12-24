package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/Ayushmangit/mirrormatev1/internal/env"
	"github.com/Ayushmangit/mirrormatev1/internal/service"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
	"github.com/Ayushmangit/mirrormatev1/internal/store/cachex"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type application struct {
	config        config
	store         store.Storage
	service       service.Service
	cache         cachex.Storage
	authenticator auth.Authenticator
	logger        *slog.Logger
}

type config struct {
	addr  string
	db    dbConfig
	env   string
	auth  service.AuthConfig
	redis redisConfig
}

type dbConfig struct {
	dsn             string
	maxIdleConns    int
	maxOpenConns    int
	maxConnIdleTime string
}

type redisConfig struct {
	addr    string
	db      int
	pw      string
	enabled bool
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{env.GetString("CORS_ALLOWED_ORIGINS", "http://localhost:5173")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/v1", func(r chi.Router) {
		// Users
		r.Route("/users", func(r chi.Router) {
			r.Post("/", app.registerUserHandler)
			r.Post("/login", app.loginUserHandler)

			// Public employment history
			r.Get("/{handle}/employments", app.listEmploymentsHandler)

			// Authenticated user routes
			r.Group(func(r chi.Router) {
				r.Use(app.AuthTokenMiddleware)

				r.Get("/search", app.searchUsersHandler)
				r.Get("/me", app.getMeHandler)

				r.Get("/me/career-preferences", app.getCareerPreferenceHandler)
				r.Put("/me/career-preferences", app.saveCareerPreferenceHandler)
			})

			// Authenticated profile routes
			r.Route("/{handle}", func(r chi.Router) {
				r.Use(app.AuthTokenMiddleware)

				r.Get("/posts", app.listUserPostsHandler)
				r.Put("/follow", app.followUserHandler)
				r.Delete("/follow", app.unfollowUserHandler)
			})
		})

		// Companies
		r.Route("/companies", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)

			r.Post("/", app.createCompanyHandler)
			r.Get("/search", app.searchCompaniesHandler)
		})

		// Employment management
		r.Route("/employments", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)

			r.Post("/", app.createEmploymentHandler)
			r.Get("/{employmentID}", app.getEmploymentHandler)
			r.Put("/{employmentID}", app.updateEmploymentHandler)
			r.Delete("/{employmentID}", app.deleteEmploymentHandler)
		})

		// Posts
		r.Route("/posts", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)
			r.Get("/", app.listDiscoverPostsHandler)
			r.Post("/", app.createPostHandler)

			r.Put("/{postID}", app.updatePostHandler)
		})

		// Skills
		r.Route("/skills", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)

			r.Get("/", app.getSkillsHandler)
			r.Put("/", app.updateSkillsHandler)
		})

		// Education
		r.Route("/education", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)

			r.Get("/", app.listEducationHandler)
			r.Post("/", app.createEducationHandler)
			r.Put("/{educationID}", app.updateEducationHandler)
		})

		// Feed
		r.Route("/feed", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)

			r.Get("/", app.listFeedHandler)
		})
	})

	return r
}

func (app *application) run(ctx context.Context, mux http.Handler) error {
	srv := &http.Server{
		Addr:              app.config.addr,
		Handler:           mux,
		WriteTimeout:      5 * time.Second,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)

	go func() {
		app.logger.Info("Server is listening", "port", app.config.addr)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}

	case <-ctx.Done():
		app.logger.Info("Shutdown signal received")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			app.logger.Error("Graceful shutdown failed", "error", err)

			if closeErr := srv.Close(); closeErr != nil {
				return errors.Join(err, closeErr)
			}

			return err
		}

		app.logger.Info("Server stopped gracefully")
	}

	return nil
}
