package main

import (
	"context"
	"time"

	"github.com/Fuwad13/snipr/internal/auth"
	"github.com/Fuwad13/snipr/internal/config"
	"github.com/Fuwad13/snipr/internal/db/cache"
	"github.com/Fuwad13/snipr/internal/jsonx"
	"github.com/Fuwad13/snipr/internal/ratelimiter"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

//	@title			SNIPR API
//	@description	API for SNIPR URL shortener service

//	@contact.name	SNIPR API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	sniprurl@gmail.com

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

//	@BasePath	/v1

// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Type "Bearer" followed by a space and JWT token.
func main() {
	ctx := context.Background()

	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	if err := godotenv.Load(); err != nil {
		logger.Warnf("Error Loading .env file: %s", err.Error())
	}

	appCfg := config.NewAppConfig()
	dbCfg := config.NewDBConfig()
	jwtCfg := config.NewJWTConfig()
	if jwtCfg.Secret == "" {
		logger.Fatalw("JWT_SECRET is not set; refusing to start")
	}
	rlCfg := config.NewRateLimiterConfig()
	redisCfg := config.NewRedisConfig()

	poolCfg, err := pgxpool.ParseConfig(dbCfg.DSN)
	if err != nil {
		logger.Fatalw("Unable to parse database config", "error", err)
	}

	poolCfg.MaxConns = 25
	poolCfg.MinConns = 5
	poolCfg.MaxConnLifetime = time.Hour
	poolCfg.MaxConnIdleTime = 30 * time.Minute
	poolCfg.HealthCheckPeriod = 1 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		logger.Fatalw("Unable to create database connection pool", "error", err)
	}
	defer pool.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)
	defer cancelPing()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		logger.Fatalw("Unable to ping database", "error", err)
	}
	logger.Infow("Connected to database pool.")

	var cacheClient cache.CacheClient = &cache.NoOpCacheClient{}
	if redisCfg.Enabled {
		cacheClient, err = cache.NewRedisClient(redisCfg.DSN)
		if err != nil {
			logger.Warnw("Unable to connect to redis, continuing without cache", "error", err)
		} else {
			defer cacheClient.Close()
			logger.Infow("Connected to redis.")
		}
	}

	jwtAuth := auth.NewJWTAuthenticator(jwtCfg.Secret, jwtCfg.Audience, jwtCfg.Issuer, jwtCfg.Expiry)
	var rateLim ratelimiter.RateLimiter
	if rlCfg.Enabled {
		rateLim = ratelimiter.NewFixedWindowRateLimiter(rlCfg.RequestPerTimeFrame, rlCfg.TimeFrame)
	}

	app := newApplication(
		appCfg,
		logger,
		pool,
		jsonx.NewValidator(),
		rateLim,
		cacheClient,
	)

	app.mount(jwtAuth, rateLim)

	if err := app.run(appCfg); err != nil {
		logger.Fatalw("Failed to start server", "error", err)
	}
}
