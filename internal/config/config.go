package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh konfigurasi runtime aplikasi go-srikandi.
type Config struct {
	Port          string
	AdminUsername string
	AdminPassword string
	Timezone      string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	EncryptionKey     string
	InternalAPISecret string

	WAURL    string
	WASecret string
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

// Load membaca .env (jika ada) dan environment variables.
func Load() (*Config, error) {
	_ = godotenv.Load()
	_ = godotenv.Load("infra/.env")

	cfg := &Config{
		Port:          env("PORT", "8080"),
		AdminUsername: env("ADMIN_USERNAME", "admin"),
		AdminPassword: env("ADMIN_PASSWORD", "admin123"),
		Timezone:      env("TZ", "Asia/Makassar"),

		DBHost:     env("DB_HOST", "localhost"),
		DBPort:     env("DB_PORT", "5432"),
		DBUser:     env("DB_USER", "postgres"),
		DBPassword: env("DB_PASSWORD", "postgres"),
		DBName:     env("DB_NAME", "srikandi_db"),
		DBSSLMode:  env("DB_SSLMODE", "disable"),

		EncryptionKey:     env("ENCRYPTION_KEY", ""),
		InternalAPISecret: env("INTERNAL_API_SECRET", ""),

		WAURL:    strings.TrimRight(env("WA_URL", "http://wa_gateway:8080"), "/"),
		WASecret: env("WA_SECRET", ""),
	}

	if len(cfg.EncryptionKey) < 16 {
		return nil, errors.New("ENCRYPTION_KEY wajib diisi minimal 16 karakter (disarankan: openssl rand -hex 32)")
	}
	return cfg, nil
}
