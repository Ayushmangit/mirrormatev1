package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/Ayushmangit/mirrormatev1/internal/env"
	"github.com/Ayushmangit/mirrormatev1/internal/service"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type application struct {
	config        config
	store         store.Storage
	service       service.Service
	authenticator auth.Authenticator
	logger        *slog.Logger
}

type config struct {
	addr string
	db   dbConfig
	env  string
	auth service.AuthConfig
}

type dbConfig struct {
	dsn             string
	maxIdleConns    int
	maxOpenConns    int
	maxConnIdleTime string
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
		r.Route("/users", func(r chi.Router) {
			r.Post("/", app.registerUserHandler)
			r.Post("/login", app.loginUserHandler)
		})
	})

	return r
}

func (app *application) run(mux http.Handler) error {
	srv := &http.Server{
		Addr:              app.config.addr,
		Handler:           mux,
		WriteTimeout:      5 * time.Second,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
	}
	app.logger.Info("Server is listening", "port", app.config.addr)
	if err := srv.ListenAndServe(); err != nil {
		return err
	}
	return nil
}
