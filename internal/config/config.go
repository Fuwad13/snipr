package config

import (
	"time"
)

type AppConfig struct {
	Addr       string
	Env        string
	ApiURL     string
	ApiVersion string
}

func NewAppConfig() *AppConfig {
	addr := GetString("ADDR", ":8080")
	env := GetString("ENV", "dev")
	apiURL := GetString("EXTERNAL_URL", "localhost:8080")
	apiVersion := GetString("API_VERSION", "1.0.0")
	return &AppConfig{
		Addr:       addr,
		Env:        env,
		ApiURL:     apiURL,
		ApiVersion: apiVersion,
	}
}

type DBConfig struct {
	DSN string
}

func NewDBConfig() *DBConfig {
	dsn := GetString("GOOSE_DBSTRING", "host=localhost port=5432 user=postgres password=postgres dbname=snipr sslmode=disable")
	return &DBConfig{
		DSN: dsn,
	}
}

type JWTConfig struct {
	Secret   string
	Audience string
	Issuer   string
	Expiry   time.Duration
}

func NewJWTConfig() *JWTConfig {
	expiry, err := time.ParseDuration(GetString("JWT_EXPIRY", "48h"))
	if err != nil {
		expiry = time.Hour * 24 * 2
	}
	secret := GetString("JWT_SECRET", "")
	audience := GetString("JWT_AUDIENCE", "snipr")
	issuer := GetString("JWT_ISSUER", "snipr")
	return &JWTConfig{
		Secret:   secret,
		Audience: audience,
		Issuer:   issuer,
		Expiry:   expiry,
	}
}

type RateLimiterConfig struct {
	RequestPerTimeFrame int
	TimeFrame           time.Duration
	Enabled             bool
}

func NewRateLimiterConfig() *RateLimiterConfig {
	rqpf := GetInt("RATELIMITER_REQUESTS_PER_TIME_FRAME", 100)

	timeFrame, err := time.ParseDuration(GetString("RATELIMITER_TIMEFRAME", "1m"))
	enabled := GetBool("RATELIMITER_ENABLED", true)
	if err != nil {
		timeFrame = time.Minute * 1
	}
	return &RateLimiterConfig{
		RequestPerTimeFrame: rqpf,
		TimeFrame:           timeFrame,
		Enabled:             enabled,
	}
}

type RedisConfig struct {
	DSN     string
	Enabled bool
}

func NewRedisConfig() *RedisConfig {
	dsn := GetString("REDIS_DSN", "redis://default:pass@localhost:6379/0?protocol=3")
	enabled := GetBool("REDIS_ENABLED", false)
	return &RedisConfig{
		DSN:     dsn,
		Enabled: enabled,
	}
}
