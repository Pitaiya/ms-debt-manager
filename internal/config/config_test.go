package config

import (
	"strings"
	"testing"
)

func validEnv() map[string]string {
	return map[string]string{
		"HTTP_ADDR":            ":9090",
		"DATABASE_URL":         "postgres://debt:db-password@localhost:5432/debt_manager?sslmode=disable",
		"S3_ENDPOINT":          "http://localhost:8333",
		"S3_REGION":            "us-east-1",
		"S3_BUCKET":            "debt-reports",
		"S3_ACCESS_KEY_ID":     "local-access-key",
		"S3_SECRET_ACCESS_KEY": "s3-secret-value",
		"S3_FORCE_PATH_STYLE":  "true",
	}
}

func getenv(env map[string]string) func(string) string {
	return func(name string) string { return env[name] }
}

func TestLoadValid(t *testing.T) {
	cfg, err := Load(getenv(validEnv()))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := Config{
		HTTPAddr:    ":9090",
		DatabaseURL: "postgres://debt:db-password@localhost:5432/debt_manager?sslmode=disable",
		S3: S3{
			Endpoint:        "http://localhost:8333",
			Region:          "us-east-1",
			Bucket:          "debt-reports",
			AccessKeyID:     "local-access-key",
			SecretAccessKey: "s3-secret-value",
			ForcePathStyle:  true,
		},
	}
	if cfg != want {
		t.Errorf("Load = %+v, want %+v", cfg, want)
	}
}

func TestLoadDefaults(t *testing.T) {
	env := validEnv()
	delete(env, "HTTP_ADDR")
	delete(env, "S3_FORCE_PATH_STYLE")

	cfg, err := Load(getenv(env))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTPAddr != DefaultHTTPAddr {
		t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, DefaultHTTPAddr)
	}
	if cfg.S3.ForcePathStyle {
		t.Error("ForcePathStyle = true, want false by default")
	}
}

func TestLoadReportsEveryMissingVariable(t *testing.T) {
	_, err := Load(getenv(map[string]string{"S3_REGION": "   "}))
	if err == nil {
		t.Fatal("Load accepted an empty environment")
	}
	for _, name := range []string{
		"DATABASE_URL", "S3_ENDPOINT", "S3_REGION", "S3_BUCKET", "S3_ACCESS_KEY_ID", "S3_SECRET_ACCESS_KEY",
	} {
		if !strings.Contains(err.Error(), name+" is required") {
			t.Errorf("error does not report %s:\n%v", name, err)
		}
	}
	if strings.Contains(err.Error(), "HTTP_ADDR") {
		t.Errorf("HTTP_ADDR is optional but was reported:\n%v", err)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name, variable, value, want string
	}{
		{"path style not a boolean", "S3_FORCE_PATH_STYLE", "sometimes", "S3_FORCE_PATH_STYLE must be true or false"},
		{"database URL with another scheme", "DATABASE_URL", "mysql://debt:db-password@localhost/debt", "DATABASE_URL must use the postgres or postgresql scheme"},
		{"database URL without host", "DATABASE_URL", "debt_manager", "DATABASE_URL must be a URL with a host"},
		{"endpoint without scheme", "S3_ENDPOINT", "localhost:8333", "S3_ENDPOINT must"},
		{"endpoint with another scheme", "S3_ENDPOINT", "ftp://localhost:8333", "S3_ENDPOINT must use the http or https scheme"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := validEnv()
			env[tt.variable] = tt.value
			_, err := Load(getenv(env))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Load error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestLoadNeverEchoesSecrets(t *testing.T) {
	env := validEnv()
	env["DATABASE_URL"] = "mysql://debt:db-password@localhost/debt"
	env["S3_FORCE_PATH_STYLE"] = "s3-secret-value"

	_, err := Load(getenv(env))
	if err == nil {
		t.Fatal("Load accepted invalid values")
	}
	for _, secret := range []string{"db-password", "s3-secret-value"} {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("error message contains %q:\n%v", secret, err)
		}
	}
}
