package main

import (
"context"
"encoding/json"
"fmt"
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

fmt.Printf("%s calisiyor (%s)\n", cfg.AppName, cfg.Environment)

ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

runCheck := func() {
for _, target := range cfg.Targets {
status := checkTarget(target, 2*time.Second)
fmt.Printf("[%s] %s -> %s\n", time.Now().Format("15:04:05"), target, status)
}
}

runCheck()

ticker := time.NewTicker(time.Duration(cfg.PollIntervalSeconds) * time.Second)
defer ticker.Stop()

for {
select {
case <-ctx.Done():
fmt.Println("Kapatildi.")
return
case <-ticker.C:
runCheck()
}
}
}
