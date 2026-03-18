package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_EnvVarOverrides(t *testing.T) {
	t.Setenv("NAMECOM_USERNAME", "envuser")
	t.Setenv("NAMECOM_API_TOKEN", "envtoken")
	t.Setenv("NAMECOM_SITE", "https://custom.api.com")
	t.Setenv("NAMECTL_OUTPUT", "yaml")

	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Username != "envuser" {
		t.Errorf("Username = %q, want envuser", cfg.Username)
	}
	if cfg.APIToken != "envtoken" {
		t.Errorf("APIToken = %q, want envtoken", cfg.APIToken)
	}
	if cfg.Server != "https://custom.api.com" {
		t.Errorf("Server = %q, want https://custom.api.com", cfg.Server)
	}
	if cfg.DefaultOutput != "yaml" {
		t.Errorf("DefaultOutput = %q, want yaml", cfg.DefaultOutput)
	}
}

func TestLoad_MissingFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NAMECTL_CONFIG_DIR", dir)
	// No env vars for credentials
	t.Setenv("NAMECOM_USERNAME", "")
	t.Setenv("NAMECOM_API_TOKEN", "")
	t.Setenv("NAMECOM_SITE", "")
	t.Setenv("NAMECTL_OUTPUT", "")

	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Username != "" {
		t.Errorf("Username = %q, want empty", cfg.Username)
	}
}

func TestSaveAndLoad_Roundtrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NAMECTL_CONFIG_DIR", dir)
	// Clear env so they don't override
	t.Setenv("NAMECOM_USERNAME", "")
	t.Setenv("NAMECOM_API_TOKEN", "")
	t.Setenv("NAMECOM_SITE", "")
	t.Setenv("NAMECTL_OUTPUT", "")

	original := &Config{
		Username:      "testuser",
		APIToken:      "testtoken123",
		Server:        "https://api.dev.name.com",
		DefaultOutput: "table",
	}
	if err := Save(original); err != nil {
		t.Fatal(err)
	}

	fp := filepath.Join(dir, configFile)
	loaded, err := Load(fp)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Username != original.Username {
		t.Errorf("Username = %q, want %q", loaded.Username, original.Username)
	}
	if loaded.APIToken != original.APIToken {
		t.Errorf("APIToken = %q, want %q", loaded.APIToken, original.APIToken)
	}
	if loaded.Server != original.Server {
		t.Errorf("Server = %q, want %q", loaded.Server, original.Server)
	}
	if loaded.DefaultOutput != original.DefaultOutput {
		t.Errorf("DefaultOutput = %q, want %q", loaded.DefaultOutput, original.DefaultOutput)
	}
}

func TestSave_CreatesParentDir(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "sub", "deep")
	t.Setenv("NAMECTL_CONFIG_DIR", nested)

	err := Save(&Config{Username: "x"})
	if err != nil {
		t.Fatal(err)
	}
	// Verify the directory was created
	if _, err := os.Stat(nested); os.IsNotExist(err) {
		t.Error("parent dir not created")
	}
}

func TestSave_FilePermissions(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NAMECTL_CONFIG_DIR", dir)

	Save(&Config{Username: "x"})

	fp := filepath.Join(dir, configFile)
	info, err := os.Stat(fp)
	if err != nil {
		t.Fatal(err)
	}
	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("file permissions = %o, want 0600", perm)
	}
}

func TestRemove(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NAMECTL_CONFIG_DIR", dir)

	Save(&Config{Username: "x"})

	if err := Remove(); err != nil {
		t.Fatal(err)
	}

	fp := filepath.Join(dir, configFile)
	if _, err := os.Stat(fp); !os.IsNotExist(err) {
		t.Error("config file still exists after Remove")
	}
}

func TestRemove_MissingFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NAMECTL_CONFIG_DIR", dir)

	// Remove on non-existent file should not error
	if err := Remove(); err != nil {
		t.Errorf("Remove() on missing file = %v, want nil", err)
	}
}
