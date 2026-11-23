package main

import (
	"net/http"
	"time"

	"github.com/Fuwad13/snip/docs"
	repo "github.com/Fuwad13/snip/internal/db/postgresql/sqlc"
	"github.com/Fuwad13/snip/internal/env"
	"github.com/Fuwad13/snip/internal/users"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"go.uber.org/zap"
)

type application struct {
	config   config
	logger   *zap.SugaredLogger
	db       *pgxpool.Pool
	validate *validator.Validate
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{env.GetString("CORS_ALLOWED_ORIGIN", "http://localhost:3000")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Use(middleware.Timeout(60 * time.Second))
	queries := repo.New(app.db)
	userService := users.NewUserService(users.NewUserRepository(queries))
	userHandler := users.NewUserHandler(userService, app.validate, app.logger)
	r.Route("/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("all good"))
		})
		r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("doc.json")))
		r.Get("/users", userHandler.GetUsers)
		r.Post("/users", userHandler.CreateUser)
	})
	return r
}

func (app *application) run(h http.Handler) error {

	docs.SwaggerInfo.Version = version
	docs.SwaggerInfo.Host = app.config.apiURL
	docs.SwaggerInfo.BasePath = "/v1"

	srv := http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	app.logger.Infow("Server is listening", "addr", app.config.addr)

	return srv.ListenAndServe()
}

type config struct {
	addr   string
	env    string
	db     dbConfig
	apiURL string
}

type dbConfig struct {
	dsn string
}
