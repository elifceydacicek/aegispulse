package main
import ("context"; "encoding/json"; "fmt"; "log"; "os"; "os/signal"; "path/filepath"; "syscall"; "time")
type Config struct { AppName string `json:"app_name"`; Environment string `json:"environment"`; PollIntervalSeconds int `json:"poll_interval_seconds"`; Targets []string `json:"targets"` }
func main() {
b, err := os.ReadFile(filepath.Join("configs", "settings.json"))
if err != nil { log.Fatal(err) }
var cfg Config
if err := json.Unmarshal(b, &cfg); err != nil { log.Fatal(err) }
fmt.Printf("%s calisiyor (%s) - hedefler: %v\n", cfg.AppName, cfg.Environment, cfg.Targets)
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
t := time.NewTicker(time.Duration(cfg.PollIntervalSeconds) * time.Second)
defer t.Stop()
for { select { case <-ctx.Done(): return; case <-t.C: fmt.Println("kontrol:", time.Now().Format("15:04:05")) } }
}
