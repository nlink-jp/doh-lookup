package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nlink-jp/doh-lookup/internal/doh"
)

func TestParseTOMLSections(t *testing.T) {
	in := `
# comment
[provider]
default = "google"
google_url = "https://example.test/resolve"

[query]
profile = "A, AAAA, MX"
suppress_ecs = false

[cache]
ttl_floor_seconds = 30

[network]
timeout_seconds = 5
`
	sections, err := parseTOML(strings.NewReader(in))
	if err != nil {
		t.Fatalf("parseTOML: %v", err)
	}
	cfg := &Config{Profile: nil, SuppressECS: true, CacheTTLFloor: DefaultCacheTTLFloor, Timeout: DefaultTimeout}
	if err := applySections(cfg, sections); err != nil {
		t.Fatalf("applySections: %v", err)
	}
	if cfg.Provider != "google" {
		t.Errorf("Provider = %q, want google", cfg.Provider)
	}
	if cfg.GoogleURL != "https://example.test/resolve" {
		t.Errorf("GoogleURL = %q", cfg.GoogleURL)
	}
	if len(cfg.Profile) != 3 || cfg.Profile[2] != "MX" {
		t.Errorf("Profile = %v, want [A AAAA MX]", cfg.Profile)
	}
	if cfg.SuppressECS {
		t.Error("SuppressECS = true, want false")
	}
	if cfg.CacheTTLFloor != 30*time.Second {
		t.Errorf("CacheTTLFloor = %v, want 30s", cfg.CacheTTLFloor)
	}
	if cfg.Timeout != 5*time.Second {
		t.Errorf("Timeout = %v, want 5s", cfg.Timeout)
	}
}

func TestLoadDefaults(t *testing.T) {
	// A nonexistent config path falls back to built-in defaults.
	cfg, err := Load("/nonexistent/doh-lookup/config.toml", 0)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Provider != DefaultProvider {
		t.Errorf("Provider = %q, want %q", cfg.Provider, DefaultProvider)
	}
	if !cfg.SuppressECS {
		t.Error("SuppressECS default = false, want true")
	}
	if len(cfg.Profile) == 0 {
		t.Error("Profile default is empty")
	}
}

func TestEnvOverride(t *testing.T) {
	t.Setenv("DOH_LOOKUP_PROVIDER", "google")
	t.Setenv("DOH_LOOKUP_PROFILE", "a,ns")
	cfg, err := Load("/nonexistent/config.toml", 0)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Provider != "google" {
		t.Errorf("Provider = %q, want google (env)", cfg.Provider)
	}
	if len(cfg.Profile) != 2 || cfg.Profile[0] != "A" || cfg.Profile[1] != "NS" {
		t.Errorf("Profile = %v, want [A NS]", cfg.Profile)
	}
}

// ParseFloat reads "NaN" and "Inf", and NaN passes any range check written as
// "reject what is below the floor". A number is accepted from inside its range.
func TestNumbersThatAreNotNumbersAreRefused(t *testing.T) {
	for _, in := range []string{"NaN", "nan", "Inf", "+Inf", "-Inf", "1e300", "-1"} {
		if d, err := parseSeconds(in); err == nil {
			t.Errorf("parseSeconds(%q) = %v, want a refusal", in, d)
		}
	}
	if d, err := parseSeconds("1.5"); err != nil || d <= 0 {
		t.Errorf("parseSeconds(\"1.5\") = %v, %v", d, err)
	}
	if _, err := parseSeconds("0"); err == nil {
		t.Errorf("parseSeconds(\"0\") was accepted")
	}
}

// A configured default provider or profile the engine cannot use is refused
// when the setting is read, naming it, as a bad value of any other setting is.
// It used to load, and every lookup that fell back to it then failed as
// network_error — "retry, or try the other provider" — which no retry fixes.
func TestAnUnusableDefaultIsRefusedAtLoad(t *testing.T) {
	for _, c := range []struct{ env, value, want string }{
		{"DOH_LOOKUP_PROVIDER", "quad9", `DOH_LOOKUP_PROVIDER: unknown DoH provider "quad9" (supported: cloudflare, google)`},
		{"DOH_LOOKUP_PROFILE", "a,bogus", "DOH_LOOKUP_PROFILE: " + typeErr(t, "BOGUS")},
		{"DOH_LOOKUP_PROFILE", ",", "DOH_LOOKUP_PROFILE: no record types"},
	} {
		t.Run(c.env+"="+c.value, func(t *testing.T) {
			t.Setenv(c.env, c.value)
			if _, err := Load("/nonexistent/config.toml", 0); err == nil || err.Error() != c.want {
				t.Errorf("Load = %v, want %q", err, c.want)
			}
		})
	}
	// The same from the file names the file and the key.
	for _, c := range []struct{ body, want string }{
		{"[provider]\ndefault = \"quad9\"\n", `[provider] default: unknown DoH provider "quad9" (supported: cloudflare, google)`},
		{"[query]\nprofile = \"a, bogus\"\n", "[query] profile: " + typeErr(t, "BOGUS")},
	} {
		path := filepath.Join(t.TempDir(), "config.toml")
		if err := os.WriteFile(path, []byte(c.body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path, 0); err == nil || err.Error() != "config "+path+": "+c.want {
			t.Errorf("Load(%q) = %v, want %q", c.body, err, "config "+path+": "+c.want)
		}
	}
	// Each setting is checked where it is read, as the timeout settings are:
	// a bad file value is refused even though a good env value would
	// override it, and an all-spaces value is quoted as it was set.
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("[provider]\ndefault = \"quad9\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOH_LOOKUP_PROVIDER", "google")
	if _, err := Load(path, 0); err == nil || err.Error() != "config "+path+`: [provider] default: unknown DoH provider "quad9" (supported: cloudflare, google)` {
		t.Errorf("a bad file value under a good env value: %v", err)
	}
	t.Setenv("DOH_LOOKUP_PROVIDER", "  ")
	if _, err := Load("/nonexistent/config.toml", 0); err == nil || err.Error() != `DOH_LOOKUP_PROVIDER: unknown DoH provider "  " (supported: cloudflare, google)` {
		t.Errorf("an all-spaces provider: %v", err)
	}
	// The defaults, and a padded or upper-case provider, still load, and the
	// provider is kept trimmed and lower-cased (cache_status reports it).
	for v, want := range map[string]string{"cloudflare": "cloudflare", " Google ": "google"} {
		t.Setenv("DOH_LOOKUP_PROVIDER", v)
		t.Setenv("DOH_LOOKUP_PROFILE", "")
		cfg, err := Load("/nonexistent/config.toml", 0)
		if err != nil || cfg.Provider != want {
			t.Errorf("provider %q: %v, %+v", v, err, cfg)
		}
	}
}

// typeErr is the engine's own refusal of a record type.
func typeErr(t *testing.T, ty string) string {
	t.Helper()
	_, _, err := doh.NormalizeType(ty)
	if err == nil {
		t.Fatalf("%s is a known record type", ty)
	}
	return err.Error()
}
