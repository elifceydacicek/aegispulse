package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

type Config struct {
	AppName             string   `json:"app_name"`
	Environment         string   `json:"environment"`
	PollIntervalSeconds int      `json:"poll_interval_seconds"`
	Targets             []string `json:"targets"`
}

func checkTarget(target string, timeout time.Duration) string {
	conn, err := net.DialTimeout("tcp", target, timeout)
	if err != nil {
		return "CLOSED"
	}
	conn.Close()
	return "OPEN"
}

func main() {
	b, err := os.ReadFile(filepath.Join("configs", "settings.json"))
	if err != nil {
		log.Fatal(err)
	}

	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		log.Fatal(err)
	}

	if err := os.MkdirAll("logs", 0o755); err != nil {
		log.Fatal(err)
	}

	logFile, err := os.OpenFile(filepath.Join("logs", "aegispulse.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	logger := log.New(io.MultiWriter(os.Stdout, logFile), "", log.Ldate|log.Ltime)
	logger.Printf("%s calisiyor (%s)", cfg.AppName, cfg.Environment)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runCheck := func() {
		for _, target := range cfg.Targets {
			status := checkTarget(target, 2*time.Second)
			logger.Printf("%s -> %s", target, status)
			if status == "CLOSED" {
				logger.Printf("[ALERT] %s erisilemiyor (CLOSED)", target)
			}
		}
	}

	runCheck()

	ticker := time.NewTicker(time.Duration(cfg.PollIntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Println("Kapatildi.")
			return
		case <-ticker.C:
			runCheck()
		}
	}
}
