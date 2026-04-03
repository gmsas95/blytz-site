package config

import "os"

type Config struct {
	AppEnv               string
	HTTPAddr             string
	DatabaseURL          string
	BaseDomain           string
	StripeWebhookSecret  string
	CloudflareAPIToken   string
	CloudflareAccountID  string
	CloudflareZoneID     string
	CloudflareAPIBaseURL string
}

func Load() Config {
	return Config{
		AppEnv:               getenv("APP_ENV", "development"),
		HTTPAddr:             getenv("HTTP_ADDR", ":8080"),
		DatabaseURL:          getenv("DATABASE_URL", ""),
		BaseDomain:           getenv("BASE_DOMAIN", "blytz.site"),
		StripeWebhookSecret:  getenv("STRIPE_WEBHOOK_SECRET", ""),
		CloudflareAPIToken:   getenv("CLOUDFLARE_API_TOKEN", ""),
		CloudflareAccountID:  getenv("CLOUDFLARE_ACCOUNT_ID", ""),
		CloudflareZoneID:     getenv("CLOUDFLARE_ZONE_ID", ""),
		CloudflareAPIBaseURL: getenv("CLOUDFLARE_API_BASE_URL", "https://api.cloudflare.com/client/v4"),
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
