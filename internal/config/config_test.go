package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, text string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.MkdirAll(Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(Dir(), "config.toml"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	write(t, "# mine\nunits = \"us\" # miles\n\nserver = 'https://x.example'\n")
	c, err := Load()
	if err != nil || c.Get("units") != "us" || c.Get("server") != "https://x.example" || c.Get("theme") != "system" {
		t.Errorf("%v %+v", err, c)
	}
}

func TestLoadErrors(t *testing.T) {
	for _, bad := range []string{"units", "units = us", `units = "miles"`, `colour = "red"`, `units = "us" x`, `server = 'x`, `server = "x`} {
		write(t, "\n"+bad)
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "line 2") {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestSet(t *testing.T) {
	write(t, "# mine\nunits = \"us\"\nserver = \"a\"\n")
	c, _ := Load()
	for _, kv := range [][2]string{{"units", "uk"}, {"theme", "storm"}, {"server", ""}, {"password", `a"b`}} {
		if err := c.Set(kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(filepath.Join(Dir(), "config.toml"))
	if want := "# mine\nunits = \"uk\"\ntheme = \"storm\"\npassword = \"a\\\"b\"\n"; string(data) != want {
		t.Errorf("%s", data)
	}
	if c, err := Load(); err != nil || c.Get("password") != `a"b` {
		t.Error(err)
	}
	if err := c.Set("theme", "nope"); err == nil {
		t.Error("an unknown theme was taken")
	}
}

func TestPassword(t *testing.T) {
	write(t, "password_cmd = \"echo secret\"\n")
	c, _ := Load()
	if p, err := c.Password(); p != "secret" || err != nil {
		t.Error(p, err)
	}
	t.Setenv("OUTSIDE_PASSWORD", "env")
	if p, _ := c.Password(); p != "env" {
		t.Error(p)
	}
}
