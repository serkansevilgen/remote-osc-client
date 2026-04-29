package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: Config{
				ServerAddress: "ws://127.0.0.1",
				ServerPort:    8081,
				Network:       "test",
				Password:      "secret",
				Username:      "bridge",
				AppAddress:    "127.0.0.1",
				AppPort:       7770,
			},
			wantErr: false,
		},
		{
			name: "missing serverAddress",
			cfg: Config{
				ServerPort: 8081,
				Network:    "test",
				Password:   "secret",
				AppAddress: "127.0.0.1",
				AppPort:    7770,
			},
			wantErr: true,
		},
		{
			name: "zero serverPort",
			cfg: Config{
				ServerAddress: "ws://127.0.0.1",
				Network:       "test",
				Password:      "secret",
				AppAddress:    "127.0.0.1",
				AppPort:       7770,
			},
			wantErr: true,
		},
		{
			name: "missing network",
			cfg: Config{
				ServerAddress: "ws://127.0.0.1",
				ServerPort:    8081,
				Password:      "secret",
				AppAddress:    "127.0.0.1",
				AppPort:       7770,
			},
			wantErr: true,
		},
		{
			name: "empty password (passwordless network)",
			cfg: Config{
				ServerAddress: "ws://127.0.0.1",
				ServerPort:    8081,
				Network:       "test",
				AppAddress:    "127.0.0.1",
				AppPort:       7770,
			},
			wantErr: false,
		},
		{
			name: "missing appAddress",
			cfg: Config{
				ServerAddress: "ws://127.0.0.1",
				ServerPort:    8081,
				Network:       "test",
				Password:      "secret",
				AppPort:       7770,
			},
			wantErr: true,
		},
		{
			name: "zero appPort",
			cfg: Config{
				ServerAddress: "ws://127.0.0.1",
				ServerPort:    8081,
				Network:       "test",
				Password:      "secret",
				AppAddress:    "127.0.0.1",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadWithValidation(t *testing.T) {
	dir := t.TempDir()

	validConfig := `{
		"serverAddress": "ws://127.0.0.1",
		"serverPort": 8081,
		"network": "test",
		"password": "secret",
		"appAddress": "127.0.0.1",
		"appPort": 7770
	}`

	invalidConfig := `{
		"serverAddress": "ws://127.0.0.1",
		"network": "test"
	}`

	t.Run("valid config file loads", func(t *testing.T) {
		path := filepath.Join(dir, "valid.json")
		if err := os.WriteFile(path, []byte(validConfig), 0644); err != nil {
			t.Fatalf("Failed to write config file: %v", err)
		}

		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("Load() failed: %v", err)
		}
		if cfg.Username != "bridge" {
			t.Errorf("Expected default username 'bridge', got %s", cfg.Username)
		}
	})

	t.Run("invalid config file fails validation", func(t *testing.T) {
		path := filepath.Join(dir, "invalid.json")
		if err := os.WriteFile(path, []byte(invalidConfig), 0644); err != nil {
			t.Fatalf("Failed to write config file: %v", err)
		}

		_, err := Load(path)
		if err == nil {
			t.Fatal("Load() expected error for invalid config, got nil")
		}
	})
}

func TestStoreSaveListAndActiveProfile(t *testing.T) {
	store := &Store{Root: t.TempDir()}
	cfg := Default()
	cfg.Name = "My Rehearsal"
	cfg.Network = "test-network"
	cfg.Password = "secret"

	path, err := store.SaveProfile(&cfg)
	if err != nil {
		t.Fatalf("SaveProfile() failed: %v", err)
	}
	if filepath.Base(path) != "my-rehearsal.json" {
		t.Fatalf("expected sanitized profile filename, got %s", filepath.Base(path))
	}

	profiles, err := store.ListProfiles()
	if err != nil {
		t.Fatalf("ListProfiles() failed: %v", err)
	}
	if len(profiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(profiles))
	}
	if profiles[0].Name != "my-rehearsal" {
		t.Fatalf("expected profile my-rehearsal, got %s", profiles[0].Name)
	}

	if err := store.SetActiveProfile(profiles[0].Name); err != nil {
		t.Fatalf("SetActiveProfile() failed: %v", err)
	}
	active, name, err := store.LoadActiveProfile()
	if err != nil {
		t.Fatalf("LoadActiveProfile() failed: %v", err)
	}
	if name != "my-rehearsal" {
		t.Fatalf("expected active profile my-rehearsal, got %s", name)
	}
	if active.Network != "test-network" {
		t.Fatalf("expected network test-network, got %s", active.Network)
	}
}
