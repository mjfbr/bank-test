package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment        string
	ProjectID          string
	PrivateKeyPath     string
	HTTPPort           string
	DatabaseURL        string
	InvoiceMinPerBatch int
	InvoiceMaxPerBatch int
	InvoiceInterval    time.Duration
	InvoiceTotalDur    time.Duration
}

// Load reads .env (optional) and returns the validated config.
func Load() (*Config, error) {
	_ = godotenv.Load() // ignora se não existir

	cfg := &Config{
		Environment:    getEnv("STARKBANK_ENVIRONMENT", "sandbox"),
		ProjectID:      os.Getenv("STARKBANK_PROJECT_ID"),
		PrivateKeyPath: getEnv("STARKBANK_PRIVATE_KEY_PATH", "./keys/privateKey.pem"),
		HTTPPort:       getEnv("HTTP_PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
	}

	var err error
	if cfg.InvoiceMinPerBatch, err = getEnvInt("INVOICE_MIN_PER_BATCH", 8); err != nil {
		return nil, err
	}
	if cfg.InvoiceMaxPerBatch, err = getEnvInt("INVOICE_MAX_PER_BATCH", 12); err != nil {
		return nil, err
	}
	if cfg.InvoiceInterval, err = getEnvDuration("INVOICE_INTERVAL", 3*time.Hour); err != nil {
		return nil, err
	}
	if cfg.InvoiceTotalDur, err = getEnvDuration("INVOICE_TOTAL_DURATION", 24*time.Hour); err != nil {
		return nil, err
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.ProjectID == "" {
		return errors.New("STARKBANK_PROJECT_ID é obrigatório")
	}
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL é obrigatório")
	}
	if c.InvoiceMinPerBatch <= 0 || c.InvoiceMaxPerBatch < c.InvoiceMinPerBatch {
		return errors.New("INVOICE_MIN/MAX_PER_BATCH inválidos")
	}
	if _, err := os.Stat(c.PrivateKeyPath); err != nil {
		return fmt.Errorf("chave privada não encontrada em %s: %w", c.PrivateKeyPath, err)
	}
	return nil
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getEnvInt(k string, def int) (int, error) {
	v := os.Getenv(k)
	if v == "" {
		return def, nil
	}
	return strconv.Atoi(v)
}

func getEnvDuration(k string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(k)
	if v == "" {
		return def, nil
	}
	return time.ParseDuration(v)
}
