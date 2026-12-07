// Package config reads the service configuration from environment variables.
//
// Error messages name the variables but never echo their values: DATABASE_URL and
// S3_SECRET_ACCESS_KEY carry credentials.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// DefaultHTTPAddr is used when HTTP_ADDR is not set.
const DefaultHTTPAddr = ":8080"

// Config is the service configuration.
type Config struct {
	HTTPAddr    string
	DatabaseURL string
	S3          S3
}

// S3 locates the bucket for raw scan reports: SeaweedFS locally, Cloudflare R2 in production.
type S3 struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	ForcePathStyle  bool
}

// Load builds the configuration from getenv, usually os.Getenv.
// It reports every missing or invalid variable in one error.
func Load(getenv func(string) string) (Config, error) {
	r := reader{getenv: getenv}

	cfg := Config{
		HTTPAddr:    r.optional("HTTP_ADDR", DefaultHTTPAddr),
		DatabaseURL: r.required("DATABASE_URL"),
		S3: S3{
			Endpoint:        r.required("S3_ENDPOINT"),
			Region:          r.required("S3_REGION"),
			Bucket:          r.required("S3_BUCKET"),
			AccessKeyID:     r.required("S3_ACCESS_KEY_ID"),
			SecretAccessKey: r.required("S3_SECRET_ACCESS_KEY"),
		},
	}
	cfg.S3.ForcePathStyle = r.boolean("S3_FORCE_PATH_STYLE", false)

	r.checkURL("DATABASE_URL", cfg.DatabaseURL, "postgres", "postgresql")
	r.checkURL("S3_ENDPOINT", cfg.S3.Endpoint, "http", "https")

	if err := errors.Join(r.problems...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

type reader struct {
	getenv   func(string) string
	problems []error
}

func (r *reader) value(name string) string {
	return strings.TrimSpace(r.getenv(name))
}

func (r *reader) required(name string) string {
	v := r.value(name)
	if v == "" {
		r.problems = append(r.problems, fmt.Errorf("%s is required", name))
	}
	return v
}

func (r *reader) optional(name, fallback string) string {
	if v := r.value(name); v != "" {
		return v
	}
	return fallback
}

func (r *reader) boolean(name string, fallback bool) bool {
	v := r.value(name)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		r.problems = append(r.problems, fmt.Errorf("%s must be true or false", name))
		return fallback
	}
	return b
}

// checkURL validates a URL that was already read. An empty value was reported as missing.
func (r *reader) checkURL(name, raw string, schemes ...string) {
	if raw == "" {
		return
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		r.problems = append(r.problems, fmt.Errorf("%s must be a URL with a host", name))
		return
	}
	for _, s := range schemes {
		if u.Scheme == s {
			return
		}
	}
	r.problems = append(r.problems, fmt.Errorf("%s must use the %s scheme", name, strings.Join(schemes, " or ")))
}
