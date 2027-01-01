package config

import (
	"os"
	"testing"
)

func TestLoadConfig_FromYAML(t *testing.T) {
	yaml := `
http:
  listen: ":9090"
lmtp:
  listen: ":8024"
socket:
  path: "/tmp/xmailman.sock"
database:
  path: "./test.db"
smtp:
  host: "mail.example.com"
  port: 587
  tls: "starttls-required"
  tls_insecure_skip_verify: true
web:
  base_url: "https://lists.example.com"
rate_limits:
  subscribe_per_hour: 10
  magic_link_per_hour: 5
  magic_link_per_ip_per_hour: 100
  posts_per_hour: 20
`
	cfg, err := LoadFromBytes([]byte(yaml))
	if err != nil {
		t.Fatalf("LoadFromBytes returned error: %v", err)
	}
	if cfg.HTTP.Listen != ":9090" {
		t.Errorf("HTTP.Listen = %q, want %q", cfg.HTTP.Listen, ":9090")
	}
	if cfg.SMTP.Host != "mail.example.com" {
		t.Errorf("SMTP.Host = %q, want %q", cfg.SMTP.Host, "mail.example.com")
	}
	if cfg.SMTP.Port != 587 {
		t.Errorf("SMTP.Port = %d, want %d", cfg.SMTP.Port, 587)
	}
	if cfg.SMTP.TLS != "starttls-required" {
		t.Errorf("SMTP.TLS = %q, want %q", cfg.SMTP.TLS, "starttls-required")
	}
	if !cfg.SMTP.TLSInsecureSkipVerify {
		t.Error("SMTP.TLSInsecureSkipVerify = false, want true")
	}
	if cfg.Web.BaseURL != "https://lists.example.com" {
		t.Errorf("Web.BaseURL = %q, want %q", cfg.Web.BaseURL, "https://lists.example.com")
	}
	if cfg.RateLimits.SubscribePerHour != 10 {
		t.Errorf("RateLimits.SubscribePerHour = %d, want %d", cfg.RateLimits.SubscribePerHour, 10)
	}
	if cfg.RateLimits.MagicLinkPerIPPerHour != 100 {
		t.Errorf("RateLimits.MagicLinkPerIPPerHour = %d, want %d", cfg.RateLimits.MagicLinkPerIPPerHour, 100)
	}
}

func TestLoadConfig_AppliesDefaults(t *testing.T) {
	cfg, err := LoadFromBytes([]byte("{}"))
	if err != nil {
		t.Fatalf("LoadFromBytes returned error: %v", err)
	}
	if cfg.HTTP.Listen != ":8080" {
		t.Errorf("default HTTP.Listen = %q, want %q", cfg.HTTP.Listen, ":8080")
	}
	if cfg.LMTP.Listen != ":8024" {
		t.Errorf("default LMTP.Listen = %q, want %q", cfg.LMTP.Listen, ":8024")
	}
	if cfg.Socket.Path != "/var/run/xmailman.sock" {
		t.Errorf("default Socket.Path = %q, want %q", cfg.Socket.Path, "/var/run/xmailman.sock")
	}
	if cfg.Database.Path != "./xmailman.db" {
		t.Errorf("default Database.Path = %q, want %q", cfg.Database.Path, "./xmailman.db")
	}
	if cfg.SMTP.Host != "localhost" {
		t.Errorf("default SMTP.Host = %q, want %q", cfg.SMTP.Host, "localhost")
	}
	if cfg.SMTP.TLS != "starttls" {
		t.Errorf("default SMTP.TLS = %q, want %q", cfg.SMTP.TLS, "starttls")
	}
	if cfg.SMTP.Port != 25 {
		t.Errorf("default SMTP.Port = %d, want %d", cfg.SMTP.Port, 25)
	}
	if cfg.RateLimits.SubscribePerHour != 5 {
		t.Errorf("default RateLimits.SubscribePerHour = %d, want %d", cfg.RateLimits.SubscribePerHour, 5)
	}
	if cfg.RateLimits.MagicLinkPerHour != 3 {
		t.Errorf("default RateLimits.MagicLinkPerHour = %d, want %d", cfg.RateLimits.MagicLinkPerHour, 3)
	}
	if cfg.RateLimits.MagicLinkPerIPPerHour != 50 {
		t.Errorf("default RateLimits.MagicLinkPerIPPerHour = %d, want %d", cfg.RateLimits.MagicLinkPerIPPerHour, 50)
	}
	if cfg.RateLimits.PostsPerHour != 10 {
		t.Errorf("default RateLimits.PostsPerHour = %d, want %d", cfg.RateLimits.PostsPerHour, 10)
	}
	if cfg.Queue.MaxRetries != 8 {
		t.Errorf("default Queue.MaxRetries = %d, want %d", cfg.Queue.MaxRetries, 8)
	}
}

func TestLoadConfig_EnvVarOverrides(t *testing.T) {
	yaml := `
http:
  listen: ":8080"
smtp:
  host: "localhost"
  port: 25
`
	os.Setenv("XMAILMAN_HTTP_LISTEN", ":3000")
	os.Setenv("XMAILMAN_SMTP_HOST", "relay.example.com")
	os.Setenv("XMAILMAN_SMTP_PORT", "587")
	os.Setenv("XMAILMAN_RATE_LIMITS_MAGIC_LINK_PER_IP_PER_HOUR", "77")
	os.Setenv("XMAILMAN_WEB_SITE_NAME", "My Lists")
	defer os.Unsetenv("XMAILMAN_HTTP_LISTEN")
	defer os.Unsetenv("XMAILMAN_SMTP_HOST")
	defer os.Unsetenv("XMAILMAN_SMTP_PORT")
	defer os.Unsetenv("XMAILMAN_RATE_LIMITS_MAGIC_LINK_PER_IP_PER_HOUR")
	defer os.Unsetenv("XMAILMAN_WEB_SITE_NAME")

	cfg, err := LoadFromBytes([]byte(yaml))
	if err != nil {
		t.Fatalf("LoadFromBytes returned error: %v", err)
	}
	if cfg.HTTP.Listen != ":3000" {
		t.Errorf("HTTP.Listen = %q, want %q (env override)", cfg.HTTP.Listen, ":3000")
	}
	if cfg.SMTP.Host != "relay.example.com" {
		t.Errorf("SMTP.Host = %q, want %q (env override)", cfg.SMTP.Host, "relay.example.com")
	}
	if cfg.SMTP.Port != 587 {
		t.Errorf("SMTP.Port = %d, want %d (env override)", cfg.SMTP.Port, 587)
	}
	if cfg.RateLimits.MagicLinkPerIPPerHour != 77 {
		t.Errorf("RateLimits.MagicLinkPerIPPerHour = %d, want %d (env override)", cfg.RateLimits.MagicLinkPerIPPerHour, 77)
	}
	if cfg.Web.SiteName != "My Lists" {
		t.Errorf("Web.SiteName = %q, want %q (env override)", cfg.Web.SiteName, "My Lists")
	}
}

func TestLoadConfig_SecretReference(t *testing.T) {
	os.Setenv("SMTP_PASSWORD", "s3cret")
	defer os.Unsetenv("SMTP_PASSWORD")

	yaml := `
smtp:
  host: "localhost"
  port: 25
  password: "${SMTP_PASSWORD}"
`
	cfg, err := LoadFromBytes([]byte(yaml))
	if err != nil {
		t.Fatalf("LoadFromBytes returned error: %v", err)
	}
	if cfg.SMTP.Password != "s3cret" {
		t.Errorf("SMTP.Password = %q, want %q (secret reference)", cfg.SMTP.Password, "s3cret")
	}
}

func TestLoadConfig_FromFile(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/config.yaml"
	content := []byte(`
http:
  listen: ":7777"
smtp:
  host: "localhost"
  port: 25
`)
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := LoadFromFile(path)
	if err != nil {
		t.Fatalf("LoadFromFile returned error: %v", err)
	}
	if cfg.HTTP.Listen != ":7777" {
		t.Errorf("HTTP.Listen = %q, want %q", cfg.HTTP.Listen, ":7777")
	}
}

func TestGenerateDefaultConfig(t *testing.T) {
	yaml, err := GenerateDefault()
	if err != nil {
		t.Fatalf("GenerateDefault returned error: %v", err)
	}
	cfg, err := LoadFromBytes(yaml)
	if err != nil {
		t.Fatalf("Loading generated config returned error: %v", err)
	}
	if cfg.HTTP.Listen != ":8080" {
		t.Errorf("generated HTTP.Listen = %q, want %q", cfg.HTTP.Listen, ":8080")
	}
}

func TestLoadConfig_CustomTheme(t *testing.T) {
	yaml := `
web:
  base_url: "https://lists.example.com"
  custom_css: "/etc/xmailman/custom.css"
  custom_assets_dir: "/etc/xmailman/assets"
`
	cfg, err := LoadFromBytes([]byte(yaml))
	if err != nil {
		t.Fatalf("LoadFromBytes returned error: %v", err)
	}
	if cfg.Web.CustomCSS != "/etc/xmailman/custom.css" {
		t.Errorf("Web.CustomCSS = %q", cfg.Web.CustomCSS)
	}
	if cfg.Web.CustomAssetsDir != "/etc/xmailman/assets" {
		t.Errorf("Web.CustomAssetsDir = %q", cfg.Web.CustomAssetsDir)
	}

	t.Setenv("XMAILMAN_WEB_CUSTOM_CSS", "/env/custom.css")
	t.Setenv("XMAILMAN_WEB_CUSTOM_ASSETS_DIR", "/env/assets")
	cfg, err = LoadFromBytes([]byte("web:\n  base_url: \"https://lists.example.com\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Web.CustomCSS != "/env/custom.css" || cfg.Web.CustomAssetsDir != "/env/assets" {
		t.Errorf("env overrides not applied: %+v", cfg.Web)
	}
}

func TestValidate_CustomTheme(t *testing.T) {
	base := func() *Config {
		return &Config{
			Web:      WebConfig{BaseURL: "http://localhost:8080"},
			Database: DatabaseConfig{Path: "./xmailman.db"},
			SMTP:     SMTPConfig{TLS: "none"},
		}
	}
	dir := t.TempDir()
	cssPath := dir + "/custom.css"
	if err := os.WriteFile(cssPath, []byte("body{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	assetsDir := dir + "/assets"
	if err := os.Mkdir(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := base()
	cfg.Web.CustomCSS = cssPath
	cfg.Web.CustomAssetsDir = assetsDir
	if err := cfg.Validate(); err != nil {
		t.Errorf("valid custom theme paths: %v", err)
	}

	cfg = base()
	cfg.Web.CustomCSS = dir + "/missing.css"
	if err := cfg.Validate(); err == nil {
		t.Error("missing custom_css accepted")
	}
	cfg = base()
	cfg.Web.CustomCSS = assetsDir
	if err := cfg.Validate(); err == nil {
		t.Error("directory custom_css accepted")
	}
	cfg = base()
	cfg.Web.CustomAssetsDir = dir + "/missing-assets"
	if err := cfg.Validate(); err == nil {
		t.Error("missing custom_assets_dir accepted")
	}
	cfg = base()
	cfg.Web.CustomAssetsDir = cssPath
	if err := cfg.Validate(); err == nil {
		t.Error("file custom_assets_dir accepted")
	}
}

func TestValidate_SMTPTLS(t *testing.T) {
	base := func(tls string) *Config {
		return &Config{
			Web:      WebConfig{BaseURL: "http://localhost:8080"},
			Database: DatabaseConfig{Path: "./xmailman.db"},
			SMTP:     SMTPConfig{TLS: tls},
		}
	}
	for _, tls := range []string{"none", "starttls", "starttls-required", "implicit"} {
		if err := base(tls).Validate(); err != nil {
			t.Errorf("Validate(smtp.tls=%q) = %v, want nil", tls, err)
		}
	}
	if err := base("bogus").Validate(); err == nil {
		t.Error("Validate(smtp.tls=bogus) = nil, want error")
	}
	if err := base("none").Validate(); err != nil {
		t.Errorf("Validate(smtp.tls=none) = %v, want nil", err)
	}
	cfg := base("none")
	cfg.SMTP.Username = "user"
	if err := cfg.Validate(); err == nil {
		t.Error("Validate(smtp.tls=none + username) = nil, want error")
	}
}
