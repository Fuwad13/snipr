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
	apiURL := GetString("FRONTEND_URL", "http://localhost:8080")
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
	dsn := GetString("GOOSE_DBSTRING", "host=localhost port=5432 user=postgres password=postgres dbname=snip sslmode=disable")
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
	return &JWTConfig{
		Secret:   GetString("JWT_SECRET", ""),
		Audience: GetString("JWT_AUDIENCE", "snip"),
		Issuer:   GetString("JWT_ISSUER", "snip"),
		Expiry:   expiry,
	}
}
