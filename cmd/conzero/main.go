package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/allataetm-svg/conzero/internal/agent"
	"github.com/allataetm-svg/conzero/internal/config"
	"github.com/allataetm-svg/conzero/internal/server"
)

func main() {
	fmt.Println("🤖 Conzero - AI Agent Platform")
	fmt.Println("================================")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Config error: %v\n", err)
		os.Exit(1)
	}

	// Initialize agent
	agent := agent.New(cfg)

	// Start server
	srv := server.New(cfg, agent)
	go srv.Start()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down...")
	agent.Stop()
}
