package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"coalconveyor/internal/config"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8090", "listen address")
	dir := flag.String("dir", "./data", "data directory")
	web := flag.String("web", "web", "web assets directory")
	flag.Parse()
	cfg := config.Load(*addr, *dir)
	app, err := NewApp(cfg, *web)
	if err != nil {
		log.Fatalf("init: %v", err)
	}
	if err := app.Start(); err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("CoalConveyorControl listening on %s", cfg.Addr)
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch
	if err := app.Stop(); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
