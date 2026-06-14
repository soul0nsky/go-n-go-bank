// Package config читает конфигурацию из переменных окружения (с подхватом .env локально).
// Секреты (JWT, HMAC, PGP, DSN) берутся только из окружения, в коде не хранятся.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string
	DBDSN   string

	JWTSecret string
	JWTTTL    time.Duration

	PGPPrivateKeyPath string
	PGPPublicKeyPath  string
	PGPPassphrase     string
	HMACSecret        string

	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string

	CBRMargin       float64
	CBRFallbackRate float64
	LogLevel        string

	SchedulerInterval time.Duration
}

// Load читает .env (если есть) и переменные окружения. Обязательные секреты,
// если не заданы, приводят к ошибке - падаем на старте, а не в рантайме.
func Load() (*Config, error) {
	// .env не обязателен (в проде используются реальные env) - ошибку игнорируем.
	_ = godotenv.Load()

	cfg := &Config{
		AppPort:           envOr("APP_PORT", "8080"),
		DBDSN:             os.Getenv("DB_DSN"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		JWTTTL:            24 * time.Hour,
		PGPPrivateKeyPath: envOr("PGP_PRIVATE_KEY_PATH", "./secrets/private.asc"),
		PGPPublicKeyPath:  envOr("PGP_PUBLIC_KEY_PATH", "./secrets/public.asc"),
		PGPPassphrase:     os.Getenv("PGP_PASSPHRASE"),
		HMACSecret:        os.Getenv("HMAC_SECRET"),
		SMTPHost:          os.Getenv("SMTP_HOST"),
		SMTPPort:          envInt("SMTP_PORT", 587),
		SMTPUser:          os.Getenv("SMTP_USER"),
		SMTPPass:          os.Getenv("SMTP_PASS"),
		CBRMargin:         envFloat("CBR_MARGIN", 5),
		CBRFallbackRate:   envFloat("CBR_FALLBACK_RATE", 16),
		LogLevel:          envOr("LOG_LEVEL", "info"),
		SchedulerInterval: envDuration("SCHEDULER_INTERVAL", 12*time.Hour),
	}

	var missing []string
	if cfg.DBDSN == "" {
		missing = append(missing, "DB_DSN")
	}
	if cfg.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if cfg.HMACSecret == "" {
		missing = append(missing, "HMAC_SECRET")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("не заданы обязательные переменные окружения: %v", missing)
	}
	return cfg, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func envFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}
