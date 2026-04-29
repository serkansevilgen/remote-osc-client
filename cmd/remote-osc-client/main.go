package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"remote-osc-client/internal/client"
	"remote-osc-client/internal/config"
)

var errQuit = errors.New("quit")

func main() {
	configPath := flag.String("config", "", "Path to config file")
	flag.Parse()

	if *configPath == "" && len(flag.Args()) > 0 {
		*configPath = flag.Args()[0]
	}

	cfg, err := resolveConfig(*configPath, os.Stdin, os.Stdout)
	if err != nil {
		if errors.Is(err, errQuit) {
			fmt.Println("Bye.")
			return
		}
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Config: serverAddress=%s serverPort=%d network=%s username=%s clientAddress=%s clientPort=%d appAddress=%s appPort=%d",
		cfg.ServerAddress, cfg.ServerPort, cfg.Network, cfg.Username, cfg.ClientAddress, cfg.ClientPort, cfg.AppAddress, cfg.AppPort)

	c := client.NewOSCClient(&client.Config{
		ServerAddress: cfg.ServerAddress,
		ServerPort:    cfg.ServerPort,
		Network:       cfg.Network,
		Password:      cfg.Password,
		Username:      cfg.Username,
		ClientAddress: cfg.ClientAddress,
		ClientPort:    cfg.ClientPort,
		AppAddress:    cfg.AppAddress,
		AppPort:       cfg.AppPort,
	})

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("Shutting down...")
		c.Stop()
	}()

	if err := c.Start(); err != nil {
		log.Fatalf("Failed to start client: %v", err)
	}
}

func resolveConfig(configPath string, input *os.File, output io.Writer) (*config.Config, error) {
	if configPath != "" {
		return config.Load(configPath)
	}

	store, err := config.DefaultStore()
	if err != nil {
		return nil, err
	}

	if !isInteractive(input) {
		if cfg, _, err := store.LoadActiveProfile(); err == nil {
			return cfg, nil
		}
		return config.Load("")
	}

	reader := bufio.NewReader(input)
	if cfg, name, err := store.LoadActiveProfile(); err == nil {
		ok, err := promptYesNo(reader, output, fmt.Sprintf("Connect using active profile %q?", name), true)
		if err != nil {
			return nil, err
		}
		if ok {
			return cfg, nil
		}
	}

	for {
		fmt.Fprintln(output)
		fmt.Fprintln(output, "Remote OSC Client")
		fmt.Fprintln(output, "1) Connect using a saved profile")
		fmt.Fprintln(output, "2) Create a new profile")
		fmt.Fprintln(output, "3) Edit a saved profile")
		fmt.Fprintln(output, "4) Load a config file")
		fmt.Fprintln(output, "5) Quit")

		choice, err := promptString(reader, output, "Choose an option", "1")
		if err != nil {
			return nil, err
		}

		switch choice {
		case "1":
			cfg, err := chooseSavedProfile(reader, output, store)
			if err != nil {
				return nil, err
			}
			if cfg != nil {
				return cfg, nil
			}
		case "2":
			return createProfile(reader, output, store, nil)
		case "3":
			cfg, err := editProfile(reader, output, store)
			if err != nil {
				return nil, err
			}
			if cfg != nil {
				return cfg, nil
			}
		case "4":
			path, err := promptString(reader, output, "Config file path", "config.json")
			if err != nil {
				return nil, err
			}
			return config.Load(path)
		case "5", "q", "quit", "exit":
			return nil, errQuit
		default:
			fmt.Fprintln(output, "Unknown option.")
		}
	}
}

func chooseSavedProfile(reader *bufio.Reader, output io.Writer, store *config.Store) (*config.Config, error) {
	profiles, err := store.ListProfiles()
	if err != nil {
		return nil, err
	}
	if len(profiles) == 0 {
		fmt.Fprintln(output, "No saved profiles found.")
		fmt.Fprintln(output, "Choose \"Create a new profile\" first.")
		return nil, nil
	}

	fmt.Fprintln(output, "Saved profiles:")
	profile, err := selectProfile(reader, output, profiles)
	if err != nil {
		return nil, err
	}
	cfg, err := store.LoadProfile(profile.Name)
	if err != nil {
		return nil, err
	}
	if err := store.SetActiveProfile(profile.Name); err != nil {
		return nil, err
	}
	fmt.Fprintf(output, "Using profile %q.\n", profile.Name)
	return cfg, nil
}

func editProfile(reader *bufio.Reader, output io.Writer, store *config.Store) (*config.Config, error) {
	profiles, err := store.ListProfiles()
	if err != nil {
		return nil, err
	}
	if len(profiles) == 0 {
		fmt.Fprintln(output, "No saved profiles found.")
		fmt.Fprintln(output, "Choose \"Create a new profile\" first.")
		return nil, nil
	}

	fmt.Fprintln(output, "Saved profiles:")
	profile, err := selectProfile(reader, output, profiles)
	if err != nil {
		return nil, err
	}
	cfg, err := store.LoadProfile(profile.Name)
	if err != nil {
		return nil, err
	}
	cfg, err = createProfile(reader, output, store, cfg)
	if err != nil {
		return nil, err
	}
	connect, err := promptYesNo(reader, output, "Connect with this profile now?", true)
	if err != nil {
		return nil, err
	}
	if !connect {
		fmt.Fprintln(output, "Profile saved. Returning to menu.")
		return nil, nil
	}
	return cfg, nil
}

func createProfile(reader *bufio.Reader, output io.Writer, store *config.Store, existing *config.Config) (*config.Config, error) {
	cfg := config.Default()
	if existing != nil {
		cfg = *existing
	}

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Profile setup")
	nameDefault := cfg.Name
	if nameDefault == "" {
		nameDefault = cfg.Network
	}
	cfg.Name = config.SanitizeProfileName(mustPromptString(reader, output, "Profile name", nameDefault))
	cfg.ServerAddress = mustPromptString(reader, output, "Server address", cfg.ServerAddress)
	cfg.ServerPort = mustPromptInt(reader, output, "Server port", cfg.ServerPort)
	cfg.Network = mustPromptString(reader, output, "Network name", cfg.Network)
	cfg.Password = mustPromptString(reader, output, "Network password", cfg.Password)
	cfg.Username = mustPromptString(reader, output, "Username", cfg.Username)
	cfg.ClientAddress = mustPromptString(reader, output, "Client listen address", cfg.ClientAddress)
	cfg.ClientPort = mustPromptInt(reader, output, "Client listen port", cfg.ClientPort)
	cfg.AppAddress = mustPromptString(reader, output, "Local app address", cfg.AppAddress)
	cfg.AppPort = mustPromptInt(reader, output, "Local app port", cfg.AppPort)
	cfg.ApplyDefaults()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	createNetwork, err := promptYesNo(reader, output, "Create this network on the server?", existing == nil)
	if err != nil {
		return nil, err
	}
	if createNetwork {
		if err := createServerNetwork(&cfg); err != nil {
			return nil, fmt.Errorf("create network: %w", err)
		}
		fmt.Fprintln(output, "Network created or already exists.")
	}

	if err := testRegistration(&cfg); err != nil {
		return nil, fmt.Errorf("registration check failed: %w", err)
	}
	fmt.Fprintln(output, "Registration check passed.")

	path, err := store.SaveProfile(&cfg)
	if err != nil {
		return nil, err
	}
	if err := store.SetActiveProfile(cfg.Name); err != nil {
		return nil, err
	}
	if cfg.Password != "" {
		fmt.Fprintln(output, "Note: this profile stores the network password in plain JSON.")
	}
	fmt.Fprintf(output, "Saved profile to %s\n", path)
	return &cfg, nil
}

func selectProfile(reader *bufio.Reader, output io.Writer, profiles []config.ProfileSummary) (config.ProfileSummary, error) {
	for i, profile := range profiles {
		fmt.Fprintf(output, "%d) %s\n", i+1, profile.Name)
	}
	choice, err := promptInt(reader, output, "Choose profile", 1)
	if err != nil {
		return config.ProfileSummary{}, err
	}
	if choice < 1 || choice > len(profiles) {
		return config.ProfileSummary{}, fmt.Errorf("profile choice out of range")
	}
	return profiles[choice-1], nil
}

func createServerNetwork(cfg *config.Config) error {
	payload := map[string]string{
		"name":     cfg.Network,
		"password": cfg.Password,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := httpClient().Post(buildHTTPURL(cfg.ServerAddress, cfg.ServerPort, "/networks"), "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusConflict:
		return nil
	case http.StatusForbidden:
		return fmt.Errorf("server requires organizer/admin permission for network creation")
	default:
		data, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server returned %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
}

func testRegistration(cfg *config.Config) error {
	payload := map[string]string{
		"username":     cfg.Username,
		"network_name": cfg.Network,
		"password":     cfg.Password,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := httpClient().Post(buildHTTPURL(cfg.ServerAddress, cfg.ServerPort, "/register"), "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return nil
	}
	data, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("server returned %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Second}
}

func buildHTTPURL(serverAddress string, serverPort int, path string) string {
	scheme := "http"
	if strings.HasPrefix(serverAddress, "wss://") || strings.HasPrefix(serverAddress, "https://") {
		scheme = "https"
	}
	host := strings.TrimPrefix(serverAddress, "wss://")
	host = strings.TrimPrefix(host, "ws://")
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	u := url.URL{
		Scheme: scheme,
		Host:   fmt.Sprintf("%s:%d", host, serverPort),
		Path:   path,
	}
	return u.String()
}

func promptString(reader *bufio.Reader, output io.Writer, label string, defaultValue string) (string, error) {
	if defaultValue == "" {
		fmt.Fprintf(output, "%s: ", label)
	} else {
		fmt.Fprintf(output, "%s [%s]: ", label, defaultValue)
	}
	text, err := reader.ReadString('\n')
	if err != nil && !errorsIsEOF(err) {
		return "", err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return defaultValue, nil
	}
	return text, nil
}

func promptInt(reader *bufio.Reader, output io.Writer, label string, defaultValue int) (int, error) {
	text, err := promptString(reader, output, label, strconv.Itoa(defaultValue))
	if err != nil {
		return 0, err
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number", label)
	}
	return value, nil
}

func promptYesNo(reader *bufio.Reader, output io.Writer, label string, defaultValue bool) (bool, error) {
	defaultLabel := "y/N"
	if defaultValue {
		defaultLabel = "Y/n"
	}
	answer, err := promptString(reader, output, fmt.Sprintf("%s [%s]", label, defaultLabel), "")
	if err != nil {
		return false, err
	}
	if answer == "" {
		return defaultValue, nil
	}
	switch strings.ToLower(answer) {
	case "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	default:
		return false, fmt.Errorf("expected yes or no")
	}
}

func mustPromptString(reader *bufio.Reader, output io.Writer, label string, defaultValue string) string {
	for {
		value, err := promptString(reader, output, label, defaultValue)
		if err == nil {
			return value
		}
		fmt.Fprintf(output, "%v\n", err)
	}
}

func mustPromptInt(reader *bufio.Reader, output io.Writer, label string, defaultValue int) int {
	for {
		value, err := promptInt(reader, output, label, defaultValue)
		if err == nil {
			return value
		}
		fmt.Fprintf(output, "%v\n", err)
	}
}

func isInteractive(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func errorsIsEOF(err error) bool {
	return err == io.EOF
}
