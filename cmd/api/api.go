package main

import (
	"context"
	"errors"
	"expvar"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Fuwad13/snipr/docs"
	"github.com/Fuwad13/snipr/internal/auth"
	"github.com/Fuwad13/snipr/internal/clicks"
	"github.com/Fuwad13/snipr/internal/config"
	"github.com/Fuwad13/snipr/internal/db/cache"
	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
	"github.com/Fuwad13/snipr/internal/httpx"
	"github.com/Fuwad13/snipr/internal/links"
	"github.com/Fuwad13/snipr/internal/ratelimiter"
	"github.com/Fuwad13/snipr/internal/users"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"go.uber.org/zap"
)

type application struct {
	mux         http.Handler
	logger      *zap.SugaredLogger
	db          *pgxpool.Pool
	validate    *validator.Validate
	rateLimiter ratelimiter.RateLimiter
	env         string
	cacheClient cache.CacheClient
}

func newApplication(cfg *config.AppConfig, logger *zap.SugaredLogger, db *pgxpool.Pool, validate *validator.Validate, rateLimiter ratelimiter.RateLimiter, cacheClient cache.CacheClient) *application {
	return &application{
		logger:      logger,
		db:          db,
		validate:    validate,
		rateLimiter: rateLimiter,
		env:         cfg.Env,
		cacheClient: cacheClient,
	}
}

func (app *application) mount(jwtAuth *auth.JWTAuthenticator, rl ratelimiter.RateLimiter) {
	r := chi.NewRouter()
	// TODO: organize routers
	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromXFF("127.0.0.1/32", "::1/128"))
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(httpx.RateLimiterMiddleware(rl))
	allowedOrigins := config.GetStringArray("CORS_ALLOWED_ORIGINS", []string{config.GetString("FRONTEND_URL", "http://localhost:8080")})
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Use(middleware.Timeout(60 * time.Second))
	queries := repo.New(app.db)
	userService := users.NewUserService(users.NewUserRepository(queries))
	userHandler := users.NewUserHandler(userService, app.validate, app.logger)
	authService := auth.NewAuthService(auth.NewAuthRepository(queries), jwtAuth)
	authHander := auth.NewAuthHandler(authService, app.validate, app.logger)
	clickService := clicks.NewClickService(clicks.NewClickRepository(queries))
	clickHandler := clicks.NewClickHandler(clickService, app.logger)
	linkService := links.NewLinkService(links.NewLinkRepository(queries, app.cacheClient))
	linkHandler := links.NewLinkHandler(linkService, clickService, app.validate, app.logger)

	r.Get("/{shortCode}", linkHandler.Redirect)

	r.Route("/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("all good"))
		})
		r.With(httpx.JWTAuthMiddleware(authService)).Get("/debug/vars", expvar.Handler().ServeHTTP)
		r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("doc.json")))
		r.With(httpx.JWTAuthMiddleware(authService)).Get("/users", userHandler.GetUsers)
		// r.Post("/users", userHandler.CreateUser)
		r.Post("/sign-up", authHander.SignUpUser)
		r.Post("/sign-in", authHander.SignInUser)

		r.With(httpx.JWTAuthMiddleware(authService)).Get("/analytics", clickHandler.GetUserAnalytics)

		r.Route("/links", func(r chi.Router) {
			r.With(httpx.OptionalJWTAuthMiddleware(authService)).Post("/shorten", linkHandler.ShortenLink)
			r.Group(func(r chi.Router) {
				r.Use(httpx.JWTAuthMiddleware(authService))
				r.Get("/", linkHandler.GetLinks)
				r.Get("/{id}", linkHandler.GetLink)
				r.Patch("/{id}", linkHandler.UpdateLink)
				r.Patch("/{id}/status", linkHandler.SetLinkStatus)
				r.Delete("/{id}", linkHandler.DeleteLink)
				r.Get("/{id}/clicks", clickHandler.GetLinkClicks)
				r.Get("/{id}/analytics", clickHandler.GetLinkAnalytics)
			})
		})
	})
	app.mux = r
}

func (app *application) run(cfg *config.AppConfig) error {

	docs.SwaggerInfo.Version = cfg.ApiVersion
	docs.SwaggerInfo.Host = cfg.ApiURL
	docs.SwaggerInfo.BasePath = "/v1"

	srv := http.Server{
		Addr:         cfg.Addr,
		Handler:      app.mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	shutdown := make(chan error)

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		app.logger.Infow("signal caught", "signal", s.String())

		shutdown <- srv.Shutdown(ctx)
	}()
	app.logger.Infow("Server is listening", "addr", cfg.Addr)

	err := srv.ListenAndServe()

	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	err = <-shutdown

	if err != nil {
		return err
	}

	app.logger.Infow("server has stopped", "addr", cfg.Addr, "env", cfg.Env)
	return nil
}
