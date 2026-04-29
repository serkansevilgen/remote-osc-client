package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"remote-osc-client/internal/client"
	"remote-osc-client/internal/config"
)

func main() {
	configPath := flag.String("config", "", "Path to config file (default: config.json)")
	flag.Parse()

	if *configPath == "" && len(flag.Args()) > 0 {
		*configPath = flag.Args()[0]
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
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
