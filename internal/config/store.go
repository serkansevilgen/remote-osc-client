package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	DefaultDirName    = ".remote_osc"
	ProfilesDirName   = "profiles"
	ActiveProfileFile = "active_profile"
	profileFileMode   = 0600
	configDirMode     = 0700
)

var profileNamePattern = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

type ProfileSummary struct {
	Name string
	Path string
}

type Store struct {
	Root string
}

func DefaultStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	return &Store{Root: filepath.Join(home, DefaultDirName)}, nil
}

func (s *Store) Init() error {
	if s.Root == "" {
		return errors.New("config store root is empty")
	}
	if err := os.MkdirAll(s.ProfilesDir(), configDirMode); err != nil {
		return fmt.Errorf("create profiles directory: %w", err)
	}
	return nil
}

func (s *Store) ProfilesDir() string {
	return filepath.Join(s.Root, ProfilesDirName)
}

func (s *Store) ActiveProfilePath() string {
	return filepath.Join(s.Root, ActiveProfileFile)
}

func (s *Store) ListProfiles() ([]ProfileSummary, error) {
	entries, err := os.ReadDir(s.ProfilesDir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	profiles := make([]ProfileSummary, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		profiles = append(profiles, ProfileSummary{
			Name: name,
			Path: filepath.Join(s.ProfilesDir(), entry.Name()),
		})
	}
	sort.Slice(profiles, func(i, j int) bool {
		return profiles[i].Name < profiles[j].Name
	})
	return profiles, nil
}

func (s *Store) LoadProfile(name string) (*Config, error) {
	return Load(s.ProfilePath(name))
}

func (s *Store) SaveProfile(cfg *Config) (string, error) {
	if err := s.Init(); err != nil {
		return "", err
	}
	name := cfg.Name
	if name == "" {
		name = cfg.Network
	}
	name = SanitizeProfileName(name)
	if name == "" {
		return "", errors.New("profile name is empty")
	}
	cfg.Name = name

	if err := cfg.Validate(); err != nil {
		return "", err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')

	path := s.ProfilePath(name)
	if err := os.WriteFile(path, data, profileFileMode); err != nil {
		return "", err
	}
	return path, nil
}

func (s *Store) LoadActiveProfile() (*Config, string, error) {
	data, err := os.ReadFile(s.ActiveProfilePath())
	if err != nil {
		return nil, "", err
	}
	name := strings.TrimSpace(string(data))
	if name == "" {
		return nil, "", errors.New("active profile is empty")
	}
	cfg, err := s.LoadProfile(name)
	return cfg, name, err
}

func (s *Store) SetActiveProfile(name string) error {
	if err := s.Init(); err != nil {
		return err
	}
	name = SanitizeProfileName(name)
	if name == "" {
		return errors.New("active profile name is empty")
	}
	return os.WriteFile(s.ActiveProfilePath(), []byte(name+"\n"), profileFileMode)
}

func (s *Store) ProfilePath(name string) string {
	return filepath.Join(s.ProfilesDir(), SanitizeProfileName(name)+".json")
}

func SanitizeProfileName(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	name = profileNamePattern.ReplaceAllString(name, "-")
	name = strings.Trim(name, "-_")
	return name
}
